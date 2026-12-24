# Deployment of Secure Cloud Run on top of Terraform Example Foundation

This document presents an example deployment of the [Secure Cloud Run](../modules/secure-cloud-run/README.md) module on top of the [Terraform Example Foundation](https://github.com/terraform-google-modules/terraform-example-foundation)

The deployment will:

- Create the required projects and infrastructure in step 4-projects
- Update step 1-org configuration to add projects to a VPC-SC egress rule and create new Organization Policies
- Deploy the secure cloud run module on step 5-app-infra

***Note:*** Follow your repository's branching/PR workflow when committing and pushing changes.

## Requirements

- Terraform Example Foundation version v8.0.0 or later deployed up to step `5-app-infra`(`bu1-example-app`)

We consider this layout after an initial deployment of the Terraform Example Foundation:

```text
deployment-directory/
└── bu1-example-app
└── gcp-bootstrap
└── gcp-environments
└── gcp-networks
└── gcp-org
└── gcp-projects
```

## 4-projects deployment

### Enable `serviceusage.googleapis.com` API in the App Infra Pipeline project

Go to `gcp-projects` and checkout the `production` branch:

```sh
cd gcp-projects

git checkout production
```

Edit file `gcp-projects/business_unit_1/shared/shared.auto.tfvars`. If the variable `activate_apis` does not exist add it to the file.
Append `serviceusage.googleapis.com` to the list of additional APIs to enable in the App Infra Pipeline project.

```hcl
activate_apis = [
  # ... existing APIs
  "serviceusage.googleapis.com"
]
```

Commit the changes and push the code to your repository.

```sh
git add .

git commit -m "enable service usage api"

git push
```

### Create projects and Cloud Run Harness in step 4-projects

Create a file `secure_cloud_run.tf` in directory `gcp-projects/modules/base_env` and add the following code to it:

```hcl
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
  repository_name            = "rep-secure-cloud-run"
  hello_image                = "us-docker.pkg.dev/cloudrun/container/hello:latest"
}

resource "random_id" "random_folder_suffix" {
  count = var.enable_cloud_run ? 1 : 0

  byte_length = 2
}

resource "google_folder" "fld_serverless" {
  count = var.enable_cloud_run ? 1 : 0

  display_name        = "fldr-serverless-${random_id.random_folder_suffix[0].hex}"
  parent              = google_folder.env_business_unit.name
  deletion_protection = var.folder_deletion_protection
}

module "serverless_project" {
  source = "../single_project"
  count  = var.enable_cloud_run ? 1 : 0

  org_id                   = local.org_id
  billing_account          = local.billing_account
  folder_id                = google_folder.fld_serverless[0].name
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
      "roles/serviceusage.serviceUsageAdmin",
      "roles/iam.serviceAccountAdmin",
      "roles/iam.serviceAccountUser",
      "roles/resourcemanager.projectIamAdmin",
      "roles/compute.loadBalancerAdmin",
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
    "networkconnectivity.googleapis.com",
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
  project_suffix    = "serverless"
  application_name  = "${var.business_code}-sample-application"
  billing_code      = "1234"
  primary_contact   = "example@example.com"
  secondary_contact = "example2@example.com"
  business_code     = var.business_code
}

module "security_project" {
  source = "../single_project"
  count  = var.enable_cloud_run ? 1 : 0

  org_id                   = local.org_id
  billing_account          = local.billing_account
  folder_id                = google_folder.fld_serverless[0].name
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
      "roles/cloudkms.admin",
      "roles/artifactregistry.reader",
      "roles/resourcemanager.projectIamAdmin", # Only needed if setting optional "groups' variable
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
  source  = "GoogleCloudPlatform/cloud-run/google//modules/secure-serverless-harness"
  version = "~> 0.37"
  count  = var.enable_cloud_run ? 1 : 0

  billing_account = local.billing_account

  serverless_folder_config = {
    create = false
  }

  security_project_config = {
    create     = false
    project_id = module.security_project[0].project_id
  }

  serverless_project_names = ["prj-secure-cloud-run"]
  serverless_projects_config = {
    "prj-secure-cloud-run" = {
      create     = false
      project_id = module.serverless_project[0].project_id
    }
  }

  org_id                                      = local.org_id
  parent_folder_id                            = google_folder.env_business_unit.folder_id
  serverless_folder_suffix                    = ""
  region                                      = local.default_region
  location                                    = local.default_region
  vpc_name                                    = var.cloud_run_vpc_name
  subnet_ip                                   = var.cloud_run_subnet_ip
  private_service_connect_ip                  = var.cloud_run_private_service_connect_ip
  create_vpc_service_controls                 = false
  create_access_context_manager_access_policy = false
  access_context_manager_policy_id            = 0
  access_level_members                        = []
  key_name                                    = local.serverless_key_name
  keyring_name                                = local.serverless_keyring_name
  prevent_destroy                             = var.cloud_run_kms_prevent_destroy
  artifact_registry_repository_name           = local.repository_name
  egress_policies                             = []
  ingress_policies                            = []
  base_serverless_api                         = "run.googleapis.com"
  project_deletion_policy                     = var.project_deletion_policy
  folder_deletion_protection                  = var.folder_deletion_protection

}

resource "google_network_connectivity_spoke" "vpc_spoke" {
  count = var.enable_cloud_run ? 1 : 0

  project     = module.serverless_project[0].project_id
  name        = "serverless_spoke"
  location    = "global"
  description = "serverless spoke"
  hub         = local.ncc_hub_uri
  group       = local.ncc_spoke_group

  linked_vpc_network {
    uri = module.cloud_run_harness[0].service_vpc[0].network_id
  }
}

resource "null_resource" "copy_image" {
  count = var.enable_cloud_run ? 1 : 0

  provisioner "local-exec" {
    command = "gcloud container images add-tag ${local.hello_image} ${local.default_region}-docker.pkg.dev/${module.security_project[0].project_id}/${local.repository_name}/hello:latest -q"
  }

  depends_on = [
    module.cloud_run_harness
  ]
}

```

### Add Variables

Create a file `secure_cloud_run_variables.tf` in directory `gcp-projects/modules/base_env` and add the following code to it:

```hcl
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

variable "enable_cloud_run" {
  description = "Controls whether the Cloud Run projects, harness, and related resources are created."
  type        = bool
  default     = false
}

variable "cloud_run_vpc_name" {
  description = "Name of the VPC network for the secure Cloud Run environment."
  type        = string
  default     = "vpc-secure-cloud-run"
}

variable "cloud_run_subnet_ip" {
  description = "CIDR block for the Cloud Run VPC subnet."
  type        = string
  default     = "10.0.0.0/28"
}

variable "cloud_run_private_service_connect_ip" {
  description = "IP address for the Private Service Connect endpoint."
  type        = string
  default     = "10.3.0.5"
}

variable "cloud_run_kms_prevent_destroy" {
  description = "Set the prevent_destroy lifecycle attribute on KMS keys."
  type        = bool
  default     = true
}
```

### Add Outputs

Create a file `secure_cloud_run_outputs.tf` in directory `gcp-projects/modules/base_env` and add the following code to it:

```hcl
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
  value       = var.enable_cloud_run ? google_folder.fld_serverless[0].folder_id : null
}

output "serverless_project_id" {
  description = "The GCP project ID where the serverless resources will be deployed."
  value       = var.enable_cloud_run ? module.serverless_project[0].project_id : null
}

output "serverless_project_number" {
  description = "The GCP Project number where the serverless resources will be deployed."
  value       = var.enable_cloud_run ? module.serverless_project[0].project_number : null
}

output "serverless_security_project_id" {
  description = "The GCP Project ID of the project created to host KMS and Artifact Registry for Serverless applications."
  value       = var.enable_cloud_run ? module.security_project[0].project_id : null
}

output "serverless_security_project_number" {
  description = "The GCP Project number of the project created to host KMS and Artifact Registry for Serverless applications."
  value       = var.enable_cloud_run ? module.security_project[0].project_number : null
}

output "serverless_network_name" {
  description = "The name of the VPC network used for the serverless deployment."
  value       = var.enable_cloud_run ? module.cloud_run_harness[0].service_vpc[0].network_name : null
}

output "serverless_service_subnet" {
  description = "The name of the subnet used for serverless VPC access."
  value       = var.enable_cloud_run ? module.cloud_run_harness[0].service_subnet[0] : null
}

output "serverless_service_subnet_ip" {
  description = "The CIDR block of the subnet used for serverless VPC access."
  value       = var.enable_cloud_run ? var.cloud_run_subnet_ip : null
}

output "serverless_artifact_registry_repository_name" {
  description = "The name of the Artifact Registry repository used for serverless container images."
  value       = var.enable_cloud_run ? local.repository_name : null
}

output "serverless_cloud_run_sa" {
  description = "The email address of the Service Account to be used by Cloud Run."
  value       = var.enable_cloud_run ? module.cloud_run_harness[0].service_account_email[module.serverless_project[0].project_id] : null
}
```

In each environment folder, create a file `secure_cloud_run_outputs.tf`

- `gcp-projects/business_unit_1/development`
- `gcp-projects/business_unit_1/nonproduction`
- `gcp-projects/business_unit_1/production`

With the following content:

```hcl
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
  value       = module.env.serverless_folder_id
}

output "serverless_project_id" {
  description = "The GCP project ID where the serverless resources will be deployed."
  value       = module.env.serverless_project_id
}

output "serverless_project_number" {
  description = "The GCP Project number where the serverless resources will be deployed."
  value       = module.env.serverless_project_number
}

output "serverless_security_project_id" {
  description = "The GCP Project ID of the project created to host KMS and Artifact Registry for Serverless applications."
  value       = module.env.serverless_security_project_id
}

output "serverless_security_project_number" {
  description = "The GCP Project number of the project created to host KMS and Artifact Registry for Serverless applications."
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

output "serverless_service_subnet_ip" {
  description = "The CIDR block of the subnet used for serverless VPC access."
  value       = module.env.serverless_service_subnet_ip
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

### Update base_env module call


Update the call to the base env module in the file `gcp-projects/business_unit_1/production/main.tf` to add specific Cloud Run configuration:

```hcl
  enable_cloud_run                     = true
  cloud_run_vpc_name                   = "vpc-secure-cloud-run-prod"
  cloud_run_subnet_ip                  = "10.0.0.0/28"
  cloud_run_private_service_connect_ip = "10.3.0.5"
  cloud_run_kms_prevent_destroy        = false # set to true in a real production deployment
```

Do the same change for the other environments `nonproduction`:

```hcl
  enable_cloud_run                     = true
  cloud_run_vpc_name                   = "vpc-secure-cloud-run-nonprod"
  cloud_run_subnet_ip                  = "10.0.0.16/28"
  cloud_run_private_service_connect_ip = "10.3.1.5"
  cloud_run_kms_prevent_destroy        = false
```

And `development`:

```hcl
  enable_cloud_run                     = true
  cloud_run_vpc_name                   = "vpc-secure-cloud-run-dev"
  cloud_run_subnet_ip                  = "10.0.0.32/28"
  cloud_run_private_service_connect_ip = "10.3.2.5"
  cloud_run_kms_prevent_destroy        = false
```

### Commit code and push to repository

Commit the changes and push the code to your repository.

```sh
git add .

git commit -m "add secure Cloud Run harness creation"

git push
```

***Note 1:*** Wait for the the build pipeline for 4-projects to finish before continuing with the deployment.

***Note 2:*** After the deployment, follow the instruction in the section [Network Connectivity Center (NCC) post-deployment configuration](https://github.com/terraform-google-modules/terraform-example-foundation/blob/main/4-projects/README.md#network-connectivity-center-ncc-post-deployment-configuration) of the `4-projects` step of the Terraform Example Foundation to accept the new project in the [Network Connectivity Center](https://docs.cloud.google.com/network-connectivity/docs/concepts?hl=en) Hub.

## 1-org Deployment

### Add projects to VPC Service Controls Ingress rules in 1-org if using Cloud Build

Get the project numbers:

```sh
terraform -chdir="gcp-projects/business_unit_1/production/" init

export SERVERLESS_PROJECT_NUMBER=$(terraform -chdir="gcp-projects/business_unit_1/production/" output -raw serverless_project_number)
echo ${SERVERLESS_PROJECT_NUMBER}

export SERVERLESS_SECURITY_PROJECT_NUMBER=$(terraform -chdir="gcp-projects/business_unit_1/production/" output -raw serverless_security_project_number)
echo ${SERVERLESS_SECURITY_PROJECT_NUMBER}
```

Repeat for every environment

Add the project numbers in the `gcp-org/envs/shared/terraform.tfvars` file in step 1-org:

```hcl
app_infra_target_project_numbers = [
 "<SERVERLESS_PROJECT_NUMBER>",
 "<SERVERLESS_SECURITY_PROJECT_NUMBER>",
 # ...
]
```

### Enable new Organization Policies in 1-org

#### Get the Serverless Folder ID

Run the following command to get the Serverless folder ID for production:

```sh
export SERVERLESS_FOLDER_ID=$(terraform -chdir="gcp-projects/business_unit_1/production/" output -raw serverless_folder_id)
echo ${SERVERLESS_FOLDER_ID}
```

#### Add the Org Policies

Replace `SERVERLESS_FOLDER_ID` with the output from the previous step.

Add the following code to the file `gcp-org/envs/shared/org_policy.tf`, commit the change, and push the change.

```hcl
module "cloudrun_allowed_ingress_prod" {
  source  = "terraform-google-modules/org-policy/google"
  version = "~> 7.4"

  policy_for        = "folder"
  folder_id         = "<SERVERLESS_FOLDER_ID>"
  organization_id   = local.organization_id
  constraint        = "constraints/run.allowedIngress"
  policy_type       = "list"
  allow             = ["is:internal-and-cloud-load-balancing"]
  allow_list_length = 1
}

module "cloudrun_allowed_vpc_egress_prod" {
  source  = "terraform-google-modules/org-policy/google"
  version = "~> 7.4"

  policy_for        = "folder"
  folder_id         = "<SERVERLESS_FOLDER_ID>"
  organization_id   = local.organization_id
  constraint        = "constraints/run.allowedVPCEgress"
  policy_type       = "list"
  allow             = ["private-ranges-only"]
  allow_list_length = 1
}
```

***Note:*** For the other environments rename the module blocks (e.g., `_nonprod`, `_dev`) so Terraform doesn't throw a duplicate module name error.

Repeat the steps for `nonproduction` and `development`

### Commit code and push to repository

Commit the changes and push the code to your repository.

```sh
git add .

git commit -m "configure vpc-sc and serverless org policies"

git push
```

## Deploy Secure Cloud Run in 5-app-infra

### Create a new module

Create a new folder under `bu1-example-app/modules` named `secure_cloud_run`.

Create the following files inside the folder: `main.tf`, `variables.tf`, `outputs.tf`, and `versions.tf`

Copy the content of the files from the following examples:

#### main.tf

```hcl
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

resource "null_resource" "validate_serverless_domains" {
  count = var.enable_cloud_run ? 1 : 0

  lifecycle {
    precondition {
      condition     = length(var.serverless_domains) > 0
      error_message = "The 'serverless_domains' variable must contain at least one domain when 'enable_cloud_run' is true."
    }
  }
}

module "secure_cloud_run" {
  source  = "GoogleCloudPlatform/cloud-run/google//modules/secure-cloud-run"
  version = "~> 0.37"
  count   = var.enable_cloud_run ? 1 : 0

  location              = var.region
  region                = var.region
  serverless_project_id = var.serverless_project_id
  vpc_project_id        = var.serverless_network_project_id
  kms_project_id        = var.serverless_security_project_id
  key_name              = "key-secure-cloud-run"
  keyring_name          = "krg-secure-cloud-run"
  service_name          = "srv-secure-cloud-run"
  image                 = "${var.region}-docker.pkg.dev/${var.serverless_security_project_id}/${var.serverless_artifact_registry_repository_name}/hello:latest"
  cloud_run_sa          = var.cloud_run_sa
  connector_name        = "con-secure-cloud-run"
  subnet_name           = var.serverless_service_subnet
  create_subnet         = false
  shared_vpc_name       = var.serverless_network_name
  ip_cidr_range         = var.ip_cidr_range
  enable_org_policies   = false
  prevent_destroy       = var.cloud_run_kms_prevent_destroy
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

```hcl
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

variable "enable_cloud_run" {
  description = "if Cloud Run applications should be deployed."
  type        = bool
  default     = false
}

variable "region" {
  description = "The GCP region to create and test resources in"
  type        = string
  default     = "us-central1"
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
  description = "The GCP Project ID of the project created to host KMS and Artifact Registry for Serverless applications."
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

variable "cloud_run_kms_prevent_destroy" {
  description = "Set the prevent_destroy lifecycle attribute on KMS keys."
  type        = bool
  default     = true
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

variable "ip_cidr_range" {
  description = "The CIDR block for the serverless VPC access subnet."
  type        = string
  default     = "10.0.0.0/28"
}

variable "serverless_domains" {
  description = "A list of custom domains to map to the serverless application."
  type        = list(string)
  default     = []
}

```

#### outputs.tf

```hcl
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

output "connector_id" {
  description = "VPC serverless connector ID."
  value       = var.enable_cloud_run ? module.secure_cloud_run[0].connector_id : null
}
```


#### versions.tf

```hcl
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

terraform {
  required_version = ">= 1.3"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = ">= 6, < 9"
    }
    google-beta = {
      source  = "hashicorp/google-beta"
      version = ">= 6, < 9"
    }
    null = {
      source  = "hashicorp/null"
      version = "~> 3.0"
    }
  }
}
```

### Add new module call in the environment


#### Read remote state

Update the locals in file `bu1-example-app/business_unit_1/production/remote.tf` to add the new remote state outputs:

```hcl
  serverless_project_id                        = data.terraform_remote_state.projects_env.outputs.serverless_project_id
  serverless_security_project_id               = data.terraform_remote_state.projects_env.outputs.serverless_security_project_id
  serverless_network_name                      = data.terraform_remote_state.projects_env.outputs.serverless_network_name
  serverless_service_subnet                    = data.terraform_remote_state.projects_env.outputs.serverless_service_subnet
  serverless_artifact_registry_repository_name = data.terraform_remote_state.projects_env.outputs.serverless_artifact_registry_repository_name
  serverless_cloud_run_sa                      = data.terraform_remote_state.projects_env.outputs.serverless_cloud_run_sa
  serverless_service_subnet_ip                 = data.terraform_remote_state.projects_env.outputs.serverless_service_subnet_ip
```

#### Call the new module in the environments

Edit the file `bu1-example-app/business_unit_1/production/main.tf` to add the call of the new module for the production environment:

```hcl
module "secure_cloud_run" {
  source = "../../modules/secure_cloud_run"

  enable_cloud_run                             = true
  region                                       = local.default_region
  serverless_project_id                        = local.serverless_project_id
  serverless_network_project_id                = local.serverless_project_id
  serverless_security_project_id               = local.serverless_security_project_id
  serverless_artifact_registry_repository_name = local.serverless_artifact_registry_repository_name
  cloud_run_sa                                 = local.serverless_cloud_run_sa
  cloud_run_kms_prevent_destroy                = false # set to true in a real production deployment
  serverless_service_subnet                    = local.serverless_service_subnet
  serverless_network_name                      = local.serverless_network_name
  ip_cidr_range                                = local.serverless_service_subnet_ip
  serverless_domains                           = ["example.com"] # Replace with a real domain before deployment. Each environment must have a different domain
}
```

**Note:** replace "example.com" with your domain

#### Add the outputs

Create a file `bu1-example-app/business_unit_1/production/secure_cloud_run_outputs.tf` and add the following code:

```hcl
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

output "connector_id" {
  description = "VPC serverless connector ID."
  value       = module.secure_cloud_run.connector_id
}
```

Repeat the steps for `nonproduction` and `development`

### Commit code and push to repository

Commit the changes and push the code to your repository.

```sh
git add .

git commit -m "add secure Cloud Run module and module call"

git push
```
