// Copyright 2022 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cloudrun

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GoogleCloudPlatform/cloud-foundation-toolkit/infra/blueprint-test/pkg/gcloud"
	"github.com/GoogleCloudPlatform/cloud-foundation-toolkit/infra/blueprint-test/pkg/tft"
	"github.com/GoogleCloudPlatform/cloud-foundation-toolkit/infra/blueprint-test/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/tidwall/gjson"
)

type Protocols struct {
	Protocol string
	Ports    []string
}

func GetLastSplitElement(value string, sep string) string {
	splitted := strings.Split(value, sep)
	return splitted[len(splitted)-1]
}

func getPolicyID(t *testing.T, orgID string) string {
	filter := fmt.Sprintf("parent:organizations/%s AND NOT scopes:*", orgID)
	t.Log("Getting Access Policy id.")
	id := gcloud.Run(t,
		fmt.Sprintf("access-context-manager policies list --organization %s --quiet", orgID),
		gcloud.WithCommonArgs([]string{"--filter", filter, "--format", "json"}),
	).Array()
	if len(id) == 0 {
		t.Log("Access Policy does not exists.")
		return "0"
	}
	acmD := GetLastSplitElement(id[0].Get("name").String(), "/")
	t.Logf("Access Policy successfully retrieved %s.", acmD)
	return acmD
}

// getResultFieldStrSlice parses a field of a results list into a string slice
func getResultFieldStrSlice(rs []gjson.Result, field string) []string {
	s := make([]string, 0)
	for _, r := range rs {
		s = append(s, r.Get(field).String())
	}
	return s
}

func TestSecureCloudRunStandalone(t *testing.T) {
	orgID := utils.ValFromEnv(t, "TF_VAR_org_id")
	policyID := getPolicyID(t, orgID)
	vars := map[string]interface{}{
		"access_context_manager_policy_id": policyID,
		"access_level_members":             []string{fmt.Sprintf("serviceAccount:%s", utils.ValFromEnv(t, "TF_VAR_sa_email"))},
		"domain":                           []string{utils.ValFromEnv(t, "DOMAIN")},
	}

	cloudRun := tft.NewTFBlueprintTest(t, tft.WithVars(vars))

	restrictedServices := []string{
		"accessapproval.googleapis.com",
		"adsdatahub.googleapis.com",
		"aiplatform.googleapis.com",
		"alloydb.googleapis.com",
		"analyticshub.googleapis.com",
		"apigee.googleapis.com",
		"apigeeconnect.googleapis.com",
		"artifactregistry.googleapis.com",
		"assuredworkloads.googleapis.com",
		"automl.googleapis.com",
		"baremetalsolution.googleapis.com",
		"batch.googleapis.com",
		"bigquery.googleapis.com",
		"bigquerydatapolicy.googleapis.com",
		"bigquerydatatransfer.googleapis.com",
		"bigquerymigration.googleapis.com",
		"bigqueryreservation.googleapis.com",
		"bigtable.googleapis.com",
		"binaryauthorization.googleapis.com",
		"cloud.googleapis.com",
		"cloudasset.googleapis.com",
		"cloudbuild.googleapis.com",
		"clouddebugger.googleapis.com",
		"clouddeploy.googleapis.com",
		"clouderrorreporting.googleapis.com",
		"cloudfunctions.googleapis.com",
		"cloudkms.googleapis.com",
		"cloudprofiler.googleapis.com",
		"cloudresourcemanager.googleapis.com",
		"cloudscheduler.googleapis.com",
		"cloudsearch.googleapis.com",
		"cloudtrace.googleapis.com",
		"composer.googleapis.com",
		"compute.googleapis.com",
		"connectgateway.googleapis.com",
		"contactcenterinsights.googleapis.com",
		"container.googleapis.com",
		"containeranalysis.googleapis.com",
		"containerfilesystem.googleapis.com",
		"containerregistry.googleapis.com",
		"containerthreatdetection.googleapis.com",
		"datacatalog.googleapis.com",
		"dataflow.googleapis.com",
		"datafusion.googleapis.com",
		"datamigration.googleapis.com",
		"dataplex.googleapis.com",
		"dataproc.googleapis.com",
		"datastream.googleapis.com",
		"dialogflow.googleapis.com",
		"dlp.googleapis.com",
		"dns.googleapis.com",
		"documentai.googleapis.com",
		"domains.googleapis.com",
		"eventarc.googleapis.com",
		"file.googleapis.com",
		"firebaseappcheck.googleapis.com",
		"firebaserules.googleapis.com",
		"firestore.googleapis.com",
		"gameservices.googleapis.com",
		"gkebackup.googleapis.com",
		"gkeconnect.googleapis.com",
		"gkehub.googleapis.com",
		"healthcare.googleapis.com",
		"iam.googleapis.com",
		"iamcredentials.googleapis.com",
		"iaptunnel.googleapis.com",
		"ids.googleapis.com",
		"integrations.googleapis.com",
		"kmsinventory.googleapis.com",
		"krmapihosting.googleapis.com",
		"language.googleapis.com",
		"lifesciences.googleapis.com",
		"logging.googleapis.com",
		"managedidentities.googleapis.com",
		"memcache.googleapis.com",
		"meshca.googleapis.com",
		"meshconfig.googleapis.com",
		"metastore.googleapis.com",
		"ml.googleapis.com",
		"monitoring.googleapis.com",
		"networkconnectivity.googleapis.com",
		"networkmanagement.googleapis.com",
		"networksecurity.googleapis.com",
		"networkservices.googleapis.com",
		"notebooks.googleapis.com",
		"opsconfigmonitoring.googleapis.com",
		"orgpolicy.googleapis.com",
		"osconfig.googleapis.com",
		"oslogin.googleapis.com",
		"privateca.googleapis.com",
		"pubsub.googleapis.com",
		"pubsublite.googleapis.com",
		"recaptchaenterprise.googleapis.com",
		"recommender.googleapis.com",
		"redis.googleapis.com",
		"retail.googleapis.com",
		"run.googleapis.com",
		"secretmanager.googleapis.com",
		"servicecontrol.googleapis.com",
		"servicedirectory.googleapis.com",
		"spanner.googleapis.com",
		"speakerid.googleapis.com",
		"speech.googleapis.com",
		"sqladmin.googleapis.com",
		"storage.googleapis.com",
		"storagetransfer.googleapis.com",
		"sts.googleapis.com",
		"texttospeech.googleapis.com",
		"timeseriesinsights.googleapis.com",
		"tpu.googleapis.com",
		"trafficdirector.googleapis.com",
		"transcoder.googleapis.com",
		"translate.googleapis.com",
		"videointelligence.googleapis.com",
		"vision.googleapis.com",
		"visionai.googleapis.com",
		"vmmigration.googleapis.com",
		"vpcaccess.googleapis.com",
		"webrisk.googleapis.com",
		"workflows.googleapis.com",
		"workstations.googleapis.com",
	}

	cloudRun.DefineVerify(
		func(assert *assert.Assertions) {
			location := "us-west1"
			serverlessProjectID := cloudRun.GetStringOutput("serverless_project_id")
			serverlessProjectNumber := cloudRun.GetStringOutput("serverless_project_number")
			securityProjectID := cloudRun.GetStringOutput("security_project_id")
			securityProjectNumber := cloudRun.GetStringOutput("security_project_number")
			networkName := cloudRun.GetStringOutput("service_vpc_name")
			connectorId := cloudRun.GetStringOutput("connector_id")
			cloudRunServiceIdentity := fmt.Sprintf("serviceAccount:service-%s@serverless-robot-prod.iam.gserviceaccount.com", serverlessProjectNumber)
			artifactRegistryServiceIdentity := fmt.Sprintf("serviceAccount:service-%s@gcp-sa-artifactregistry.iam.gserviceaccount.com", securityProjectNumber)
			servicePerimeterLink := fmt.Sprintf("accessPolicies/%s/servicePerimeters/%s", policyID, cloudRun.GetStringOutput("restricted_service_perimeter_name"))
			accessLevel := fmt.Sprintf("accessPolicies/%s/accessLevels/%s", policyID, cloudRun.GetStringOutput("restricted_access_level_name"))

			// VPC-SC Tests
			servicePerimeter := gcloud.Runf(t, "access-context-manager perimeters describe %s --policy %s", servicePerimeterLink, policyID)
			assert.Equal(servicePerimeterLink, servicePerimeter.Get("name").String(), fmt.Sprintf("service perimeter %s should exist", servicePerimeterLink))
			listLevels := utils.GetResultStrSlice(servicePerimeter.Get("status.accessLevels").Array())
			assert.Contains(listLevels, accessLevel, fmt.Sprintf("service perimeter %s should have access level %s", servicePerimeterLink, accessLevel))
			listServices := utils.GetResultStrSlice(servicePerimeter.Get("status.restrictedServices").Array())
			assert.Subset(listServices, restrictedServices, fmt.Sprintf("service perimeter %s should restrict %v", servicePerimeterLink, restrictedServices))

			// Network test
			opCloudRun := gcloud.Runf(t, "compute networks describe %s --project=%s", networkName, serverlessProjectID)
			assert.Equal("GLOBAL", opCloudRun.Get("routingConfig.routingMode").String(), fmt.Sprint("Routing Mode should be GLOBAL."))

			// Sub-network test
			subnetName := cloudRun.GetStringOutput("service_vpc_subnet_name")
			subNetRange := "10.0.0.0/28"
			subnet := gcloud.Runf(t, "compute networks subnets describe %s --region %s --project %s", subnetName, location, serverlessProjectID)
			assert.Equal(subnetName, subnet.Get("name").String(), fmt.Sprintf("subnet %s should exist", subnetName))
			assert.Equal(subNetRange, subnet.Get("ipCidrRange").String(), fmt.Sprintf("IP CIDR range %s should be", subNetRange))

			// Firewall - Deny all egress test
			denyAllEgressName := "fw-e-shared-restricted-65535-e-d-all-all-all"
			denyAllEgressRule := gcloud.Runf(t, "compute firewall-rules describe %s --project %s", denyAllEgressName, serverlessProjectID)
			assert.Equal(denyAllEgressName, denyAllEgressRule.Get("name").String(), fmt.Sprintf("firewall rule %s should exist", denyAllEgressName))
			assert.Equal("EGRESS", denyAllEgressRule.Get("direction").String(), fmt.Sprintf("firewall rule %s direction should be EGRESS", denyAllEgressName))
			assert.True(denyAllEgressRule.Get("logConfig.enable").Bool(), fmt.Sprintf("firewall rule %s should have log configuration enabled", denyAllEgressName))
			assert.Equal("0.0.0.0/0", denyAllEgressRule.Get("destinationRanges").Array()[0].String(), fmt.Sprintf("firewall rule %s destination ranges should be 0.0.0.0/0", denyAllEgressName))
			assert.Equal(1, len(denyAllEgressRule.Get("denied").Array()), fmt.Sprintf("firewall rule %s should have only one denied", denyAllEgressName))
			assert.Equal(1, len(denyAllEgressRule.Get("denied.0").Map()), fmt.Sprintf("firewall rule %s should have only one denied only with no ports", denyAllEgressName))
			assert.Equal("all", denyAllEgressRule.Get("denied.0.IPProtocol").String(), fmt.Sprintf("firewall rule %s should deny all protocols", denyAllEgressName))

			// Firewall - Allow Restricted APIs
			allowApiEgressName := "fw-e-shared-restricted-65534-e-a-allow-google-apis-all-tcp-443"
			allowApiEgressRule := gcloud.Runf(t, "compute firewall-rules describe %s --project %s", allowApiEgressName, serverlessProjectID)
			assert.Equal(allowApiEgressName, allowApiEgressRule.Get("name").String(), fmt.Sprintf("firewall rule %s should exist", allowApiEgressName))
			assert.Equal("EGRESS", allowApiEgressRule.Get("direction").String(), fmt.Sprintf("firewall rule %s direction should be EGRESS", allowApiEgressName))
			assert.True(allowApiEgressRule.Get("logConfig.enable").Bool(), fmt.Sprintf("firewall rule %s should have log configuration enabled", allowApiEgressName))
			assert.Equal("10.3.0.5", allowApiEgressRule.Get("destinationRanges").Array()[0].String(), fmt.Sprintf("firewall rule %s destination ranges should be %s", allowApiEgressName, subNetRange))
			assert.Equal(1, len(allowApiEgressRule.Get("allowed").Array()), fmt.Sprintf("firewall rule %s should have only one allowed", allowApiEgressName))
			assert.Equal(2, len(allowApiEgressRule.Get("allowed.0").Map()), fmt.Sprintf("firewall rule %s should have only one allowed only with protocol end ports", allowApiEgressName))
			assert.Equal("tcp", allowApiEgressRule.Get("allowed.0.IPProtocol").String(), fmt.Sprintf("firewall rule %s should allow tcp protocol", allowApiEgressName))
			assert.Equal(1, len(allowApiEgressRule.Get("allowed.0.ports").Array()), fmt.Sprintf("firewall rule %s should allow only one port", allowApiEgressName))
			assert.Equal("443", allowApiEgressRule.Get("allowed.0.ports.0").String(), fmt.Sprintf("firewall rule %s should allow port 443", allowApiEgressName))

			// Artifact Registry KMS tests
			keyRingName := "krg-secure-artifact-registry"
			keyRingFullName := fmt.Sprintf("projects/%s/locations/%s/keyRings/%s", securityProjectID, location, keyRingName)
			keyName := "key-secure-artifact-registry"
			keyFullName := fmt.Sprintf("projects/%s/locations/%s/keyRings/%s/cryptoKeys/%s", securityProjectID, location, keyRingName, keyName)

			kmsArtifactRegistryKeyring := gcloud.Runf(t, "kms keyrings describe %s --project %s --location %s", keyRingName, securityProjectID, location)
			assert.Equal(keyRingFullName, kmsArtifactRegistryKeyring.Get("name").String(), fmt.Sprintf("KMS keyring %s should exist", keyRingFullName))

			kmsArtifactRegistryKey := gcloud.Runf(t, "kms keys describe %s --project %s --location %s --keyring %s", keyName, securityProjectID, location, keyRingName)
			assert.Equal(keyFullName, kmsArtifactRegistryKey.Get("name").String(), fmt.Sprintf("KMS key %s should exist", keyFullName))

			// Encrypt and Decrypt roles for Cloud Run Service Identity test
			encryptDecryptRoles := []string{"roles/cloudkms.cryptoKeyEncrypter", "roles/cloudkms.cryptoKeyDecrypter"}
			iamFilter := fmt.Sprintf("bindings.members:'%s'", artifactRegistryServiceIdentity)
			iamOpts := gcloud.WithCommonArgs([]string{"--location", location, "--project", securityProjectID, "--keyring", keyRingName, "--flatten", "bindings", "--filter", iamFilter, "--format", "json"})
			kmsArtifactRegistryKeyIAM := gcloud.Run(t, fmt.Sprintf("kms keys get-iam-policy %s", keyName), iamOpts).Array()
			listRoles := getResultFieldStrSlice(kmsArtifactRegistryKeyIAM, "bindings.role")
			assert.Subset(listRoles, encryptDecryptRoles, "Artifact Registry should have %s 'roles/cloudkms.cryptoKeyEncrypter' and 'cloudkms.cryptoKeyDecrypter' roles", cloudRunServiceIdentity)

			// Atifact Registry tests
			artifactRegistryName := "rep-secure-cloud-run"
			artifactRegistryFullName := fmt.Sprintf("projects/%s/locations/us-west1/repositories/%s", securityProjectID, artifactRegistryName)
			artifactRegistry := gcloud.Runf(t, "artifacts repositories describe %s --location %s --project %s", artifactRegistryName, location, securityProjectID)
			assert.Equal(artifactRegistryFullName, artifactRegistry.Get("name").String(), fmt.Sprintf("KMS key %s should exist", artifactRegistryFullName))
			assert.Equal("DOCKER", artifactRegistry.Get("format").String(), fmt.Sprint("Format should be DOCKER"))
			assert.Equal(kmsArtifactRegistryKey.Get("name").String(), artifactRegistry.Get("kmsKeyName").String(), fmt.Sprintf("Artifact Registry should have encryption key %s", kmsArtifactRegistryKey.Get("name").String()))

			// Cloud Run Service Identity IAM test
			iamFilter = fmt.Sprintf("bindings.members:'%s'", cloudRunServiceIdentity)
			iamOpts = gcloud.WithCommonArgs([]string{"--location", location, "--project", securityProjectID, "--flatten", "bindings", "--filter", iamFilter, "--format", "json"})
			artifactRegistryIAMPolicy := gcloud.Run(t, fmt.Sprintf("artifacts repositories get-iam-policy %s", artifactRegistryName), iamOpts).Array()
			listRoles = getResultFieldStrSlice(artifactRegistryIAMPolicy, "bindings.role")
			assert.Subset(listRoles, []string{"roles/artifactregistry.reader"}, "Artifact Registry should have %s roles/artifactregistry.reader role", cloudRunServiceIdentity)

			// Service account test
			serviceAccountName := "sa-cloud-run"
			serviceAccountEmail := fmt.Sprintf("%s@%s.iam.gserviceaccount.com", serviceAccountName, serverlessProjectID)
			serviceAccountID := fmt.Sprintf("projects/%s/serviceAccounts/%s", serverlessProjectID, serviceAccountEmail)
			serviceAccount := gcloud.Runf(t, "iam service-accounts describe %s", serviceAccountEmail)
			assert.Equal(serviceAccountID, serviceAccount.Get("name").String(), fmt.Sprintf("Service Account %s should exist", serviceAccountID))

			//Cloud Run test
			expectedImage := fmt.Sprintf("%s-docker.pkg.dev/%s/%s/hello:latest", location, securityProjectID, artifactRegistryName)
			cloudRunName := "srv-secure-cloud-run"
			keyRingName = "krg-secure-cloud-run"
			keyRingFullName = fmt.Sprintf("projects/%s/locations/%s/keyRings/%s", securityProjectID, location, keyRingName)
			keyName = "key-secure-cloud-run"
			keyFullName = fmt.Sprintf("%s/cryptoKeys/%s", keyRingFullName, keyName)
			opCloudRun = gcloud.Runf(t, "run services describe %s --region=%s --project=%s", cloudRunName, location, serverlessProjectID)
			annotations := opCloudRun.Get("spec.template.metadata.annotations").Map()
			assert.Equal(cloudRunName, opCloudRun.Get("metadata.name").String(), fmt.Sprintf("Should have same id: %s", cloudRunName))
			assert.Equal("1", annotations["autoscaling.knative.dev/minScale"].String(), "Should have minScale equals to 1")
			assert.Equal("2", annotations["autoscaling.knative.dev/maxScale"].String(), "Should have maxScale equals to 2")
			assert.Equal(connectorId, annotations["run.googleapis.com/vpc-access-connector"].String(), fmt.Sprintf("Should have %s VPC Access Connector Id", connectorId))
			assert.Equal(expectedImage, opCloudRun.Get("spec.template.spec.containers.0.image").String(), fmt.Sprintf("Should have %s image.", expectedImage))
			assert.Equal(keyFullName, annotations["run.googleapis.com/encryption-key"].String(), fmt.Sprintf("Should have same encryption-Key: %s", keyFullName))

			// VPC test
			connectorName := "con-secure-cloud-run"
			expectedSubnet := fmt.Sprintf("sb-restricted-%s", location)
			expectedMachineType := "e2-micro"
			opVPCConnector := gcloud.Runf(t, "compute networks vpc-access connectors describe %s --region=%s --project=%s", connectorName, location, serverlessProjectID)
			assert.Equal(connectorId, opVPCConnector.Get("name").String(), fmt.Sprintf("Should have same id: %s", connectorId))
			assert.Equal(expectedSubnet, opVPCConnector.Get("subnet.name").String(), fmt.Sprintf("Should have same subnetwork: %s", expectedSubnet))
			assert.Equal(expectedMachineType, opVPCConnector.Get("machineType").String(), fmt.Sprintf("Should have same machineType: %s", expectedMachineType))
			assert.Equal("10", opVPCConnector.Get("maxInstances").String(), "Should have maxInstances equals to 10")
			assert.Equal("2", opVPCConnector.Get("minInstances").String(), "Should have minInstances equals to 2")
			assert.Equal("1000", opVPCConnector.Get("maxThroughput").String(), "Should have maxThroughput equals to 1000")
			assert.Equal("200", opVPCConnector.Get("minThroughput").String(), "Should have minThroughput equals to 200")

			// Cloud Armor tests
			expectedCloudArmorName := "cloud-armor-waf-policy"
			opCloudArmor := gcloud.Runf(t, "compute security-policies describe %s --project=%s", expectedCloudArmorName, serverlessProjectID).Array()
			assert.Equal(expectedCloudArmorName, opCloudArmor[0].Get("name").String(), fmt.Sprintf("Cloud Armor name should be %s", expectedCloudArmorName))

			// Load Balancer test
			expectedLbName := "tf-cr-lb-address"
			opLoadBalancer := gcloud.Runf(t, "compute addresses describe %s --global --project=%s", expectedLbName, serverlessProjectID).Array()
			assert.Equal(expectedLbName, opLoadBalancer[0].Get("name").String(), fmt.Sprintf("Load Balancer Name should be %s", expectedLbName))

			// Org Policy test
			for _, orgPolicy := range []struct {
				constraint    string
				allowedValues string
			}{
				{
					constraint:    "constraints/run.allowedVPCEgress",
					allowedValues: "private-ranges-only",
				},
				{
					constraint:    "constraints/run.allowedIngress",
					allowedValues: "is:internal-and-cloud-load-balancing",
				},
			} {
				orgArgs := gcloud.WithCommonArgs([]string{"--flatten", "listPolicy.allowedValues[]", "--format", "json"})
				opOrgPolicies := gcloud.Run(t, fmt.Sprintf("resource-manager org-policies describe %s --project=%s", orgPolicy.constraint, serverlessProjectID), orgArgs).Array()
				assert.Equal(orgPolicy.allowedValues, opOrgPolicies[0].Get("listPolicy.allowedValues").String(), fmt.Sprintf("Constraint %s should have policy %s", orgPolicy.constraint, orgPolicy.allowedValues))
			}
			// Firewall Rules
			for _, firewall_rules := range []struct {
				name       string
				direction  string
				ranges     []string
				targetTags []string
				sourceTags []string
				allow      []Protocols
			}{
				{
					name:       "fw-serverless-to-vpc-connector",
					direction:  "INGRESS",
					ranges:     []string{"107.178.230.64/26", "35.199.224.0/19"},
					targetTags: []string{"vpc-connector"},
					sourceTags: []string{},
					allow: []Protocols{Protocols{
						Protocol: "icmp",
						Ports:    []string{},
					},
						Protocols{
							Protocol: "tcp",
							Ports:    []string{"667"},
						},
						Protocols{
							Protocol: "udp",
							Ports:    []string{"665", "666"},
						}},
				},
				{
					name:       "fw-vpc-connector-to-serverless",
					direction:  "EGRESS",
					ranges:     []string{"107.178.230.64/26", "35.199.224.0/19"},
					targetTags: []string{"vpc-connector"},
					sourceTags: []string{},
					allow: []Protocols{Protocols{
						Protocol: "icmp",
						Ports:    []string{},
					},
						Protocols{
							Protocol: "tcp",
							Ports:    []string{"667"},
						},
						Protocols{
							Protocol: "udp",
							Ports:    []string{"665", "666"},
						}},
				},
				{
					name:       "fw-vpc-connector-health-checks",
					direction:  "INGRESS",
					ranges:     []string{"130.211.0.0/22", "35.191.0.0/16", "108.170.220.0/23"},
					targetTags: []string{"vpc-connector"},
					sourceTags: []string{},
					allow: []Protocols{
						Protocols{
							Protocol: "tcp",
							Ports:    []string{"667"},
						},
					},
				},
				{
					name:       "fw-vpc-connector-requests",
					direction:  "INGRESS",
					ranges:     []string{},
					sourceTags: []string{"vpc-connector"},
					targetTags: []string{},
					allow: []Protocols{Protocols{
						Protocol: "icmp",
						Ports:    []string{},
					},
						Protocols{
							Protocol: "tcp",
							Ports:    []string{},
						},
						Protocols{
							Protocol: "udp",
							Ports:    []string{},
						},
					},
				},
				{
					name:       "fw-vpc-connector-to-lb",
					direction:  "EGRESS",
					ranges:     []string{"0.0.0.0/0"},
					targetTags: []string{"vpc-connector"},
					sourceTags: []string{},
					allow: []Protocols{Protocols{
						Protocol: "tcp",
						Ports:    []string{"80"},
					},
					},
				},
			} {
				fwRule := gcloud.Runf(t, "compute firewall-rules describe %s --project %s", firewall_rules.name, serverlessProjectID)
				assert.Equal(firewall_rules.name, fwRule.Get("name").String(), fmt.Sprintf("firewall rule %s should exist", firewall_rules.name))
				assert.Equal(firewall_rules.direction, fwRule.Get("direction").String(), fmt.Sprintf("firewall rule %s direction should be %s", firewall_rules.name, firewall_rules.direction))
				assert.False(fwRule.Get("disabled").Bool(), fmt.Sprintf("firewall rule %s should be ENABLED", firewall_rules.name))
				assert.True(fwRule.Get("logConfig.enable").Bool(), fmt.Sprintf("firewall rule %s should have log configuration enabled", firewall_rules.name))
				assert.Equal("INCLUDE_ALL_METADATA", fwRule.Get("logConfig.metadata").String(), fmt.Sprintf("firewall rule %s should have log configuration metadata as INCLUDE_ALL_METADATA", firewall_rules.name))

				if firewall_rules.direction == "EGRESS" {
					assert.Equal(utils.GetResultStrSlice(fwRule.Get("destinationRanges").Array()), firewall_rules.ranges, fmt.Sprintf("firewall rule %s destination ranges should be %v", firewall_rules.name, firewall_rules.ranges))
				} else {
					assert.Equal(utils.GetResultStrSlice(fwRule.Get("sourceRanges").Array()), firewall_rules.ranges, fmt.Sprintf("firewall rule %s source ranges should be %v", firewall_rules.name, firewall_rules.ranges))
				}

				assert.Equal(firewall_rules.targetTags, utils.GetResultStrSlice(fwRule.Get("targetTags").Array()), fmt.Sprintf("firewall rule %s target tags should be %v", firewall_rules.name, firewall_rules.targetTags))
				assert.Equal(firewall_rules.sourceTags, utils.GetResultStrSlice(fwRule.Get("sourceTags").Array()), fmt.Sprintf("firewall rule %s source tags should be %v", firewall_rules.name, firewall_rules.sourceTags))

				assert.Equal(len(firewall_rules.allow), len(utils.GetResultStrSlice(fwRule.Get("allowed").Array())), fmt.Sprintf("firewall rule %s should have %d allowed", firewall_rules.name, len(firewall_rules.allow)))
				for _, allow := range firewall_rules.allow {
					assert.Contains(getResultFieldStrSlice(fwRule.Get("allowed").Array(), "IPProtocol"), allow.Protocol, fmt.Sprintf("firewall rule %s should allow %v protocol", firewall_rules.name, allow.Protocol))
					allowed := fwRule.Get("allowed").Array()
					for _, protocol := range allowed {
						if protocol.Get("IPProtocol").String() == allow.Protocol {
							assert.Equal(utils.GetResultStrSlice(protocol.Get("ports").Array()), allow.Ports, fmt.Sprintf("firewall rule %s should allow only %s port to the protocol %s ", firewall_rules.name, allow.Ports, allow.Protocol))
						}
					}
				}
			}

		})

	cloudRun.Test()
}
