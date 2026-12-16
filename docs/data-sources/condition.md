---
subcategory: "Auto Scaling"
page_title: "ABLESTACK Mold: cloudstack_condition"
---

# cloudstack_condition

Look up one Mold condition. Supply the exact ID.

## Example usage

```hcl
variable "condition_id" {
  type = string
}

data "cloudstack_condition" "selected" {
  id = var.condition_id
}
```

## Attributes Reference

The following attributes are exported:

* `id` - The condition ID.

* `counter_id` - The counter ID being monitored.

* `relational_operator` - The relational operator for the condition.

* `threshold` - The threshold value.

* `account_name` - The account name that owns the condition.

* `domain_id` - The domain ID where the condition exists.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account_name` | string | Read-only |
| `counter_id` | string | Read-only |
| `domain_id` | string | Read-only |
| `id` | string | Optional |
| `project_id` | string | Read-only |
| `relational_operator` | string | Read-only |
| `threshold` | number | Read-only |
<!-- END generated schema -->
