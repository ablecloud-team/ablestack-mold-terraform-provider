---
subcategory: "Auto Scaling"
page_title: "ABLESTACK Mold: cloudstack_autoscale_policy"
---

# cloudstack_autoscale_policy

Look up one Mold autoscale policy. Use its ID or a unique name.

## Example usage

```hcl
variable "autoscale_policy_id" {
  type = string
}

data "cloudstack_autoscale_policy" "selected" {
  id = var.autoscale_policy_id
}
```

## Attributes Reference

The following attributes are exported:

* `id` - The autoscale policy ID.

* `name` - The name of the policy.

* `action` - The action (SCALEUP or SCALEDOWN).

* `duration` - The duration in seconds.

* `quiet_time` - The quiet time in seconds.

* `condition_ids` - The list of condition IDs used by this policy.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account_name` | string | Read-only |
| `action` | string | Read-only |
| `condition_ids` | set(string) | Read-only |
| `domain_id` | string | Read-only |
| `duration` | number | Read-only |
| `id` | string | Optional |
| `name` | string | Optional |
| `project_id` | string | Read-only |
| `quiet_time` | number | Read-only |
<!-- END generated schema -->
