/**
 * Copyright 2022 Google LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

locals {
  network_name = startswith(var.vpc_name, "vpc-") ? var.vpc_name : "vpc-${var.vpc_name}"

  # If using Shared VPC, map all serverless projects to their effective IDs
  services_projects = var.use_shared_vpc ? local.effective_serverless_project_ids : {}

  # Determine where the network(s) should be deployed:
  # - If Shared VPC: Deploy ONE network inside the Network Project.
  # - If NOT Shared VPC: Deploy a network inside EACH Serverless Project.
  network_projects = var.use_shared_vpc ? { "0" = local.effective_network_project_id } : local.effective_serverless_project_ids

  # Manage Shared VPC host mode only when use_shared_vpc is true AND either:
  # - we are creating the network project, OR
  # - the caller explicitly opted in via enable_shared_vpc_host = true
  enable_shared_vpc_host = var.use_shared_vpc && (
    var.network_project_config.create_project
    ? true
    : coalesce(var.network_project_config.enable_shared_vpc_host, false)
  )

  # Allow skipping DNS policy creation if reusing an existing project that already has one
  create_dns_policy = var.network_project_config.create_project ? true : coalesce(var.network_project_config.create_dns_policy, true)
}

module "network" {
  source   = "terraform-google-modules/network/google"
  version  = "~> 18.3"
  for_each = local.network_projects

  project_id                             = each.value
  network_name                           = local.network_name
  shared_vpc_host                        = local.enable_shared_vpc_host
  delete_default_internet_gateway_routes = "true"

  subnets = [
    {
      subnet_name           = "sb-restricted-${var.region}"
      subnet_ip             = var.subnet_ip
      subnet_region         = var.region
      subnet_private_access = "true"
      subnet_flow_logs      = "true"
      description           = "restricted subnet."
    }
  ]

  firewall_rules = [
    {
      name      = "fw-e-shared-restricted-65535-e-d-all-all-all"
      direction = "EGRESS"
      priority  = 65535

      log_config = {
        metadata = "INCLUDE_ALL_METADATA"
      }

      deny = [{
        protocol = "all"
        ports    = null
      }]

      ranges = ["0.0.0.0/0"]
    },
    {
      name      = "fw-e-shared-restricted-65534-e-a-allow-google-apis-all-tcp-443"
      direction = "EGRESS"
      priority  = 65534

      log_config = {
        metadata = "INCLUDE_ALL_METADATA"
      }
      deny = []
      allow = [{
        protocol = "tcp"
        ports    = ["443"]
      }]

      ranges      = [var.private_service_connect_ip]
      target_tags = ["allow-google-apis", "vpc-connector"]
    }
  ]
  depends_on = [
    module.network_project,
    module.serverless_project,
    time_sleep.wait_vpc_sc_propagation
  ]
}

resource "google_compute_shared_vpc_service_project" "shared_vpc_attachment" {
  for_each = local.services_projects

  host_project    = local.effective_network_project_id
  service_project = each.value

  depends_on = [
    module.network,
    time_sleep.wait_vpc_sc_propagation
  ]
}

resource "google_dns_policy" "default_policy" {
  for_each = local.create_dns_policy ? module.network : {}

  project                   = each.value.project_id
  name                      = "dns-default-policy"
  enable_inbound_forwarding = var.dns_enable_inbound_forwarding
  enable_logging            = var.dns_enable_logging
  networks {
    network_url = each.value.network_self_link
  }
  depends_on = [
    time_sleep.wait_vpc_sc_propagation
  ]
}
