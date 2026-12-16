---
subcategory: "Networking"
page_title: "ABLESTACK Mold: cloudstack_nic"
---

# cloudstack_nic

Creates an additional NIC to add a VM to the specified network.

## Example Usage

Basic usage:

```hcl
variable "network_id" {
  type = string
}

variable "virtual_machine_id" {
  type = string
}

resource "cloudstack_nic" "test" {
  network_id         = var.network_id
  ip_address         = "192.168.1.1"
  virtual_machine_id = var.virtual_machine_id
}
```

With MAC address:

```hcl
variable "network_id" {
  type = string
}

variable "virtual_machine_id" {
  type = string
}

resource "cloudstack_nic" "test" {
  network_id         = var.network_id
  ip_address         = "192.168.1.1"
  mac_address        = "02:1a:4b:3c:5d:6e"
  virtual_machine_id = var.virtual_machine_id
}
```

## Argument Reference

The following arguments are supported:

* `network_id` - (Required) The ID of the network to plug the NIC into. Changing
    this forces a new resource to be created.

* `ip_address` - (Optional) The IP address to assign to the NIC. Changing this
    forces a new resource to be created.

* `mac_address` - (Optional) The MAC address to assign to the NIC. If not specified,
    a MAC address will be automatically generated. Changing this forces a new resource
    to be created.

* `virtual_machine_id` - (Required) The ID of the virtual machine to which to
    attach the NIC. Changing this forces a new resource to be created.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the NIC.
* `ip_address` - The assigned IP address.
* `mac_address` - The assigned MAC address.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `id` | string | Optional |
| `ip_address` | string | Optional |
| `mac_address` | string | Optional |
| `network_id` | string | Required |
| `virtual_machine_id` | string | Required |
<!-- END generated schema -->
