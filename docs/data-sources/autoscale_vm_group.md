---
subcategory: "Auto Scaling"
page_title: "ABLESTACK Mold: cloudstack_autoscale_vm_group"
---

# cloudstack_autoscale_vm_group

Look up one Mold autoscale vm group. Use its ID or a unique name.

## Example usage

```hcl
variable "autoscale_vm_group_id" {
  type = string
}

data "cloudstack_autoscale_vm_group" "selected" {
  id = var.autoscale_vm_group_id
}
```

## Attributes Reference

The following attributes are exported:

* `id` - The autoscale VM group ID.

* `name` - The name of the autoscale VM group.

* `lbrule_id` - The load balancer rule ID.

* `min_members` - The minimum number of members.

* `max_members` - The maximum number of members.

* `vm_profile_id` - The VM profile ID.

* `interval` - The monitoring interval in seconds.

* `display` - Whether the group is displayed to end users.

* `state` - The current state of the group (enable or disable).

* `scaleup_policy_ids` - The list of scale-up policy IDs.

* `scaledown_policy_ids` - The list of scale-down policy IDs.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account_name` | string | Read-only |
| `available_virtual_machine_count` | number | Read-only |
| `domain_id` | string | Read-only |
| `id` | string | Optional |
| `interval` | number | Read-only |
| `lbrule_id` | string | Read-only |
| `max_members` | number | Read-only |
| `min_members` | number | Read-only |
| `name` | string | Optional |
| `project_id` | string | Read-only |
| `scaledown_policy_ids` | set(string) | Read-only |
| `scaleup_policy_ids` | set(string) | Read-only |
| `state` | string | Read-only |
| `vm_profile_id` | string | Read-only |
<!-- END generated schema -->
