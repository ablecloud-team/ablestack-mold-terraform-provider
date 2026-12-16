---
subcategory: "Storage"
page_title: "ABLESTACK Mold: cloudstack_disk_offering"
---

# cloudstack_disk_offering

Use this datasource to get information about a disk offering for use in other resources.

### Example Usage

```hcl
data "cloudstack_disk_offering" "disk-offering-data-source" {
  filter {
    name  = "name"
    value = "custom"
  }
}
```

### Argument Reference

* `filter` - (Required) One or more name/value pairs to filter off of. You can apply filters on any exported attributes.

## Attributes Reference

The following attributes are exported:

* `name` - The name of the disk offering.
* `display_text` - The display text of the disk offering.
* `disk_size` - The size of the disk offering in GB.
* `customized` - Whether the disk offering allows a custom disk size.
* `storage_type` - The storage type of the disk offering.
* `provisioning_type` - The provisioning type of the disk offering.
* `tags` - The storage tags for the disk offering.
* `display_offering` - Whether the disk offering is displayed to the end user.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `customized` | bool | Read-only |
| `disk_size` | number | Read-only |
| `display_offering` | bool | Read-only |
| `display_text` | string | Read-only |
| `id` | string | Optional |
| `name` | string | Read-only |
| `provisioning_type` | string | Read-only |
| `storage_type` | string | Read-only |
| `tags` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
