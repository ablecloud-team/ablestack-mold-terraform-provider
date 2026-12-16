---
subcategory: "Infrastructure"
page_title: "ABLESTACK Mold: cloudstack_cluster"
---

# cloudstack_cluster

For ABLESTACK Mold, use KVM. Other hypervisor fields are inherited API options and do not establish support in your deployment.

Adds a new cluster

## Example Usage

Basic usage:

```hcl
variable "pod_example_id" {
  type = string
}

variable "zone_example_id" {
  type = string
}

resource "cloudstack_cluster" "example" {
  cluster_name = "example"
  cluster_type = "CloudManaged"
  hypervisor   = "KVM"
  pod_id       = var.pod_example_id
  zone_id      = var.zone_example_id
}
```

## Argument Reference

The following arguments are supported:

* `allocation_state` - (Optional) Allocation state of this cluster for allocation of new resources.
* `cluster_name` - (Required) the cluster name.
* `cluster_type` - (Required) type of the cluster: CloudManaged, ExternalManaged.
* `guest_vswitch_name` - (Optional) Name of virtual switch used for guest traffic in the cluster. This would override zone wide traffic label setting..
* `guest_vswitch_type` - (Optional) Type of virtual switch used for guest traffic in the cluster. Allowed values are, vmwaresvs (for VMware standard vSwitch) and vmwaredvs (for VMware distributed vSwitch).
* `hypervisor` - (Required) hypervisor type of the cluster: XenServer,KVM,VMware,Hyperv,BareMetal,Simulator,Ovm3.
* `ovm3_cluster` - (Optional) Ovm3 native OCFS2 clustering enabled for cluster.
* `ovm3_pool` - (Optional) Ovm3 native pooling enabled for cluster.
* `ovm3_vip` - (Optional) Ovm3 vip to use for pool (and cluster).
* `password` - (Optional) the password for the host.
* `public_vswitch_name` - (Optional) Name of virtual switch used for public traffic in the cluster. This would override zone wide traffic label setting..
* `public_vswitch_type` - (Optional) Type of virtual switch used for public traffic in the cluster. Allowed values are, vmwaresvs (for VMware standard vSwitch) and vmwaredvs (for VMware distributed vSwitch).
* `pod_id` - (Required) the Pod ID for the host.
* `url` - (Optional) the URL.
* `username` - (Optional) the username for the cluster.
* `vsm_ip_address` - (Optional) the ipaddress of the VSM associated with this cluster.
* `vsm_password` - (Optional) the password for the VSM associated with this cluster.
* `vsm_username` - (Optional) the username for the VSM associated with this cluster.
* `zone_id` - (Required) the Zone ID for the cluster.


## Attributes Reference

The following attributes are exported:

* `id` - The instance ID.



## Import

Clusters can be imported; use `<CLUSTER ID>` as the import ID. For
example:

```shell
terraform import cloudstack_cluster.example 5cf69677-7e4b-4bf4-b868-f0b02bb72ee0
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `allocation_state` | string | Optional |
| `cluster_name` | string | Required |
| `cluster_type` | string | Required |
| `guest_vswitch_name` | string | Optional |
| `guest_vswitch_type` | string | Optional |
| `hypervisor` | string | Required |
| `id` | string | Optional |
| `ovm3_cluster` | string | Optional |
| `ovm3_pool` | string | Optional |
| `ovm3_vip` | string | Optional |
| `password` | string | Optional |
| `pod_id` | string | Required |
| `public_vswitch_name` | string | Optional |
| `public_vswitch_type` | string | Optional |
| `url` | string | Optional |
| `username` | string | Optional |
| `vsm_ip_address` | string | Optional |
| `vsm_password` | string | Optional |
| `vsm_username` | string | Optional |
| `zone_id` | string | Required |
<!-- END generated schema -->
