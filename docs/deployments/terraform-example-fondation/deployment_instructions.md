# Deployment of Secure Cloud Run on top of Terraform Example Foundation

This document presents an example deployment of the [Secure Cloud Run](../../../modules/secure-cloud-run/README.md) module on top of the [Terraform Example Foundation](https://github.com/terraform-google-modules/terraform-example-foundation)

The deployment will:

- create the required project and infrastructure in step 4-project
- update step 1-org configuration to add projects to a VPC-SC egress rule and create new Organization Policies
- Deploy the secure cloud run module on step 5-app-infra

## requirement

- Terraform Example Foundation version v8.0.0 or later deployed up to step 5-app-infra

## 4-projects deployment

### Enable `serviceusage.googleapis.com` API in the App Infra Pipeline project

Edit file `gcp-projects/business_unit_1/shared/shared.auto.tfvars` and add the `serviceusage.googleapis.com` to the list of additional API
to enable in the App Infra Pipeline project.

```terraform
activate_apis = [
  "serviceusage.googleapis.com"
]
```

### Create projects in 4-project

create a file `secure_cloud_run.tf` in directory `/gcp-projects/modules/base_env` and add the following code to it

```terraform
/**
 * Copyright 2026 Google LLC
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
  serverless_key_name        = "key-secure-artifact-registry"
  serverless_keyring_name    = "krg-secure-artifact-registry"
  private_service_connect_ip = "10.3.0.5"
  repository_name            = "rep-secure-cloud-run"
  hello_image                = "us-docker.pkg.dev/cloudrun/container/hello:latest"
}

module "serverless_project" {
  source = "../single_project"

  org_id                   = local.org_id
  billing_account          = local.billing_account
  folder_id                = google_folder.env_business_unit.name
  environment              = var.env
  project_budget           = var.project_budget
  project_prefix           = local.project_prefix
  universe_prefix          = local.universe_prefix
  billing_budget_available = local.available_universe_services.billing_budget

  project_deletion_policy = var.project_deletion_policy

  enable_cloudbuild_deploy            = local.enable_cloudbuild_deploy
  app_infra_pipeline_service_accounts = local.app_infra_pipeline_service_accounts

  sa_roles = {
    "${var.business_code}-example-app" = [
      "roles/run.developer",
      "roles/compute.networkUser",
      "roles/iam.viewer",
      "roles/compute.securityAdmin",
      "roles/artifactregistry.reader",
      "roles/iam.devOps",
      "roles/resourcemanager.projectIamAdmin",
      "roles/compute.editor",
      "roles/vpcaccess.admin",
    ]
  }

  activate_apis = [
    "vpcaccess.googleapis.com",
    "compute.googleapis.com",
    "container.googleapis.com",
    "artifactregistry.googleapis.com",
    "run.googleapis.com",
    "cloudkms.googleapis.com",
    "dns.googleapis.com",
    "servicenetworking.googleapis.com",
    "serviceusage.googleapis.com",
  ]

  activate_api_identities = [
    {
      api   = "run.googleapis.com"
      roles = []
    },
    {
      api   = "cloudbuild.googleapis.com"
      roles = []
    },
    {
      api   = "eventarc.googleapis.com"
      roles = []
    },
    {
      api   = "storage.googleapis.com"
      roles = []
    },
  ]
  vpc_service_control_attach_enabled = local.enforce_vpcsc ? "true" : "false"
  vpc_service_control_attach_dry_run = !local.enforce_vpcsc ? "true" : "false"
  vpc_service_control_perimeter_name = "accessPolicies/${local.access_context_manager_policy_id}/servicePerimeters/${local.perimeter_name}"
  vpc_service_control_sleep_duration = "60s"

  # Metadata
  project_suffix    = "servless"
  application_name  = "${var.business_code}-sample-application"
  billing_code      = "1234"
  primary_contact   = "example@example.com"
  secondary_contact = "example2@example.com"
  business_code     = var.business_code
}

data "google_storage_project_service_account" "gcs_account_serverless" {
  project = module.serverless_project.project_id
}

module "security_project" {
  source = "../single_project"

  org_id                   = local.org_id
  billing_account          = local.billing_account
  folder_id                = google_folder.env_business_unit.name
  environment              = var.env
  project_budget           = var.project_budget
  project_prefix           = local.project_prefix
  universe_prefix          = local.universe_prefix
  billing_budget_available = local.available_universe_services.billing_budget

  project_deletion_policy = var.project_deletion_policy

  enable_cloudbuild_deploy            = local.enable_cloudbuild_deploy
  app_infra_pipeline_service_accounts = local.app_infra_pipeline_service_accounts

  sa_roles = {
    "${var.business_code}-example-app" = [
      "roles/compute.securityAdmin",
      "roles/cloudkms.admin",
      "roles/iam.devOps",
      "roles/resourcemanager.projectIamAdmin",
    ]
  }

  activate_apis = [
    "cloudkms.googleapis.com",
    "artifactregistry.googleapis.com",
    "serviceusage.googleapis.com",
  ]

  vpc_service_control_attach_enabled = local.enforce_vpcsc ? "true" : "false"
  vpc_service_control_attach_dry_run = !local.enforce_vpcsc ? "true" : "false"
  vpc_service_control_perimeter_name = "accessPolicies/${local.access_context_manager_policy_id}/servicePerimeters/${local.perimeter_name}"
  vpc_service_control_sleep_duration = "60s"

  # Metadata
  project_suffix    = "sec-proj"
  application_name  = "${var.business_code}-sample-application"
  billing_code      = "1234"
  primary_contact   = "example@example.com"
  secondary_contact = "example2@example.com"
  business_code     = var.business_code
}

module "cloud_run_harness" {
  source = "github.com/daniel-cit/terraform-google-cloud-run//modules/secure-serverless-harness?ref=fixes-foundation-deploy"


  billing_account = local.billing_account
  security_project_config = {
    create     = false
    project_id = module.security_project.project_id
  }

  serverless_projects_config = {
    "cloud_run" = {
      create     = false
      project_id = module.serverless_project.project_id
    }
  }

  org_id                                      = local.org_id
  parent_folder_id                            = google_folder.env_business_unit.folder_id
  serverless_folder_suffix                    = "serv1"
  region                                      = local.default_region
  location                                    = local.default_region
  vpc_name                                    = "vpc-secure-cloud-run"
  subnet_ip                                   = "10.0.0.0/28"
  private_service_connect_ip                  = "10.3.0.5"
  create_vpc_service_controls                 = false
  create_access_context_manager_access_policy = false
  access_context_manager_policy_id            = 0
  access_level_members                        = []
  key_name                                    = local.serverless_key_name
  keyring_name                                = local.serverless_keyring_name
  prevent_destroy                             = false
  artifact_registry_repository_name           = local.repository_name
  egress_policies                             = []
  ingress_policies                            = []
  base_serverless_api                         = "run.googleapis.com"
  project_deletion_policy                     = "DELETE"
  folder_deletion_protection                  = false

}

resource "google_network_connectivity_spoke" "vpc_spoke" {
  project     = module.serverless_project.project_id
  name        = "serverless_spoke"
  location    = "global"
  description = "serverless spoke"
  hub         = local.ncc_hub_uri
  group       = local.ncc_spoke_group

  linked_vpc_network {
    uri = module.cloud_run_harness.service_vpc[0].network_id
  }
}

resource "null_resource" "copy_image" {
  provisioner "local-exec" {
    command = "gcloud container images add-tag ${local.hello_image} ${local.default_region}-docker.pkg.dev/${module.security_project.project_id}/${local.repository_name}/hello:latest -q"
  }

  depends_on = [
    module.cloud_run_harness
  ]
}

```

### Add Outputs

create a file `secure_cloud_run_outputs.tf` in directory `/gcp-projects/modules/base_env` and add the following code to it

```terraform
/**
 * Copyright 2026 Google LLC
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

output "serverless_folder_id" {
  description = "The GCP folder ID where the serverless projects will be deployed."
  value       = module.serverless_project.project_id
}

output "serverless_project_id" {
  description = "The GCP project ID where the serverless resources will be deployed."
  value       = module.serverless_project.project_id
}

output "serverless_project_number" {
  description = "The GCP Project number where the serverless resources will be deployed."
  value       = module.serverless_project.project_number
}

output "serverless_security_project_id" {
  description = "The GCP Project ID of the project created to host KMS and Artifact Register for Serverless applications."
  value       = module.security_project.project_id
}

output "serverless_security_project_number" {
  description = "The GCP Project number of the project created to host KMS and Artifact Register for Serverless applications."
  value       = module.security_project.project_number
}

output "serverless_network_name" {
  description = "The name of the VPC network used for the serverless deployment."
  value       = module.cloud_run_harness.service_vpc[0].network_name
}

output "serverless_service_subnet" {
  description = "The name of the subnet used for serverless VPC access."
  value       = module.cloud_run_harness.service_subnet[0]
}


output "serverless_artifact_registry_repository_name" {
  description = "The name of the Artifact Registry repository used for serverless container images."
  value       = local.repository_name
}

output "serverless_cloud_run_sa" {
  description = "The email address of the Service Account to be used by Cloud Run."
  value       = module.serverless_project.sa
}
```

on each environment folders create a file `secure_cloud_run_outputs.tf`

- gcp-projects/business_unit_1/development
- gcp-projects/business_unit_1/nonproduction
- gcp-projects/business_unit_1/production

with the following content:

```terraform
/**
 * Copyright 2026 Google LLC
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

output "serverless_project_id" {
  description = "The GCP project ID where the serverless resources will be deployed."
  value       = module.env.serverless_project_id
}

output "serverless_project_number" {
  description = "The GCP Project number where the serverless resources will be deployed."
  value       = module.env.serverless_project_number
}

output "serverless_security_project_id" {
  description = "The GCP Project ID of the project created to host KMS and Artifact Register for Serverless applications."
  value       = module.env.serverless_security_project_id
}

output "serverless_security_project_number" {
  description = "The GCP Project number of the project created to host KMS and Artifact Register for Serverless applications."
  value       = module.env.serverless_security_project_number
}

output "serverless_network_name" {
  description = "The name of the VPC network used for the serverless deployment."
  value       = module.env.serverless_network_name
}

output "serverless_service_subnet" {
  description = "The name of the subnet used for serverless VPC access."
  value       = module.env.serverless_service_subnet
}


output "serverless_artifact_registry_repository_name" {
  description = "The name of the Artifact Registry repository used for serverless container images."
  value       = module.env.serverless_artifact_registry_repository_name
}

output "serverless_cloud_run_sa" {
  description = "The email address of the Service Account to be used by Cloud Run."
  value       = module.env.serverless_cloud_run_sa
}
```


## 1-org Deployment

### Add projects to VPC Service Controls Egress rules in 1-org

Get the project numbers

```sh
export SERVERLESS_PROJECT_NUMBER=$(terraform -chdir="gcp-projects/business_unit_1/production/" output -raw serverless_project_number)
echo ${SERVERLESS_PROJECT_NUMBER}

export SERVERLESS_SECURITY_PROJECT_NUMBER=$(terraform -chdir="gcp-projects/business_unit_1/production/" output -raw serverless_security_project_number)
echo ${SERVERLESS_SECURITY_PROJECT_NUMBER}
```

Repeat for every environment

Add the project numbers in the `gcp-org/envs/shared/terraform.tfvars` file in step 1-org

```terraform
app_infra_target_project_numbers = [
 SERVERLESS_PROJECT_NUMBER,
 SERVERLESS_SECURITY_PROJECT_NUMBER,
 ...
]
```

### Enable new Organization Policies in 1-org

#### Get the Serverless Folder folder ID

Go to `gcp-projects/business_unit_1/production` and run the following command to get the Serverless folder ID for production

```sh
export ENV_FOLDER=$(terraform -chdir="gcp-projects/business_unit_1/production/" output -raw env_folder)
echo ${ENV_FOLDER}
```

#### Add the org polices

Replace `ENV_FOLDER` with the output from the previous step.

add the following code to the file `gcp-org/envs/shared/org_policy.tf`, commit the change, and push the change.

```terraform
module "cloudrun_allowed_ingress" {
  source  = "terraform-google-modules/org-policy/google"
  version = "~> 7.2"

  policy_for        = "folder"
  folder_id         = ENV_FOLDER
  organization_id   = local.organization
  constraint        = "constraints/run.allowedIngress"
  policy_type       = "list"
  allow             = ["is:internal-and-cloud-load-balancing"]
  allow_list_length = 1
}

module "cloudrun_allowed_vpc_egress" {
  source  = "terraform-google-modules/org-policy/google"
  version = "~> 7.2"

  policy_for        = "folder"
  folder_id         = ENV_FOLDER
  organization_id   = local.organization
  constraint        = "constraints/run.allowedVPCEgress"
  policy_type       = "list"
  allow             = ["private-ranges-only"]
  allow_list_length = 1
}
```

Repeat the steps for `nonproduction` and `development`

## Deploy Secure Cloud Run in 5-app-infra

### Create a new module

Create a new folder under `bu1-example-app/modules` named `secure_cloud_run`.

Create the following files inside the folder: `main.tf`, `variables.tf`, and `outputs.tf`

Copy the content of the files from the following examples:

#### main.tf
```terraform
module "secure_cloud_run" {
  source  = "GoogleCloudPlatform/cloud-run/google//modules/secure-cloud-run"
  version = "~> 0.37"
  count   = var.enable_cloud_run ? 1 : 0

  location                                = var.region
  region                                  = var.region
  serverless_project_id                   = var.serverless_project_id
  vpc_project_id                          = var.serverless_network_project_id
  kms_project_id                          = var.serverless_security_project_id
  key_name                                = "key-secure-cloud-run"
  keyring_name                            = "krg-secure-cloud-run"
  service_name                            = "srv-secure-cloud-run"
  image                                   = "${var.region}-docker.pkg.dev/${var.serverless_security_project_id}/${var.serverless_artifact_registry_repository_name}/hello:latest"
  cloud_run_sa                            = var.cloud_run_sa
  connector_name                          = "con-secure-cloud-run"
  subnet_name                             = var.serverless_service_subnet
  create_subnet                           = false
  shared_vpc_name                         = var.serverless_network_name
  ip_cidr_range                           = "10.0.0.0/28"
  enable_org_policies                     = false
  prevent_destroy                         = false
  artifact_registry_repository_location   = var.region
  artifact_registry_repository_project_id = var.serverless_security_project_id
  artifact_registry_repository_name       = var.serverless_artifact_registry_repository_name
  env_vars = [
    {
      name  = "TEST",
      value = "true"
    }
  ]

  ssl_certificates = {
    generate_certificates_for_domains = var.serverless_domains
    ssl_certificates_self_links       = []
  }
}

```

#### variables.tf
```terraform
variable "enable_cloud_run" {
  description = "if Cloud Run applications should be deployed."
  type        = bool
  default     = false
}

variable "serverless_project_id" {
  description = "The GCP project ID where the serverless resources will be deployed."
  type        = string
  default     = ""
}

variable "serverless_network_project_id" {
  description = "The GCP project ID where the shared VPC or network resources are hosted."
  type        = string
  default     = ""
}

variable "serverless_security_project_id" {
  description = "The GCP Project ID of the project created to host KMS and Artifact Register for Serverless applications."
  type        = string
  default     = ""
}

variable "serverless_artifact_registry_repository_name" {
  description = "The name of the Artifact Registry repository used for serverless container images."
  type        = string
  default     = ""
}

variable "cloud_run_sa" {
  description = "The email address of the Service Account to be used by Cloud Run."
  type        = string
  default     = ""
}

variable "serverless_service_subnet" {
  description = "The name of the subnet used for serverless VPC access."
  type        = string
  default     = ""
}

variable "serverless_network_name" {
  description = "The name of the VPC network used for the serverless deployment."
  type        = string
  default     = ""
}

variable "serverless_domains" {
  description = "A list of custom domains to map to the serverless application."
  type        = list(string)
  default     = []
}

```

#### outputs.tf
```terraform
```

### versions.tf

terraform {
  required_version = ">= 0.13"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = ">= 3.61, < 9"
    }
    google-beta = {
      source  = "hashicorp/google-beta"
      version = ">= 3.61, < 9"
    }
    null = {
      source  = "hashicorp/null"
      version = "~> 3.0"
    }

    random = {
      source  = "hashicorp/random"
      version = "~> 3.1"
    }
  }

  provider_meta "google" {
    module_name = "blueprints/terraform/terraform-example-foundation:secure_cloud_run/v7.0.0"
  }

  provider_meta "google-beta" {
    module_name = "blueprints/terraform/terraform-example-foundation:secure_cloud_run/v7.0.0"
  }
}

### Call the module on the environments

```terraform
```
