---
subcategory: "Networking"
page_title: "ABLESTACK Mold: cloudstack_traffic_type"
---

# cloudstack_traffic_type

For ABLESTACK Mold, use KVM. Other hypervisor fields are inherited API options and do not establish support in your deployment.

Adds a traffic type to a physical network.

## Example Usage

```hcl
variable "zone_id" {
  type = string
}

resource "cloudstack_physical_network" "default" {
  name    = "test-physical-network"
  zone_id = var.zone_id
}

resource "cloudstack_traffic_type" "management" {
  physical_network_id = cloudstack_physical_network.default.id
  traffic_type        = "Management"

  kvm_network_label = "cloudbr0"
}

resource "cloudstack_traffic_type" "guest" {
  physical_network_id = cloudstack_physical_network.default.id
  traffic_type        = "Guest"

  kvm_network_label = "cloudbr1"
}
```

## Argument Reference

The following arguments are supported:

* `physical_network_id` - (Required) The ID of the physical network to which the traffic type is being added.
* `traffic_type` - (Required) The type of traffic (e.g., Management, Guest, Public, Storage).
* `kvm_network_label` - (Optional) The network name label of the physical device dedicated to this traffic on a KVM host.
* `vlan` - (Optional) The VLAN ID to be used for Management traffic by VMware host.
* `xen_network_label` - (Optional) The network name label of the physical device dedicated to this traffic on a XenServer host.
* `vmware_network_label` - (Optional) The network name label of the physical device dedicated to this traffic on a VMware host.
* `hyperv_network_label` - (Optional) The network name label of the physical device dedicated to this traffic on a HyperV host.
* `ovm3_network_label` - (Optional) The network name label of the physical device dedicated to this traffic on an OVM3 host.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the traffic type.

## Import

Traffic types can be imported using the traffic type ID, e.g.

```shell
terraform import cloudstack_traffic_type.management 5fb307e2-0e11-11ee-be56-0242ac120002
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `hyperv_network_label` | string | Optional |
| `id` | string | Optional |
| `isolation_method` | string | Optional |
| `kvm_network_label` | string | Optional |
| `ovm3_network_label` | string | Optional |
| `physical_network_id` | string | Required |
| `traffic_type` | string | Required |
| `vlan` | string | Optional |
| `vmware_network_label` | string | Optional |
| `xen_network_label` | string | Optional |
<!-- END generated schema -->
