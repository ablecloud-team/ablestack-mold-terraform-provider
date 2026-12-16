---
subcategory: "Network Services"
page_title: "ABLESTACK Mold: cloudstack_ipaddress"
---

# cloudstack_ipaddress

Use this datasource to get information about a public ipaddress for use in other resources.

### Example Usage

```hcl
data "cloudstack_ipaddress" "ipaddress-data-source" {
  filter {
    name  = "zone_name"
    value = "DC"
  }
}
```

### Argument Reference

* `filter` - (Required) One or more name/value pairs to filter off of. You can apply filters on any exported attributes.

## Attributes Reference

The following attributes are exported:

* `is_portable` - Is public IP portable across the zones.
* `network_id` - The ID of the Network where ip belongs to.
* `vpc_id` - VPC id the ip belongs to.
* `zone_name` - The name of the zone the public IP address belongs to.
* `project` - The project name of the address.
* `ip_address` - Public IP address.
* `is_source_nat` - True if the IP address is a source nat address, false otherwise.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `id` | string | Optional |
| `ip_address` | string | Read-only |
| `is_portable` | bool | Read-only |
| `is_source_nat` | bool | Read-only |
| `network_id` | string | Read-only |
| `project` | string | Read-only |
| `tags` | map(string) | Optional |
| `vpc_id` | string | Read-only |
| `zone_name` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
