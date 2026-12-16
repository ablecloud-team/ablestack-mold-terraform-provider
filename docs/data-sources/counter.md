---
subcategory: "Auto Scaling"
page_title: "ABLESTACK Mold: cloudstack_counter"
---

# cloudstack_counter

Look up one Mold counter. Use its ID or a unique name.

## Example usage

```hcl
variable "counter_id" {
  type = string
}

data "cloudstack_counter" "selected" {
  id = var.counter_id
}
```

## Attributes Reference

The following attributes are exported:

* `id` - The counter ID.

* `name` - The name of the counter.

* `source` - The source of the counter.

* `value` - The metric value monitored by the counter.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `counter_provider` | string | Read-only |
| `id` | string | Optional |
| `name` | string | Optional |
| `source` | string | Read-only |
| `value` | string | Read-only |
<!-- END generated schema -->
