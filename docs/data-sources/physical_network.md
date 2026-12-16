---
subcategory: "Networking"
page_title: "ABLESTACK Mold: cloudstack_physical_network"
---

# cloudstack_physical_network

Use this data source to get information about a physical network.

## Example Usage

```hcl
data "cloudstack_physical_network" "default" {
  filter {
    name  = "name"
    value = "test-physical-network"
  }
}
```

## Argument Reference

The following arguments are supported:

* `filter` - (Required) One or more name/value pairs to filter off of.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the physical network.
* `name` - The name of the physical network.
* `zone` - The name of the zone where the physical network belongs to.
* `broadcast_domain_range` - The broadcast domain range for the physical network.
* `isolation_methods` - The isolation method for the physical network.
* `network_speed` - The speed for the physical network.
* `vlan` - The VLAN for the physical network.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `broadcast_domain_range` | string | Read-only |
| `id` | string | Optional |
| `isolation_methods` | list(string) | Read-only |
| `name` | string | Read-only |
| `network_speed` | string | Read-only |
| `vlan` | string | Read-only |
| `zone` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
