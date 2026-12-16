---
subcategory: "VPC and VPN"
page_title: "ABLESTACK Mold: cloudstack_vpn_connection"
---

# cloudstack_vpn_connection

Use this datasource to get information about a vpn connection for use in other resources.

### Example Usage

```hcl
variable "connection_id" {
  type = string
}

data "cloudstack_vpn_connection" "connection" {
  filter {
    name  = "id"
    value = "^${var.connection_id}$"
  }
}
```

### Argument Reference

* `filter` - (Required) One or more name/value pairs to filter off of. You can apply filters on any exported attributes.

## Attributes Reference

The following attributes are exported:

* `s2s_customer_gateway_id` - The customer gateway ID.
* `s2s_vpn_gateway_id` - The vpn gateway ID.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `id` | string | Optional |
| `s2s_customer_gateway_id` | string | Read-only |
| `s2s_vpn_gateway_id` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
