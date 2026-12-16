---
subcategory: "Networking"
page_title: "ABLESTACK Mold: cloudstack_physical_network"
---

# cloudstack_physical_network

Creates a physical network

## Example Usage

Basic usage:

```hcl
variable "zone_example_id" {
  type = string
}

resource "cloudstack_physical_network" "example" {
  broadcast_domain_range = "ZONE"
  isolation_methods      = ["VLAN"]
  name                   = "example"
  network_speed          = "10G"
  tags                   = "vlan"
  zone_id                = var.zone_example_id
}
```

## Argument Reference

The following arguments are supported:

* `broadcast_domain_range` - (Optional) changeme.
* `domain_id` - (Optional) changeme.
* `isolation_methods` - (Optional) changeme.
* `name` - (Required) changeme.
* `network_speed` - (Optional) changeme.
* `tags` - (Optional) changeme.
* `vlan` - (Optional) changeme.
* `zone_id` - (Required) changeme.


## Attributes Reference

The following attributes are exported:

* `id` - The instance ID.


## Import

Physical networks can be imported; use `<PHYSICAL NETWORK ID>` as the import ID. For
example:

```shell
terraform import physical_network.example 5cf69677-7e4b-4bf4-b868-f0b02bb72ee0
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `broadcast_domain_range` | string | Optional |
| `domain_id` | string | Optional |
| `id` | string | Optional |
| `isolation_methods` | list(string) | Optional |
| `name` | string | Required |
| `network_speed` | string | Optional |
| `tags` | string | Optional |
| `vlan` | string | Optional |
| `zone_id` | string | Required |
<!-- END generated schema -->
