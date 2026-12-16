---
subcategory: "Network Services"
page_title: "ABLESTACK Mold: cloudstack_egress_firewall"
---

# cloudstack_egress_firewall

Creates egress firewall rules for a given network.

## Example Usage

```hcl
variable "network_id" {
  type = string
}

resource "cloudstack_egress_firewall" "default" {
  network_id = var.network_id

  rule {
    cidr_list      = ["10.0.0.0/8"]
    dest_cidr_list = ["192.168.0.0/16"]
    protocol       = "tcp"
    ports          = ["80", "1000-2000"]
  }
}
```

## Argument Reference

The following arguments are supported:

* `network_id` - (Required) The network ID for which to create the egress
    firewall rules. Changing this forces a new resource to be created.

* `managed` - (Optional) USE WITH CAUTION! If enabled all the egress firewall
    rules for this network will be managed by this resource. This means it will
    delete all firewall rules that are not in your config! (defaults false)

* `rule` - (Optional) Can be specified multiple times. Each rule block supports
    fields documented below. If `managed = false` at least one rule is required!

* `parallelism` (Optional) Specifies how much rules will be created or deleted
    concurrently. (defaults 2)

The `rule` block supports:

* `cidr_list` - (Optional) A CIDR list to allow access to the given ports.

* `dest_cidr_list` - (Optional) A CIDR list to restrict the destination of egress traffic.

* `protocol` - (Required) The name of the protocol to allow. Valid options are:
    `tcp`, `udp`, `icmp` and `all`.

* `icmp_type` - (Optional) The ICMP type to allow. This can only be specified if
    the protocol is ICMP.

* `icmp_code` - (Optional) The ICMP code to allow. This can only be specified if
    the protocol is ICMP.

* `ports` - (Optional) List of ports and/or port ranges to allow. This can only
    be specified if the protocol is TCP or UDP.

## Attributes Reference

The following attributes are exported:

* `id` - The network ID for which the egress firewall rules are created.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `id` | string | Optional |
| `managed` | bool | Optional |
| `network_id` | string | Required |
| `parallelism` | number | Optional |
| `project` | string | Optional |
| `rule` | set block | Optional |
| `rule.cidr_list` | set(string) | Optional |
| `rule.dest_cidr_list` | set(string) | Optional |
| `rule.icmp_code` | number | Optional |
| `rule.icmp_type` | number | Optional |
| `rule.ports` | set(string) | Optional |
| `rule.protocol` | string | Required |
| `rule.uuids` | map(string) | Read-only |
<!-- END generated schema -->
