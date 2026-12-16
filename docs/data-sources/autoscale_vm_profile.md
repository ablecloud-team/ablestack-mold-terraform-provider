---
subcategory: "Auto Scaling"
page_title: "ABLESTACK Mold: cloudstack_autoscale_vm_profile"
---

# cloudstack_autoscale_vm_profile

Look up one Mold autoscale vm profile. Supply the exact ID.

## Example usage

```hcl
variable "autoscale_vm_profile_id" {
  type = string
}

data "cloudstack_autoscale_vm_profile" "selected" {
  id = var.autoscale_vm_profile_id
}
```

## Attributes Reference

The following attributes are exported:

* `id` - The autoscale VM profile ID.

* `service_offering` - The service offering name or ID.

* `template` - The template name or ID.

* `zone` - The zone name or ID.

* `destroy_vm_grace_period` - The grace period for VM destruction.

* `counter_param_list` - Counter parameters for monitoring.

* `user_data` - User data for VM initialization.

* `user_data_details` - Additional user data details.

* `account_name` - The account name that owns the profile.

* `domain_id` - The domain ID where the profile exists.

* `display` - Whether the profile is displayed to end users.

* `other_deploy_params` - Additional deployment parameters.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account_name` | string | Read-only |
| `counter_param_list` | map(string) | Read-only |
| `destroy_vm_grace_period` | string | Read-only |
| `display` | bool | Read-only |
| `domain_id` | string | Read-only |
| `id` | string | Optional |
| `other_deploy_params` | map(string) | Read-only |
| `project_id` | string | Read-only |
| `service_offering` | string | Read-only |
| `template` | string | Read-only |
| `user_data` | string | Read-only |
| `user_data_details` | map(string) | Read-only |
| `zone` | string | Read-only |
<!-- END generated schema -->
