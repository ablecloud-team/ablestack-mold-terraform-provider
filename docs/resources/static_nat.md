---
subcategory: "Network Services"
page_title: "ABLESTACK Mold: cloudstack_static_nat"
---

# cloudstack_static_nat

Enables static NAT for a given IP address

## Example Usage

```hcl
variable "ip_address_id" {
  type = string
}

variable "virtual_machine_id" {
  type = string
}

resource "cloudstack_static_nat" "default" {
  ip_address_id      = var.ip_address_id
  virtual_machine_id = var.virtual_machine_id
}
```

## Argument Reference

The following arguments are supported:

* `ip_address_id` - (Required) The public IP address ID for which static
    NAT will be enabled. Changing this forces a new resource to be created.

* `virtual_machine_id` - (Required) The virtual machine ID to enable the
    static NAT feature for. Changing this forces a new resource to be created.

* `vm_guest_ip` - (Optional) The virtual machine IP address to forward the
    static NAT traffic to (useful when the virtual machine has secondary
    NICs or IP addresses). Changing this forces a new resource to be created.

* `project` - (Optional) The name or ID of the project to deploy this
    instance to. Changing this forces a new resource to be created.

## Attributes Reference

The following attributes are exported:

* `id` - The static nat ID.
* `vm_guest_ip` - The IP address of the virtual machine that is used
    to forward the static NAT traffic to.

## Import

Static NAT can be imported; use the `<IPADDRESSID>` for which static NAT is
enabled as the import ID. For example:

```shell
$ terraform import cloudstack_static_nat.default 6226ea4d-9cbe-4cc9-b30c-b9532146da5b
```

When importing into a project you need to prefix the import ID with the project name:

```shell
$ terraform import cloudstack_static_nat.default my-project/6226ea4d-9cbe-4cc9-b30c-b9532146da5b
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `id` | string | Optional |
| `ip_address_id` | string | Required |
| `project` | string | Optional |
| `virtual_machine_id` | string | Required |
| `vm_guest_ip` | string | Optional |
<!-- END generated schema -->
