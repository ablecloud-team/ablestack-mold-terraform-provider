//
// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.
//

package cloudstack

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"api_url": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"config", "profile"},
			},

			"api_key": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"config", "profile"},
				Sensitive:     true,
			},

			"secret_key": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"config", "profile"},
				Sensitive:     true,
			},

			"config": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"api_url", "api_key", "secret_key"},
			},

			"profile": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"api_url", "api_key", "secret_key"},
			},

			"http_get_only": {
				Type:     schema.TypeBool,
				Optional: true,
			},

			"ca_cert_file":         {Type: schema.TypeString, Optional: true},
			"insecure_skip_verify": {Type: schema.TypeBool, Optional: true},
			"timeout": {
				ValidateFunc: validation.IntAtLeast(1),
				Type:         schema.TypeInt,
				Optional:     true,
			},
		},

		DataSourcesMap: map[string]*schema.Resource{
			"cloudstack_autoscale_policy":          dataSourceCloudstackAutoscalePolicy(),
			"cloudstack_autoscale_vm_group":        dataSourceCloudstackAutoscaleVMGroup(),
			"cloudstack_autoscale_vm_profile":      dataSourceCloudstackAutoscaleVMProfile(),
			"cloudstack_condition":                 dataSourceCloudstackCondition(),
			"cloudstack_counter":                   dataSourceCloudstackCounter(),
			"cloudstack_template":                  dataSourceCloudstackTemplate(),
			"cloudstack_ssh_keypair":               dataSourceCloudstackSSHKeyPair(),
			"cloudstack_instance":                  dataSourceCloudstackInstance(),
			"cloudstack_network_offering":          dataSourceCloudstackNetworkOffering(),
			"cloudstack_zone":                      dataSourceCloudStackZone(),
			"cloudstack_service_offering":          dataSourceCloudstackServiceOffering(),
			"cloudstack_disk_offering":             dataSourceCloudstackDiskOffering(),
			"cloudstack_volume":                    dataSourceCloudstackVolume(),
			"cloudstack_vpc":                       dataSourceCloudstackVPC(),
			"cloudstack_vpc_offering":              dataSourceCloudstackVPCOffering(),
			"cloudstack_ipaddress":                 dataSourceCloudstackIPAddress(),
			"cloudstack_user":                      dataSourceCloudstackUser(),
			"cloudstack_vpn_connection":            dataSourceCloudstackVPNConnection(),
			"cloudstack_pod":                       dataSourceCloudstackPod(),
			"cloudstack_domain":                    dataSourceCloudstackDomain(),
			"cloudstack_project":                   dataSourceCloudstackProject(),
			"cloudstack_physical_network":          dataSourceCloudStackPhysicalNetwork(),
			"cloudstack_role":                      dataSourceCloudstackRole(),
			"cloudstack_cluster":                   dataSourceCloudstackCluster(),
			"cloudstack_limits":                    dataSourceCloudStackLimits(),
			"cloudstack_quota":                     dataSourceCloudStackQuota(),
			"cloudstack_quota_enabled":             dataSourceCloudStackQuotaEnabled(),
			"cloudstack_quota_tariff":              dataSourceCloudStackQuotaTariff(),
			"cloudstack_user_data":                 dataSourceCloudstackUserData(),
			"cloudstack_kubernetes_cluster_config": dataSourceCloudstackKubernetesClusterConfig(),
			"cloudstack_security_group":            dataSourceCloudstackSecurityGroup(),
			"cloudstack_vgpu_profile":              dataSourceCloudstackVgpuProfile(),
			"cloudstack_gpu_card":                  dataSourceCloudstackGpuCard(),
		},

		ResourcesMap: map[string]*schema.Resource{
			"cloudstack_affinity_group":                 resourceCloudStackAffinityGroup(),
			"cloudstack_attach_volume":                  resourceCloudStackAttachVolume(),
			"cloudstack_autoscale_policy":               resourceCloudStackAutoScalePolicy(),
			"cloudstack_autoscale_vm_group":             resourceCloudStackAutoScaleVMGroup(),
			"cloudstack_autoscale_vm_profile":           resourceCloudStackAutoScaleVMProfile(),
			"cloudstack_cni_configuration":              resourceCloudStackCniConfiguration(),
			"cloudstack_condition":                      resourceCloudStackCondition(),
			"cloudstack_configuration":                  resourceCloudStackConfiguration(),
			"cloudstack_counter":                        resourceCloudStackCounter(),
			"cloudstack_cluster":                        resourceCloudStackCluster(),
			"cloudstack_disk":                           resourceCloudStackDisk(),
			"cloudstack_egress_firewall":                resourceCloudStackEgressFirewall(),
			"cloudstack_firewall":                       resourceCloudStackFirewall(),
			"cloudstack_host":                           resourceCloudStackHost(),
			"cloudstack_instance":                       resourceCloudStackInstance(),
			"cloudstack_ipaddress":                      resourceCloudStackIPAddress(),
			"cloudstack_kubernetes_cluster":             resourceCloudStackKubernetesCluster(),
			"cloudstack_kubernetes_version":             resourceCloudStackKubernetesVersion(),
			"cloudstack_loadbalancer":                   resourceCloudStackLoadBalancer(),
			"cloudstack_loadbalancer_rule":              resourceCloudStackLoadBalancerRule(),
			"cloudstack_network":                        resourceCloudStackNetwork(),
			"cloudstack_network_acl":                    resourceCloudStackNetworkACL(),
			"cloudstack_network_acl_rule":               resourceCloudStackNetworkACLRule(),
			"cloudstack_network_acl_ruleset":            resourceCloudStackNetworkACLRuleset(),
			"cloudstack_nic":                            resourceCloudStackNIC(),
			"cloudstack_physical_network":               resourceCloudStackPhysicalNetwork(),
			"cloudstack_pod":                            resourceCloudStackPod(),
			"cloudstack_port_forward":                   resourceCloudStackPortForward(),
			"cloudstack_network_service_provider_state": resourceCloudStackNetworkServiceProviderState(),
			"cloudstack_private_gateway":                resourceCloudStackPrivateGateway(),
			"cloudstack_secondary_ipaddress":            resourceCloudStackSecondaryIPAddress(),
			"cloudstack_secondary_storage":              resourceCloudStackSecondaryStorage(),
			"cloudstack_security_group":                 resourceCloudStackSecurityGroup(),
			"cloudstack_security_group_rule":            resourceCloudStackSecurityGroupRule(),
			"cloudstack_ssh_keypair":                    resourceCloudStackSSHKeyPair(),
			"cloudstack_static_nat":                     resourceCloudStackStaticNAT(),
			"cloudstack_static_route":                   resourceCloudStackStaticRoute(),
			"cloudstack_storage_network_ip_range":       resourceCloudStackStorageNetworkIpRange(),
			"cloudstack_storage_pool":                   resourceCloudStackStoragePool(),
			"cloudstack_template":                       resourceCloudStackTemplate(),
			"cloudstack_traffic_type":                   resourceCloudStackTrafficType(),
			"cloudstack_vpc":                            resourceCloudStackVPC(),
			"cloudstack_vpc_offering":                   resourceCloudStackVPCOffering(),
			"cloudstack_vpn_connection":                 resourceCloudStackVPNConnection(),
			"cloudstack_vpn_customer_gateway":           resourceCloudStackVPNCustomerGateway(),
			"cloudstack_vpn_gateway":                    resourceCloudStackVPNGateway(),
			"cloudstack_network_offering":               resourceCloudStackNetworkOffering(),
			"cloudstack_disk_offering":                  resourceCloudStackDiskOffering(),
			"cloudstack_vlan_ip_range":                  resourceCloudstackVlanIpRange(),
			"cloudstack_volume":                         resourceCloudStackVolume(),
			"cloudstack_zone":                           resourceCloudStackZone(),
			"cloudstack_service_offering":               resourceCloudStackServiceOffering(),
			"cloudstack_system_service_offering":        resourceCloudStackSystemServiceOffering(),
			"cloudstack_account":                        resourceCloudStackAccount(),
			"cloudstack_project":                        resourceCloudStackProject(),
			"cloudstack_user":                           resourceCloudStackUser(),
			"cloudstack_domain":                         resourceCloudStackDomain(),
			"cloudstack_network_service_provider":       resourceCloudStackNetworkServiceProvider(),
			"cloudstack_role":                           resourceCloudStackRole(),
			"cloudstack_role_permission":                resourceCloudStackRolePermission(),
			"cloudstack_limits":                         resourceCloudStackLimits(),
			"cloudstack_snapshot_policy":                resourceCloudStackSnapshotPolicy(),
			"cloudstack_quota_tariff":                   resourceCloudStackQuotaTariff(),
			"cloudstack_user_data":                      resourceCloudStackUserData(),
		},

		ConfigureFunc: providerConfigure,
	}
}

func providerConfigure(d *schema.ResourceData) (any, error) {
	s := providerSettings{
		url:     d.Get("api_url").(string),
		key:     d.Get("api_key").(string),
		secret:  d.Get("secret_key").(string),
		file:    d.Get("config").(string),
		profile: d.Get("profile").(string),
		ca:      d.Get("ca_cert_file").(string),
	}
	if v, ok := d.GetOkExists("timeout"); ok {
		n := int64(v.(int))
		s.timeout = &n
	}
	if v, ok := d.GetOkExists("http_get_only"); ok {
		b := v.(bool)
		s.getOnly = &b
	}
	if v, ok := d.GetOkExists("insecure_skip_verify"); ok {
		b := v.(bool)
		s.insecure = &b
	}
	return s.client()
}
