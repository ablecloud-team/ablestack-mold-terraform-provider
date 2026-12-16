---
subcategory: "Networking"
page_title: "ABLESTACK Mold: cloudstack_network_offering"
---

# cloudstack_network_offering

Use this datasource to get information about a network offering for use in other resources.

### Example Usage

```hcl
data "cloudstack_network_offering" "net-off-data-source" {
  filter {
    name  = "name"
    value = "TestNetworkDisplay12"
  }
}
```

### Argument Reference

* `filter` - (Required) One or more name/value pairs to filter off of. You can apply filters on any exported attributes.

## Attributes Reference

The following attributes are exported:

* `name` - The name of the network offering.
* `display_text` - An alternate display text of the network offering.
* `guest_ip_type` - Guest type of the network offering, can be Shared or Isolated.
* `traffic_type` - The traffic type for the network offering, supported types are Public, Management, Control, Guest, Vlan or Storage.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `conserve_mode` | bool | Read-only |
| `display_text` | string | Read-only |
| `enable` | bool | Read-only |
| `for_nsx` | bool | Read-only |
| `for_vpc` | bool | Read-only |
| `guest_ip_type` | string | Read-only |
| `id` | string | Optional |
| `internet_protocol` | string | Read-only |
| `max_connections` | number | Read-only |
| `name` | string | Read-only |
| `network_mode` | string | Read-only |
| `network_rate` | number | Read-only |
| `routing_mode` | string | Read-only |
| `service_provider_list` | map(string) | Read-only |
| `specify_as_number` | bool | Read-only |
| `specify_ip_ranges` | bool | Read-only |
| `specify_vlan` | bool | Read-only |
| `supported_services` | set(string) | Read-only |
| `traffic_type` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
