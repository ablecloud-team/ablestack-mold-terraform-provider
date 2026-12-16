---
subcategory: "Storage"
page_title: "ABLESTACK Mold: cloudstack_volume"
---

# cloudstack_volume

Use this datasource to get information about a volume for use in other resources.

### Example Usage

```hcl
data "cloudstack_volume" "volume-data-source" {
  filter {
    name  = "name"
    value = "TestVolume"
  }
}
```

### Argument Reference

* `filter` - (Required) One or more name/value pairs to filter off of. You can apply filters on any exported attributes.

## Attributes Reference

The following attributes are exported:

* `name` - Name of the disk volume.
* `disk_offering_id` - ID of the disk offering.
* `zone_id` - ID of the availability zone.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `disk_offering_id` | string | Read-only |
| `id` | string | Optional |
| `name` | string | Read-only |
| `zone_id` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
