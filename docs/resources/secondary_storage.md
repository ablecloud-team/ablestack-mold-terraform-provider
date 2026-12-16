---
subcategory: "Infrastructure"
page_title: "ABLESTACK Mold: cloudstack_secondary_storage"
---

# cloudstack_secondary_storage

Create secondary storage

## Example Usage

Basic usage:

```hcl
variable "zone_example_id" {
  type = string
}

resource "cloudstack_secondary_storage" "example" {
  name             = "example"
  storage_provider = "NFS"
  url              = "nfs://storage.example.com/export/secondary"
  zone_id          = var.zone_example_id
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional) the name for the image store.
* `storage_provider` - (Required) the image store provider name.
* `url` - (Optional) the URL for the image store.
* `zone_id` - (Optional) the Zone ID for the image store.


## Attributes Reference

The following attributes are exported:

* `id` - The instance ID.



## Import

changeme can be imported; use `<ZONE ID>` as the import ID. For
example:

```shell
terraform import cloudstack_secondary_storage.example 5cf69677-7e4b-4bf4-b868-f0b02bb72ee0
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `id` | string | Optional |
| `name` | string | Optional |
| `storage_provider` | string | Required |
| `url` | string | Optional |
| `zone_id` | string | Optional |
<!-- END generated schema -->
