---
subcategory: "Infrastructure"
page_title: "ABLESTACK Mold: cloudstack_zone"
---

# cloudstack_zone

A `cloudstack_zone` resource manages a zone within ABLESTACK Mold.

## Example Usage
```hcl
resource "cloudstack_zone" "example" {
  name          = "example-zone"
  dns1          = "8.8.8.8"
  internal_dns1 = "8.8.4.4"
  network_type  = "Basic"
}
```
## Argument Reference

The following arguments are supported:

* `name` - (Required) The name of the zone.
* `dns1` - (Required) The DNS server  1 for the zone.
* `internal_dns1` - (Required) The internal DNS server  1 for the zone.
* `network_type` - (Required) The type of network to use for the zone.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the zone.
* `name` - The name of the zone.
* `dns1` - The DNS server  1 for the zone.
* `internal_dns1` - The internal DNS server  1 for the zone.
* `network_type` - The type of network to use for the zone.

## Import

Zones can be imported; use `<ZONEID>` as the import ID. For example:
```shell
$ terraform import cloudstack_zone.example <ZONEID>
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `allocation_state` | string | Optional |
| `dhcp_provider` | string | Optional |
| `dns1` | string | Required |
| `dns2` | string | Optional |
| `domain` | string | Optional |
| `domain_id` | string | Optional |
| `guest_cidr_address` | string | Optional |
| `id` | string | Optional |
| `internal_dns1` | string | Required |
| `internal_dns2` | string | Optional |
| `ip6_dns1` | string | Optional |
| `ip6_dns2` | string | Optional |
| `local_storage_enabled` | bool | Optional |
| `name` | string | Required |
| `network_type` | string | Required |
| `security_group_enabled` | bool | Optional |
<!-- END generated schema -->
