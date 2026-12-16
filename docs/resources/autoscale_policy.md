---
subcategory: "Auto Scaling"
page_title: "ABLESTACK Mold: cloudstack_autoscale_policy"
---

# cloudstack_autoscale_policy

Creates an autoscale policy that defines when and how to scale virtual machines based on conditions.

## Example Usage

```hcl
variable "condition_scale_down_condition_id" {
  type = string
}

variable "counter_cpu_counter_id" {
  type = string
}

variable "domain_id" {
  type = string
}

resource "cloudstack_condition" "scale_up_condition" {
  counter_id          = var.counter_cpu_counter_id
  relational_operator = "GT"
  threshold           = 80.0
  account_name        = "admin"
  domain_id           = var.domain_id
}

resource "cloudstack_autoscale_policy" "scale_up_policy" {
  name          = "scale-up-policy"
  action        = "scaleup" # Case insensitive: scaleup/SCALEUP
  duration      = 300       # 5 minutes
  quiet_time    = 300       # 5 minutes
  condition_ids = [cloudstack_condition.scale_up_condition.id]
}

resource "cloudstack_autoscale_policy" "scale_down_policy" {
  name          = "scale-down-policy"
  action        = "scaledown" # Case insensitive: scaledown/SCALEDOWN
  duration      = 300
  quiet_time    = 600 # 10 minutes quiet time
  condition_ids = [var.condition_scale_down_condition_id]
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional) The name of the autoscale policy.

* `action` - (Required) The action to be executed when conditions are met. Valid values are:
  * `"scaleup"` or `"SCALEUP"` - Scale up (add instances)
  * `"scaledown"` or `"SCALEDOWN"` - Scale down (remove instances)

  **Note**: The action field is case-insensitive.

* `duration` - (Required) The duration in seconds for which the conditions must be true before the action is taken.

* `quiet_time` - (Optional) The cool down period in seconds during which the policy should not be evaluated after the action has been taken.

* `condition_ids` - (Required) A list of condition IDs that must all evaluate to true for the policy to trigger.

## Attributes Reference

The following attributes are exported:

* `id` - The autoscale policy ID.

## Import

Autoscale policies can be imported using the `id`, e.g.

```shell
$ terraform import cloudstack_autoscale_policy.default eb22f91-7454-4107-89f4-36afcdf33021
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `action` | string | Required |
| `condition_ids` | set(string) | Required |
| `duration` | number | Required |
| `id` | string | Optional |
| `name` | string | Optional |
| `quiet_time` | number | Optional |
<!-- END generated schema -->
