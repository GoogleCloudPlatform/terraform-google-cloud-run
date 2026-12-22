# Secure Serverless Harness

This module creates the infrastructure required by Secure Serverless blueprint.

This module deploys:

* A folder to store Serverless infrastructure.
* The service project where Serverless application is going to be deployed.
* The security project where KMS and Artifact Registry are going to be created.
  * Keyring and Key created for Artifact Registry.
  * Artifact Registry created with Encryption Key.
  * Hello World example image copied to Artifact Registry.
* A network and one subnetwork.
* Firewall rules:
  * Deny all egress traffic.
  * Allow Restricted and Private Google APIs.
* Configure a Private Service Connect.
* Creates an Access Level and a Service Perimeter with both projects and restricting all the [supported services](https://cloud.google.com/vpc-service-controls/docs/supported-products).

## Usage

Basic usage of this module is as follows:

```hcl
module "secure_cloud_run_harness" {
  source  = "GoogleCloudPlatform/cloud-run/google//modules/secure-cloud-serverless-harness"
  # Locked to 0.20, allows minor updates – check for latest version
  version = "~> 0.36"

  # Required variables
  billing_account                   = "<BILLING ACCOUNT>"
  security_project_name             = "<SECURITY PROJECT NAME>"
  serverless_project_name           = "<SERVERLESS PROJECT NAME>"
  org_id                            = "<ORGANIZATION ID>"
  region                            = "<REGION>"
  location                          = "<LOCATION>"
  vpc_name                          = "<VPC NAME>"
  subnet_ip                         = "<SUBNET IP RANGE>"
  artifact_registry_repository_name = "<ARTIFACT REGISTRY NAME>"
  keyring_name                      = "<KEYRING NAME>"
  key_name                          = "<KEY NAME>"
  access_level_members              =["user:<USER-EMAIL>", "serviceAccount:<SERVICE-ACCOUNT-EMAIL>"]
  base_serverless_api               = "<RUN-OR-CLOUD-FUNCTIONS>.googleapis.com"
  private_service_connect_ip        = "<INTERNAL-IP-USED-BY-PRIVATE-SERVICE-CONNECT>"
}
```

## Required APIs (When Reusing Existing Projects)

When creating new projects (`create = true`), Terraform automatically enables the required APIs. If you are reusing existing projects (`create = false`), you must ensure the following APIs are enabled on each corresponding project before running `terraform apply`.

### 1. Network Project *(required only when `use_shared_vpc = true`)*
- `vpcaccess.googleapis.com`
- `compute.googleapis.com`
- `dns.googleapis.com`
- `servicenetworking.googleapis.com`

### 2. Security Project
- `cloudkms.googleapis.com`
- `artifactregistry.googleapis.com`

### 3. Serverless Project(s)
- `vpcaccess.googleapis.com`
- `compute.googleapis.com`
- `container.googleapis.com`
- `artifactregistry.googleapis.com`
- `run.googleapis.com`
- `cloudkms.googleapis.com`
- `dns.googleapis.com`
- `servicenetworking.googleapis.com`

> **Note on Extra APIs:** If you configure any additional APIs via `network_project_extra_apis`, `security_project_extra_apis`, or `serverless_project_extra_apis` (or a custom `base_serverless_api`), you must also manually enable those extra APIs on the corresponding existing project(s).

### Enabling APIs with `gcloud`

Replace `<NETWORK_PROJECT_ID>`, `<SECURITY_PROJECT_ID>`, and `<SERVERLESS_PROJECT_ID>` with your actual project IDs.

**Network Project:**

```bash
gcloud services enable \
  vpcaccess.googleapis.com \
  compute.googleapis.com \
  dns.googleapis.com \
  servicenetworking.googleapis.com \
  --project="<NETWORK_PROJECT_ID>"
```

**Security Project:**

```bash
gcloud services enable \
  cloudkms.googleapis.com \
  artifactregistry.googleapis.com \
  --project="<SECURITY_PROJECT_ID>"
```

**Serverless Project(s)** *(run for each existing serverless project)*:

```bash
gcloud services enable \
  vpcaccess.googleapis.com \
  compute.googleapis.com \
  container.googleapis.com \
  artifactregistry.googleapis.com \
  run.googleapis.com \
  cloudkms.googleapis.com \
  dns.googleapis.com \
  servicenetworking.googleapis.com \
  --project="<SERVERLESS_PROJECT_ID>"
```


<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| access\_context\_manager\_policy\_id | The ID of the default Access Context Manager policy. Can be obtained by running `gcloud access-context-manager policies list --organization YOUR_ORGANIZATION_ID --format="value(name)"`. | `number` | `null` | no |
| access\_level\_members | The list of additional members who will be in the access level. | `list(string)` | n/a | yes |
| artifact\_registry\_repository\_description | The description of the Artifact Registry Repository to be created. | `string` | `"Secure Cloud Run Artifact Registry Repository"` | no |
| artifact\_registry\_repository\_format | The format of the Artifact Registry Repository to be created. | `string` | `"DOCKER"` | no |
| artifact\_registry\_repository\_name | The name of the Artifact Registry Repository to be created. | `string` | n/a | yes |
| auto\_create\_network | Create the default network for projects created by the harness. | `bool` | `false` | no |
| base\_serverless\_api | This variable will enable Cloud Function or Cloud Run specific resources. Cloud Run API will be used for the terraform-google-cloud-run repository while Cloud Function API will be used in the terraform-google-cloud-functions repository. It supports only run.googleapis.com or cloudfunctions.googleapis.com | `string` | n/a | yes |
| billing\_account | The ID of the billing account to associate this project with. | `string` | n/a | yes |
| create\_access\_context\_manager\_access\_policy | Defines if Access Context Manager will be created by Terraform. | `bool` | `false` | no |
| create\_vpc\_service\_controls | Flag to enable or disable the creation of VPC Service Controls resources. | `bool` | `true` | no |
| decrypters | List of comma-separated owners for each key declared in set\_decrypters\_for. | `list(string)` | `[]` | no |
| disable\_services\_on\_destroy | Whether project services will be disabled when the resources are destroyed | `bool` | `false` | no |
| dns\_enable\_inbound\_forwarding | Toggle inbound query forwarding for VPC DNS. | `bool` | `true` | no |
| dns\_enable\_logging | Toggle DNS logging for VPC DNS. | `bool` | `true` | no |
| egress\_policies | A list of all [egress policies](https://cloud.google.com/vpc-service-controls/docs/ingress-egress-rules#egress-rules-reference), each list object has a `from` and `to` value that describes egress\_from and egress\_to.<br><br>Example: `[{ from={ identities=[], identity_type="ID_TYPE" }, to={ resources=[], operations={ "SRV_NAME"={ OP_TYPE=[] }}}}]`<br><br>Valid Values:<br>`ID_TYPE` = `null` or `IDENTITY_TYPE_UNSPECIFIED` (only allow identities from list); `ANY_IDENTITY`; `ANY_USER_ACCOUNT`; `ANY_SERVICE_ACCOUNT`<br>`SRV_NAME` = "`*`" (allow all services) or [Specific Services](https://cloud.google.com/vpc-service-controls/docs/supported-products#supported_products)<br>`OP_TYPE` = [methods](https://cloud.google.com/vpc-service-controls/docs/supported-method-restrictions) or [permissions](https://cloud.google.com/vpc-service-controls/docs/supported-method-restrictions). | <pre>list(object({<br>    from = any<br>    to   = any<br>  }))</pre> | `[]` | no |
| encrypters | List of comma-separated owners for each key declared in set\_encrypters\_for. | `list(string)` | `[]` | no |
| folder\_deletion\_protection | Prevent Terraform from destroying or recreating the folder. | `string` | `true` | no |
| ingress\_policies | A list of all [ingress policies](https://cloud.google.com/vpc-service-controls/docs/ingress-egress-rules#ingress-rules-reference), each list object has a `from` and `to` value that describes ingress\_from and ingress\_to.<br><br>Example: `[{ from={ sources={ resources=[], access_levels=[] }, identities=[], identity_type="ID_TYPE" }, to={ resources=[], operations={ "SRV_NAME"={ OP_TYPE=[] }}}}]`<br><br>Valid Values:<br>`ID_TYPE` = `null` or `IDENTITY_TYPE_UNSPECIFIED` (only allow identities from list); `ANY_IDENTITY`; `ANY_USER_ACCOUNT`; `ANY_SERVICE_ACCOUNT`<br>`SRV_NAME` = "`*`" (allow all services) or [Specific Services](https://cloud.google.com/vpc-service-controls/docs/supported-products#supported_products)<br>`OP_TYPE` = [methods](https://cloud.google.com/vpc-service-controls/docs/supported-method-restrictions) or [permissions](https://cloud.google.com/vpc-service-controls/docs/supported-method-restrictions). | <pre>list(object({<br>    from = any<br>    to   = any<br>  }))</pre> | `[]` | no |
| key\_name | Key name. | `string` | n/a | yes |
| key\_protection\_level | The protection level to use when creating a version based on this template. Possible values: ["SOFTWARE", "HSM"]. | `string` | `"HSM"` | no |
| key\_rotation\_period | Period of key rotation in seconds. Default value is equivalent to 30 days. | `string` | `"2592000s"` | no |
| keyring\_name | Keyring name. | `string` | n/a | yes |
| location | The location where resources are going to be deployed. | `string` | n/a | yes |
| network\_project\_config | Configuration for the network project. If 'use\_shared\_vpc' is true and 'create\_project' is false, 'project\_id' is required. If 'use\_shared\_vpc' is false, nothing is required.<br><br>When 'create\_project' is false, the module still creates a new VPC, subnet, fixed-name firewall rules, PSC resources, and attaches the serverless projects as Shared VPC service projects (when 'use\_shared\_vpc' is true). The existing project should therefore be a dedicated/empty project or have no conflicting resource names.<br><br>- `enable_shared_vpc_host`: (Optional) Whether to manage Shared VPC host mode on the network project when 'use\_shared\_vpc' is true. Always true when 'create\_project' is true; defaults to false when 'create\_project' is false to avoid disabling Shared VPC host mode on a pre-existing host project during destroy. Set to true only if reusing an existing project that is not yet a Shared VPC host.<br>- `create_dns_policy`: (Optional) Whether to create the 'dns-default-policy' Cloud DNS policy in the network project. Defaults to true. Set to false when 'create\_project' is false if a policy with that name already exists. | <pre>object({<br>    create                 = optional(bool, true)<br>    project_id             = optional(string, "")<br>    enable_shared_vpc_host = optional(bool)<br>    create_dns_policy      = optional(bool, true)<br>  })</pre> | `{}` | no |
| network\_project\_extra\_apis | The extra APIs to be enabled during network project creation. | `list(string)` | `[]` | no |
| network\_project\_name | The name to give the shared vpc project. Required if 'use\_shared\_vpc' is true and 'network\_project\_config.create' is true. | `string` | `""` | no |
| org\_id | The organization ID. | `string` | n/a | yes |
| owners | List of comma-separated owners for each key declared in set\_owners\_for. | `list(string)` | `[]` | no |
| parent\_folder\_id | The ID of a folder to host the infrastructure created in this module. | `string` | `""` | no |
| prevent\_destroy | Set the prevent\_destroy lifecycle attribute on keys. | `bool` | `true` | no |
| private\_service\_connect\_ip | The internal IP to be used for the private service connect. | `string` | n/a | yes |
| project\_deletion\_policy | The deletion policy for the project created. | `string` | `"PREVENT"` | no |
| region | The region in which the subnetwork will be created. | `string` | n/a | yes |
| security\_project\_config | Configuration for the security project. If 'create' is false, 'project\_id' must be provided. | <pre>object({<br>    create     = optional(bool, true)<br>    project_id = optional(string, "")<br>  })</pre> | `{}` | no |
| security\_project\_extra\_apis | The extra APIs to be enabled during security project creation. | `list(string)` | `[]` | no |
| security\_project\_name | The name to give the security project. Required if 'security\_project\_config.create' is true. | `string` | `""` | no |
| serverless\_folder\_config | Configuration for the serverless folder. If 'create' is false and any project is being created, 'folder\_id' must be provided. | <pre>object({<br>    create    = optional(bool, true)<br>    folder_id = optional(string, "")<br>  })</pre> | `{}` | no |
| serverless\_folder\_suffix | The suffix to be concat in the Serverless folder name fldr-serverless-<SUFFIX>. | `string` | `""` | no |
| serverless\_project\_extra\_apis | The extra APIs to be enabled during serverless projects creation. | `map(list(string))` | `{}` | no |
| serverless\_project\_names | The name to give the Cloud Serverless project. | `list(string)` | n/a | yes |
| serverless\_projects\_config | Map of configurations for the serverless projects. Keys must match names in 'serverless\_project\_names'. If 'create' is false, 'project\_id' must be provided. | <pre>map(object({<br>    create     = optional(bool, true)<br>    project_id = optional(string, "")<br>  }))</pre> | `{}` | no |
| service\_account\_project\_roles | Common roles to apply to the Cloud Serverless service account in the serverless project. | `map(list(string))` | `{}` | no |
| subnet\_ip | The CDIR IP range of the subnetwork. | `string` | n/a | yes |
| time\_to\_wait\_service\_identity\_propagation | The time to wait for service identity propagation. | `string` | `"180s"` | no |
| time\_to\_wait\_vpc\_sc\_propagation | The time to wait VPC-SC propagation when applying and destroying. | `string` | `"180s"` | no |
| use\_shared\_vpc | Defines if the network created will be a single or shared vpc. | `bool` | `false` | no |
| vpc\_name | The name of the network. | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| access\_context\_manager\_policy\_id | Access Context Manager ID. |
| access\_level\_members | A comprehensive list of Service Account emails (prefixed with 'serviceAccount:') or Users (prefixed with 'user:') required to be added to the VPC Service Controls Access Level. |
| artifact\_registry\_key | Artifact Registry KMS Key. |
| artifact\_registry\_repository\_id | The Artifact Registry Repository full identifier where the images should be stored. |
| artifact\_registry\_repository\_name | The Artifact Registry Repository last part of the repository name where the images should be stored. |
| cloud\_serverless\_service\_identity\_email | The Cloud Run Service Identity email. |
| network\_project\_id | Project ID of the project created to host the Serverless Network. |
| restricted\_access\_level\_name | Access level name. |
| restricted\_access\_level\_name\_id | Access level name id. |
| restricted\_service\_perimeter\_name | Service Perimeter name. |
| security\_project\_id | Project ID of the project created for KMS and Artifact Register. |
| security\_project\_number | Project number of the project created for KMS and Artifact Register. |
| serverless\_folder\_id | The folder created to allocate Serverless infra. |
| serverless\_project\_ids | Project ID of the projects created to deploy Serverless application. |
| serverless\_project\_numbers | Project number of the projects created to deploy Serverless applications. |
| service\_account\_email | The email of the Service Account created to be used by Cloud Serverless. |
| service\_subnet | The sub-network name created in harness. |
| service\_vpc | The network created for Cloud Serverless. |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->

## Requirements

These sections describe requirements for using this module.

### Software

* [Terraform](https://www.terraform.io/downloads.html) ~> v0.13+
* [Terraform Provider for GCP](https://github.com/terraform-providers/terraform-provider-google) < 5.0
* [Terraform Provider for GCP Beta](https://github.com/terraform-providers/terraform-provider-google-beta) >= 3.53, < 5.0

### Service Account

A service account can be used with required roles to execute this module:

* Organization Level:
  * Access Context Manager Editor: `roles/accesscontextmanager.policyEditor`
* Parent level - Organization or Folder level:
  * Folder Admin - `roles/resourcemanager.folderAdmin`
  * Project Creator - `roles/resourcemanager.projectCreator`
  * Project Deleter - `roles/resourcemanager.projectDeleter`
* Billing
  * Billing User - `roles/billing.user`

Know more about [Cloud Run Deployment Permissions](https://cloud.google.com/run/docs/reference/iam/roles#additional-configuration) or [Cloud Functions Deployment Permissions](https://cloud.google.com/functions/docs/reference/iam/roles#additional-configuration).

The [Project Factory module](https://registry.terraform.io/modules/terraform-google-modules/project-factory/google/latest) and the
[IAM module](https://registry.terraform.io/modules/terraform-google-modules/iam/google/latest) may be used in combination to provision a service account with the necessary roles applied.
