---
subcategory: "Infrastructure"
page_title: "ABLESTACK Mold: cloudstack_storage_pool"
---

# cloudstack_storage_pool

For ABLESTACK Mold, use KVM. Other hypervisor fields are inherited API options and do not establish support in your deployment.

Creates a storage pool.

## Example Usage

This administrator example registers NFS on KVM. For an existing Glue RBD pool, choose a compatible offering instead of registering the pool again.

```hcl
variable "cluster_id" {
  type = string
}

variable "nfs_url" {
  type = string
}

variable "pod_id" {
  type = string
}

variable "zone_id" {
  type = string
}

resource "cloudstack_storage_pool" "shared" {
  name       = "shared-nfs"
  url        = var.nfs_url
  zone_id    = var.zone_id
  cluster_id = var.cluster_id
  pod_id     = var.pod_id
  scope      = "CLUSTER"
  hypervisor = "KVM"
}
```

## Argument Reference

The following arguments are supported:

* `cluster_id` - (Optional) the cluster ID for the storage pool.
* `hypervisor` - (Optional) hypervisor type of the hosts in zone that will be attached to this storage pool. Use KVM for Mold.
* `name` - (Required) the name for the storage pool.
* `pod_id` - (Optional) the Pod ID for the storage pool.
* `storage_provider` - (Optional) the storage provider name.
* `scope` - (Optional) the scope of the storage: cluster or zone.
* `state` - (Optional) the state of the storage pool.
* `tags` - (Optional) the tags for the storage pool.
* `url` - (Required) the URL of the storage pool.
* `zone_id` - (Required) the Zone ID for the storage pool.


## Attributes Reference

The following attributes are exported:

* `id` - The storage pool ID.



## Import

Storage pools can be imported; use `<STORAGE POOL ID>` as the import ID. For
example:

```shell
terraform import cloudstack_storage_pool.example 5cf69677-7e4b-4bf4-b868-f0b02bb72ee0
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `cluster_id` | string | Optional |
| `hypervisor` | string | Optional |
| `id` | string | Optional |
| `name` | string | Required |
| `pod_id` | string | Optional |
| `scope` | string | Optional |
| `state` | string | Optional |
| `storage_provider` | string | Optional |
| `tags` | string | Optional |
| `url` | string | Required |
| `zone_id` | string | Required |
<!-- END generated schema -->
