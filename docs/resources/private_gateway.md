---
subcategory: "VPC and VPN"
page_title: "ABLESTACK Mold: cloudstack_private_gateway"
---

# cloudstack_private_gateway

Creates a private gateway for the given VPC.

*NOTE: private gateway can only be created using a ROOT account!*

## Example Usage

```hcl
variable "acl_id" {
  type = string
}

variable "vpc_id" {
  type = string
}

resource "cloudstack_private_gateway" "default" {
  gateway    = "10.0.0.1"
  ip_address = "10.0.0.2"
  netmask    = "255.255.255.252"
  vlan       = "200"
  vpc_id     = var.vpc_id
  acl_id     = var.acl_id
}
```

Example with VLAN overlap check bypass:

```hcl
variable "acl_id" {
  type = string
}

variable "vpc_id" {
  type = string
}

resource "cloudstack_private_gateway" "with_bypass" {
  gateway                   = "10.0.0.1"
  ip_address                = "10.0.0.2"
  netmask                   = "255.255.255.252"
  vlan                      = "200"
  vpc_id                    = var.vpc_id
  acl_id                    = var.acl_id
  bypass_vlan_overlap_check = true
}
```

## Argument Reference

The following arguments are supported:

* `gateway` - (Required) the gateway of the Private gateway. Changing this
    forces a new resource to be created.

* `ip_address` - (Required) the IP address of the Private gateway. Changing this forces
    a new resource to be created.

* `netmask` - (Required) The netmask of the Private gateway. Changing
    this forces a new resource to be created.

* `vlan` - (Required) The VLAN number (1-4095) the network will use.

* `physical_network_id` - (Optional) The ID of the physical network this private
    gateway belongs to.

* `network_offering` - (Optional) The name or ID of the network offering to use for
    the private gateways network connection.

* `acl_id` - (Required) The ACL ID that should be attached to the network.

* `vpc_id` - (Required) The VPC ID in which to create this Private gateway. Changing
    this forces a new resource to be created.

* `bypass_vlan_overlap_check` - (Optional) When set to true, bypasses the VLAN overlap
    check during private gateway creation. This allows creating private gateways with
    VLANs that may overlap with existing VLANs in the physical network. Defaults to
    false.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the private gateway.

## Import

Private gateways can be imported; use `<PRIVATE GATEWAY ID>` as the import ID. For
example:

```shell
terraform import cloudstack_private_gateway.default e42a24d2-46cb-4b18-9d41-382582fad309
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `acl_id` | string | Required |
| `bypass_vlan_overlap_check` | bool | Optional |
| `gateway` | string | Required |
| `id` | string | Optional |
| `ip_address` | string | Required |
| `netmask` | string | Required |
| `network_offering` | string | Optional |
| `physical_network_id` | string | Optional |
| `vlan` | string | Required |
| `vpc_id` | string | Required |
<!-- END generated schema -->
