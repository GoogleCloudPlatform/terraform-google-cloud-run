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

variable "billing_account" {
  description = "The ID of the billing account to associate this project with."
  type        = string
}

variable "base_serverless_api" {
  description = "This variable will enable Cloud Function or Cloud Run specific resources. Cloud Run API will be used for the terraform-google-cloud-run repository while Cloud Function API will be used in the terraform-google-cloud-functions repository. It supports only run.googleapis.com or cloudfunctions.googleapis.com"
  type        = string

  validation {
    condition     = contains(["run.googleapis.com", "cloudfunctions.googleapis.com"], var.base_serverless_api)
    error_message = "Unsupported value for base_serverless_api"
  }
}

variable "vpc_name" {
  description = "The name of the network."
  type        = string
}

variable "subnet_ip" {
  description = "The CDIR IP range of the subnetwork."
  type        = string
}

variable "use_shared_vpc" {
  description = "Defines if the network created will be a single or shared vpc."
  type        = bool
  default     = false
}

variable "network_project_name" {
  description = "The name to give the shared vpc project. Required if 'use_shared_vpc' is true and 'network_project_config.create' is true."
  type        = string
  default     = ""
}

variable "network_project_config" {
  description = <<-EOT
    Configuration for the network project. If 'use_shared_vpc' is true and 'create_project' is false, 'project_id' is required. If 'use_shared_vpc' is false, nothing is required.

    When 'create_project' is false, the module still creates a new VPC, subnet, fixed-name firewall rules, PSC resources, and attaches the serverless projects as Shared VPC service projects (when 'use_shared_vpc' is true). The existing project should therefore be a dedicated/empty project or have no conflicting resource names.

    - `enable_shared_vpc_host`: (Optional) Whether to manage Shared VPC host mode on the network project when 'use_shared_vpc' is true. Always true when 'create_project' is true; defaults to false when 'create_project' is false to avoid disabling Shared VPC host mode on a pre-existing host project during destroy. Set to true only if reusing an existing project that is not yet a Shared VPC host.
    - `create_dns_policy`: (Optional) Whether to create the 'dns-default-policy' Cloud DNS policy in the network project. Defaults to true. Set to false when 'create_project' is false if a policy with that name already exists.
  EOT
  type = object({
    create                 = optional(bool, true)
    project_id             = optional(string, "")
    enable_shared_vpc_host = optional(bool)
    create_dns_policy      = optional(bool, true)
  })
  default  = {}
  nullable = false
}

variable "security_project_name" {
  description = "The name to give the security project. Required if 'security_project_config.create' is true."
  type        = string
  default     = ""
}

variable "security_project_config" {
  description = "Configuration for the security project. If 'create' is false, 'project_id' must be provided."
  type = object({
    create     = optional(bool, true)
    project_id = optional(string, "")
  })
  default  = {}
  nullable = false

  validation {
    condition     = var.security_project_config.create || var.security_project_config.project_id != ""
    error_message = "Security project: If 'create' is false, 'project_id' is required."
  }
}

variable "serverless_project_names" {
  description = "The name to give the Cloud Serverless project."
  type        = list(string)
}

variable "serverless_projects_config" {
  description = "Map of configurations for the serverless projects. Keys must match names in 'serverless_project_names'. If 'create' is false, 'project_id' must be provided."
  type = map(object({
    create     = optional(bool, true)
    project_id = optional(string, "")
  }))
  default  = {}
  nullable = false

  validation {
    condition     = alltrue([for k, v in var.serverless_projects_config : v.create || v.project_id != ""])
    error_message = "Serverless projects: If 'create' is false, 'project_id' is required."
  }
}

variable "security_project_extra_apis" {
  description = "The extra APIs to be enabled during security project creation."
  type        = list(string)
  default     = []
}

variable "network_project_extra_apis" {
  description = "The extra APIs to be enabled during network project creation."
  type        = list(string)
  default     = []
}

variable "serverless_project_extra_apis" {
  description = "The extra APIs to be enabled during serverless projects creation."
  type        = map(list(string))
  default     = {}
}

variable "org_id" {
  description = "The organization ID."
  type        = string
}

variable "serverless_folder_config" {
  description = "Configuration for the serverless folder. If 'create' is false and any project is being created, 'folder_id' must be provided."
  type = object({
    create    = optional(bool, true)
    folder_id = optional(string, "")
  })
  default  = {}
  nullable = false
}

variable "serverless_folder_suffix" {
  description = "The suffix to be concat in the Serverless folder name fldr-serverless-<SUFFIX>."
  type        = string
  default     = ""
}

variable "parent_folder_id" {
  description = "The ID of a folder to host the infrastructure created in this module."
  type        = string
  default     = ""
}

variable "access_context_manager_policy_id" {
  type        = number
  description = "The ID of the default Access Context Manager policy. Can be obtained by running `gcloud access-context-manager policies list --organization YOUR_ORGANIZATION_ID --format=\"value(name)\"`."
  default     = null
}

variable "create_access_context_manager_access_policy" {
  description = "Defines if Access Context Manager will be created by Terraform."
  type        = bool
  default     = false
}

variable "create_vpc_service_controls" {
  description = "Flag to enable or disable the creation of VPC Service Controls resources."
  type        = bool
  default     = true
}

variable "access_level_members" {
  description = "The list of additional members who will be in the access level."
  type        = list(string)
}

variable "egress_policies" {
  description = "A list of all [egress policies](https://cloud.google.com/vpc-service-controls/docs/ingress-egress-rules#egress-rules-reference), each list object has a `from` and `to` value that describes egress_from and egress_to.\n\nExample: `[{ from={ identities=[], identity_type=\"ID_TYPE\" }, to={ resources=[], operations={ \"SRV_NAME\"={ OP_TYPE=[] }}}}]`\n\nValid Values:\n`ID_TYPE` = `null` or `IDENTITY_TYPE_UNSPECIFIED` (only allow identities from list); `ANY_IDENTITY`; `ANY_USER_ACCOUNT`; `ANY_SERVICE_ACCOUNT`\n`SRV_NAME` = \"`*`\" (allow all services) or [Specific Services](https://cloud.google.com/vpc-service-controls/docs/supported-products#supported_products)\n`OP_TYPE` = [methods](https://cloud.google.com/vpc-service-controls/docs/supported-method-restrictions) or [permissions](https://cloud.google.com/vpc-service-controls/docs/supported-method-restrictions)."
  type = list(object({
    from = any
    to   = any
  }))
  default = []
}

variable "ingress_policies" {
  description = "A list of all [ingress policies](https://cloud.google.com/vpc-service-controls/docs/ingress-egress-rules#ingress-rules-reference), each list object has a `from` and `to` value that describes ingress_from and ingress_to.\n\nExample: `[{ from={ sources={ resources=[], access_levels=[] }, identities=[], identity_type=\"ID_TYPE\" }, to={ resources=[], operations={ \"SRV_NAME\"={ OP_TYPE=[] }}}}]`\n\nValid Values:\n`ID_TYPE` = `null` or `IDENTITY_TYPE_UNSPECIFIED` (only allow identities from list); `ANY_IDENTITY`; `ANY_USER_ACCOUNT`; `ANY_SERVICE_ACCOUNT`\n`SRV_NAME` = \"`*`\" (allow all services) or [Specific Services](https://cloud.google.com/vpc-service-controls/docs/supported-products#supported_products)\n`OP_TYPE` = [methods](https://cloud.google.com/vpc-service-controls/docs/supported-method-restrictions) or [permissions](https://cloud.google.com/vpc-service-controls/docs/supported-method-restrictions)."
  type = list(object({
    from = any
    to   = any
  }))
  default = []
}

variable "region" {
  description = "The region in which the subnetwork will be created."
  type        = string
}

variable "private_service_connect_ip" {
  description = "The internal IP to be used for the private service connect."
  type        = string
}

variable "service_account_project_roles" {
  type        = map(list(string))
  description = "Common roles to apply to the Cloud Serverless service account in the serverless project."
  default     = {}
}

variable "artifact_registry_repository_name" {
  description = "The name of the Artifact Registry Repository to be created."
  type        = string
}

variable "artifact_registry_repository_description" {
  description = "The description of the Artifact Registry Repository to be created."
  type        = string
  default     = "Secure Cloud Run Artifact Registry Repository"
}

variable "artifact_registry_repository_format" {
  description = "The format of the Artifact Registry Repository to be created."
  type        = string
  default     = "DOCKER"
}

variable "keyring_name" {
  description = "Keyring name."
  type        = string
}

variable "key_rotation_period" {
  description = "Period of key rotation in seconds. Default value is equivalent to 30 days."
  type        = string
  default     = "2592000s"
}

variable "key_name" {
  description = "Key name."
  type        = string
}

variable "key_protection_level" {
  description = "The protection level to use when creating a version based on this template. Possible values: [\"SOFTWARE\", \"HSM\"]."
  type        = string
  default     = "HSM"
}

variable "location" {
  description = "The location where resources are going to be deployed."
  type        = string
}

variable "owners" {
  description = "List of comma-separated owners for each key declared in set_owners_for."
  type        = list(string)
  default     = []
}

variable "encrypters" {
  description = "List of comma-separated owners for each key declared in set_encrypters_for."
  type        = list(string)
  default     = []
}

variable "decrypters" {
  description = "List of comma-separated owners for each key declared in set_decrypters_for."
  type        = list(string)
  default     = []
}

variable "prevent_destroy" {
  description = "Set the prevent_destroy lifecycle attribute on keys."
  type        = bool
  default     = true
}

variable "dns_enable_inbound_forwarding" {
  type        = bool
  description = "Toggle inbound query forwarding for VPC DNS."
  default     = true
}

variable "disable_services_on_destroy" {
  description = "Whether project services will be disabled when the resources are destroyed"
  default     = false
  type        = bool
}

variable "dns_enable_logging" {
  type        = bool
  description = "Toggle DNS logging for VPC DNS."
  default     = true
}

variable "time_to_wait_vpc_sc_propagation" {
  type        = string
  description = "The time to wait VPC-SC propagation when applying and destroying."
  default     = "180s"
}

variable "time_to_wait_service_identity_propagation" {
  type        = string
  description = "The time to wait for service identity propagation."
  default     = "180s"
}

variable "project_deletion_policy" {
  description = "The deletion policy for the project created."
  type        = string
  default     = "PREVENT"
}

variable "folder_deletion_protection" {
  description = "Prevent Terraform from destroying or recreating the folder."
  type        = string
  default     = true
}

variable "auto_create_network" {
  description = "Create the default network for projects created by the harness."
  type        = bool
  default     = false
}
