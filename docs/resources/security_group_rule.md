---
subcategory: "Network Services"
page_title: "ABLESTACK Mold: cloudstack_security_group_rule"
---

# cloudstack_security_group_rule

Authorizes and revokes both ingress and egress rulea for a given security group.

## Example Usage

```hcl
variable "security_group_id" {
  type = string
}

resource "cloudstack_security_group_rule" "web" {
  security_group_id = var.security_group_id

  rule {
    cidr_list = ["0.0.0.0/0"]
    protocol  = "tcp"
    ports     = ["80", "443"]
  }

  rule {
    cidr_list                = ["192.168.0.0/24", "192.168.1.0/25"]
    protocol                 = "tcp"
    ports                    = ["80-90", "443"]
    traffic_type             = "egress"
    user_security_group_list = ["group01", "group02"]
  }
}
```

## Argument Reference

The following arguments are supported:

* `security_group_id` - (Required) The security group ID for which to create
    the rules. Changing this forces a new resource to be created.

* `rule` - (Required) Can be specified multiple times. Each rule block supports
    fields documented below.

* `project` - (Optional) The name or ID of the project in which the security
    group is created. Changing this forces a new resource to be created.

* `parallelism` (Optional) Specifies how much rules will be created or deleted
    concurrently. (defaults 2)

The `rule` block supports:

* `cidr_list` - (Optional) A CIDR list to allow access to the given ports.

* `protocol` - (Required) The name of the protocol to allow. Valid options are:
    `tcp`, `udp`, `icmp`, `all` or a valid protocol number.

* `icmp_type` - (Optional) The ICMP type to allow, or `-1` to allow `any`. This
    can only be specified if the protocol is ICMP. (defaults 0)

* `icmp_code` - (Optional) The ICMP code to allow, or `-1` to allow `any`. This
    can only be specified if the protocol is ICMP. (defaults 0)

* `ports` - (Optional) List of ports and/or port ranges to allow. This can only
    be specified if the protocol is TCP, UDP, ALL or a valid protocol number.

* `traffic_type` - (Optional) The traffic type for the rule. Valid options are:
    `ingress` or `egress`. (defaults ingress)

* `user_security_group_list` - (Optional) A list of security groups to apply
    the rules to.

## Attributes Reference

The following attributes are exported:

* `id` - The security group ID for which the rules are created.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `id` | string | Optional |
| `parallelism` | number | Optional |
| `project` | string | Optional |
| `security_group_id` | string | Required |
| `rule` | set block | Required |
| `rule.cidr_list` | set(string) | Optional |
| `rule.icmp_code` | number | Optional |
| `rule.icmp_type` | number | Optional |
| `rule.ports` | set(string) | Optional |
| `rule.protocol` | string | Required |
| `rule.traffic_type` | string | Optional |
| `rule.user_security_group_list` | set(string) | Optional |
| `rule.uuids` | map(string) | Read-only |
<!-- END generated schema -->
