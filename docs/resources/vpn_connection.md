---
subcategory: "VPC and VPN"
page_title: "ABLESTACK Mold: cloudstack_vpn_connection"
---

# cloudstack_vpn_connection

Creates a site to site VPN connection.

## Example Usage

Basic usage:

```hcl
variable "customer_gateway_id" {
  type = string
}

variable "vpn_gateway_id" {
  type = string
}

resource "cloudstack_vpn_connection" "default" {
  customer_gateway_id = var.customer_gateway_id
  vpn_gateway_id      = var.vpn_gateway_id
}
```

## Argument Reference

The following arguments are supported:

* `customer_gateway_id` - (Required) The Customer Gateway ID to connect.
    Changing this forces a new resource to be created.

* `vpn_gateway_id` - (Required) The VPN Gateway ID to connect. Changing
    this forces a new resource to be created.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the VPN Connection.

## Import

VPN Connections can be imported using the `id`, e.g.

```shell
$ terraform import cloudstack_vpn_connection.default eb22f91-7454-4107-89f4-36afcdf33021
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `customer_gateway_id` | string | Required |
| `id` | string | Optional |
| `vpn_gateway_id` | string | Required |
<!-- END generated schema -->
