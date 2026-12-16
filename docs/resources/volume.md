---
subcategory: "Storage"
page_title: "ABLESTACK Mold: cloudstack_volume"
---

# cloudstack_volume

A `cloudstack_volume` resource manages a volume within ABLESTACK Mold.

## Example Usage

```hcl
variable "disk_offering_id" {
  type = string
}

variable "zone_id" {
  type = string
}

resource "cloudstack_volume" "example" {
  name             = "example-volume"
  disk_offering_id = var.disk_offering_id
  zone_id          = var.zone_id
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) The name of the volume. Forces new resource.
* `disk_offering_id` - (Required) The ID of the disk offering for the volume. Forces new resource.
* `zone_id` - (Required) The ID of the zone where the volume will be created. Forces new resource.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the volume.
* `name` - The name of the volume.
* `disk_offering_id` - The ID of the disk offering for the volume.
* `zone_id` - The ID of the zone where the volume resides.

## Import

Volumes can be imported; use `<VOLUMEID>` as the import ID. For example:

```shell
$ terraform import cloudstack_volume.example <VOLUMEID>
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `disk_offering_id` | string | Required |
| `id` | string | Optional |
| `name` | string | Required |
| `zone_id` | string | Required |
<!-- END generated schema -->
