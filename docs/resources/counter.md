---
subcategory: "Auto Scaling"
page_title: "ABLESTACK Mold: cloudstack_counter"
---

# cloudstack_counter

Creates a counter that can be used in autoscale conditions to monitor performance metrics.

## Example Usage

```hcl
variable "counter_provider" {
  type = string
}

resource "cloudstack_counter" "cpu_counter" {
  name             = "cpu-counter"
  counter_provider = var.counter_provider
  source           = "cpu"
  value            = "cpuused"
}

resource "cloudstack_counter" "memory_counter" {
  name             = "memory-counter"
  counter_provider = var.counter_provider
  source           = "memory"
  value            = "memoryused"
}
```

## Argument Reference

The following arguments are supported:

* `counter_provider` - (Required) The counter provider configured on the Mold deployment.

* `name` - (Required) The name of the counter.

* `source` - (Required) The source of the counter (e.g., "cpu", "memory", "network").

* `value` - (Required) The specific metric value to monitor (e.g., "cpuused", "memoryused").

## Attributes Reference

The following attributes are exported:

* `id` - The counter ID.

## Import

Counters can be imported using the `id`, e.g.

```shell
$ terraform import cloudstack_counter.default eb22f91-7454-4107-89f4-36afcdf33021
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `counter_provider` | string | Required |
| `id` | string | Optional |
| `name` | string | Required |
| `source` | string | Required |
| `value` | string | Required |
<!-- END generated schema -->
