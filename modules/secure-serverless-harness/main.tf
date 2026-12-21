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
  raw_serverless_folder_id = trimspace(coalesce(var.serverless_folder_config.folder_id, ""))
  effective_serverless_folder_id = var.serverless_folder_config.create ? google_folder.fld_serverless[0].name : (
    local.raw_serverless_folder_id != "" ? "folders/${trimprefix(local.raw_serverless_folder_id, "folders/")}" : ""
  )
  effective_network_project_id      = (var.network_project_config.create_project && var.use_shared_vpc) ? module.network_project[0].project_id : var.network_project_config.project_id
  effective_security_project_id     = var.security_project_config.create ? module.security_project[0].project_id : var.security_project_config.project_id
  effective_security_project_number = var.security_project_config.create ? module.security_project[0].project_number : data.google_project.existing_security_project[0].number
  effective_serverless_project_ids = {
    for name in toset(var.serverless_project_names) :
    name => try(var.serverless_projects_config[name].create, true) ? module.serverless_project[name].project_id : var.serverless_projects_config[name].project_id
  }

  any_project_created = (
    (var.use_shared_vpc && var.network_project_config.create_project) ||
    var.security_project_config.create ||
    anytrue([for name in var.serverless_project_names : try(var.serverless_projects_config[name].create, true)])
  )

  serverless_apis = [
    "vpcaccess.googleapis.com",
    "compute.googleapis.com",
    "container.googleapis.com",
    "artifactregistry.googleapis.com",
    "run.googleapis.com",
    "cloudkms.googleapis.com",
    "dns.googleapis.com",
    "servicenetworking.googleapis.com"
  ]
  kms_apis = concat([
    "cloudkms.googleapis.com",
    "artifactregistry.googleapis.com"
  ], var.security_project_extra_apis)

  network_apis = concat([
    "vpcaccess.googleapis.com",
    "compute.googleapis.com",
    "dns.googleapis.com",
    "servicenetworking.googleapis.com"
  ], var.network_project_extra_apis)
  eventarc_identities = [for project in module.serverless_project : "serviceAccount:${project.services_identities["eventarc"]}"]
  gcs_identities      = [for project in module.serverless_project : "serviceAccount:${project.services_identities["gcs"]}"]
  decrypters          = join(",", concat(["serviceAccount:${google_project_service_identity.artifact_sa.email}"], local.eventarc_identities, local.gcs_identities, var.decrypters))
  encrypters          = join(",", concat(["serviceAccount:${google_project_service_identity.artifact_sa.email}"], local.eventarc_identities, local.gcs_identities, var.encrypters))

}

resource "null_resource" "validate_serverless_folder_config" {
  lifecycle {
    precondition {
      condition     = !local.any_project_created || var.serverless_folder_config.create || var.serverless_folder_config.folder_id != ""
      error_message = "For the Serverless Folder: If 'create' is false and at least one project is being created, an existing 'folder_id' MUST be provided."
    }
  }
}

moved {
  from = google_folder.fld_serverless
  to   = google_folder.fld_serverless[0]
}

resource "google_folder" "fld_serverless" {
  count = var.serverless_folder_config.create ? 1 : 0

  display_name        = var.serverless_folder_suffix == "" ? "fldr-serverless" : "fldr-serverless-${var.serverless_folder_suffix}"
  parent              = var.parent_folder_id == "" ? "organizations/${var.org_id}" : "folders/${var.parent_folder_id}"
  deletion_protection = var.folder_deletion_protection

  depends_on = [
    null_resource.validate_serverless_folder_config,
    null_resource.validate_network_project_config,
    null_resource.validate_security_project_name,
    null_resource.validate_serverless_projects,
  ]
}

resource "null_resource" "validate_network_project_config" {
  lifecycle {
    precondition {
      condition     = !var.use_shared_vpc || !var.network_project_config.create_project || var.network_project_name != ""
      error_message = "Network project: If 'use_shared_vpc' is true and 'network_project_config.create_project' is true, 'network_project_name' is required."
    }

    precondition {
      condition     = !var.use_shared_vpc || var.network_project_config.create_project || var.network_project_config.project_id != ""
      error_message = "Network project: If 'use_shared_vpc' is true and 'network_project_config.create_project' is false, 'network_project_config.project_id' is required."
    }
  }
}
module "network_project" {
  source  = "terraform-google-modules/project-factory/google"
  version = "~> 18.4"
  count   = var.use_shared_vpc && var.network_project_config.create_project ? 1 : 0

  random_project_id = "true"
  activate_apis     = local.network_apis
  name              = var.network_project_name
  org_id            = var.org_id
  billing_account   = var.billing_account
  folder_id         = local.effective_serverless_folder_id

  disable_services_on_destroy = var.disable_services_on_destroy
  deletion_policy             = var.project_deletion_policy
  auto_create_network         = var.auto_create_network

  enable_shared_vpc_host_project = true

  depends_on = [
    null_resource.validate_serverless_folder_config,
    null_resource.validate_network_project_config,
    null_resource.validate_security_project_name,
    null_resource.validate_serverless_projects,
  ]
}

# Fetch the network project number if we are not creating it, but we are using Shared VPC
data "google_project" "existing_network_project" {
  count = !var.network_project_config.create_project && var.use_shared_vpc ? 1 : 0

  project_id = var.network_project_config.project_id


  lifecycle {
    precondition {
      condition     = trimspace(var.network_project_config.project_id) != ""
      error_message = "network_project_config.project_id must be provided when use_shared_vpc is true and network_project_config.create_project is false."
    }
  }
}

resource "null_resource" "validate_security_project_name" {
  lifecycle {
    precondition {
      condition     = !var.security_project_config.create || var.security_project_name != ""
      error_message = "Security project: If 'security_project_config.create' is true, 'security_project_name' is required."
    }
  }
}

moved {
  from = module.security_project
  to   = module.security_project[0]
}

module "security_project" {
  source  = "terraform-google-modules/project-factory/google"
  version = "~> 18.4"
  count   = var.security_project_config.create ? 1 : 0

  random_project_id = "true"
  activate_apis     = local.kms_apis
  name              = var.security_project_name
  org_id            = var.org_id
  billing_account   = var.billing_account
  folder_id         = local.effective_serverless_folder_id

  disable_services_on_destroy = var.disable_services_on_destroy
  deletion_policy             = var.project_deletion_policy
  auto_create_network         = var.auto_create_network

  depends_on = [
    null_resource.validate_serverless_folder_config,
    null_resource.validate_network_project_config,
    null_resource.validate_security_project_name,
    null_resource.validate_serverless_projects,
  ]
}

data "google_project" "existing_security_project" {
  count = var.security_project_config.create ? 0 : 1

  project_id = var.security_project_config.project_id

  depends_on = [
    null_resource.validate_serverless_folder_config,
    null_resource.validate_network_project_config,
    null_resource.validate_security_project_name,
    null_resource.validate_serverless_projects,
  ]
}

resource "null_resource" "validate_serverless_projects" {
  lifecycle {
    precondition {
      condition     = alltrue([for name in var.serverless_project_names : !try(var.serverless_projects_config[name].create, true) || name != ""])
      error_message = "Serverless projects: If 'create' is true, the project name in 'serverless_project_names' cannot be empty."
    }

    precondition {
      condition     = alltrue([for k, v in var.serverless_projects_config : contains(var.serverless_project_names, k)])
      error_message = "Serverless projects: All keys in 'serverless_projects_config' must exist in 'serverless_project_names'."
    }
  }
}

module "serverless_project" {
  source   = "../service-project-factory"
  for_each = toset(var.serverless_project_names)

  billing_account               = var.billing_account
  base_serverless_api           = var.base_serverless_api
  org_id                        = var.org_id
  activate_apis                 = concat(local.serverless_apis, try(var.serverless_project_extra_apis[each.key], []))
  folder_name                   = local.effective_serverless_folder_id
  create_project                = try(var.serverless_projects_config[each.key].create, true)
  project_name                  = each.key
  project_id                    = try(var.serverless_projects_config[each.key].project_id, "")
  service_account_project_roles = try(var.service_account_project_roles[each.key], [])
  project_deletion_policy       = var.project_deletion_policy

  disable_services_on_destroy = var.disable_services_on_destroy
  auto_create_network         = var.auto_create_network

  depends_on = [
    null_resource.validate_serverless_folder_config,
    null_resource.validate_network_project_config,
    null_resource.validate_security_project_name,
    null_resource.validate_serverless_projects,
  ]
}


resource "google_artifact_registry_repository" "repo" {
  count = var.base_serverless_api == "run.googleapis.com" ? 1 : 0

  project       = local.effective_security_project_id
  location      = var.location
  repository_id = var.artifact_registry_repository_name
  description   = var.artifact_registry_repository_description
  format        = var.artifact_registry_repository_format
  kms_key_name  = module.artifact_registry_kms.keys[var.key_name]

  depends_on = [
    null_resource.validate_serverless_folder_config,
    null_resource.validate_network_project_config,
    null_resource.validate_security_project_name,
    null_resource.validate_serverless_projects,
    time_sleep.wait_vpc_sc_propagation
  ]
}

resource "google_artifact_registry_repository_iam_member" "member" { // TODO add version when the project is provided
  for_each = var.base_serverless_api == "run.googleapis.com" ? module.serverless_project : {}

  project    = local.effective_security_project_id
  location   = var.location
  repository = google_artifact_registry_repository.repo[0].repository_id
  role       = "roles/artifactregistry.reader"
  member     = "serviceAccount:${each.value.cloud_serverless_service_identity_email}"

  depends_on = [
    null_resource.validate_serverless_folder_config,
    null_resource.validate_network_project_config,
    null_resource.validate_security_project_name,
    null_resource.validate_serverless_projects,
    time_sleep.wait_vpc_sc_propagation
  ]
}

module "artifact_registry_kms" {
  source  = "terraform-google-modules/kms/google"
  version = "~> 4.2"

  project_id           = local.effective_security_project_id
  location             = var.location
  keyring              = var.keyring_name
  keys                 = [var.key_name]
  set_decrypters_for   = [var.key_name]
  set_encrypters_for   = [var.key_name]
  decrypters           = [local.decrypters]
  encrypters           = [local.encrypters]
  set_owners_for       = length(var.owners) > 0 ? [var.key_name] : []
  owners               = [join(",", var.owners)]
  prevent_destroy      = var.prevent_destroy
  key_rotation_period  = var.key_rotation_period
  key_protection_level = var.key_protection_level

  depends_on = [
    null_resource.validate_serverless_folder_config,
    null_resource.validate_network_project_config,
    null_resource.validate_security_project_name,
    null_resource.validate_serverless_projects,
    time_sleep.wait_vpc_sc_propagation,
    time_sleep.wait_service_identity_propagation
  ]
}

resource "google_project_service_identity" "artifact_sa" {
  provider = google-beta

  project = local.effective_security_project_id
  service = "artifactregistry.googleapis.com"

  depends_on = [
    time_sleep.wait_vpc_sc_propagation
  ]
}

resource "time_sleep" "wait_service_identity_propagation" {
  create_duration = var.time_to_wait_service_identity_propagation

  depends_on = [
    google_project_service_identity.artifact_sa
  ]
}
