---
subcategory: "Auto Scaling"
page_title: "ABLESTACK Mold: cloudstack_autoscale_vm_profile"
---

# cloudstack_autoscale_vm_profile

Creates an autoscale VM profile.

## Example Usage

```hcl
variable "networkids" {
  type = string
}

resource "cloudstack_autoscale_vm_profile" "profile1" {
  service_offering        = "2C4GB-Genie-Thin"
  template                = "Rocky Linux 9"
  zone                    = "Zone"
  destroy_vm_grace_period = "45s"

  other_deploy_params = {
    networkids  = var.networkids
    displayname = "profile1vm"
  }

  metadata = {
    mydata = "true"
  }
}
```

## Argument Reference

The following arguments are supported:

* `service_offering` - (Required) The name or ID of the service offering used
    for instances. Changing this forces a new resource to be created.

* `template` - (Required) The name or ID of the template used for instances.

* `zone` - (Required) The name or ID of the zone where instances will be
    created. Changing this forces a new resource to be created.

* `destroy_vm_grace_period` - (Optional) A time interval to wait for graceful
    shutdown of instances.

* `other_deploy_params` - (Optional) A mapping of additional params used when
    creating new instances.

* `counter_param_list` -  (Optional) Counter parameters for monitoring.

* `user_data` - (Optional) User data for VM initialization.

* `user_data_id` - (Optional) the ID of the Userdata.

* `user_data_details` - (Optional) Additional user data details.

* `autoscale_user_id` - (Optional) the ID of the user used to launch and destroy the VMs

* `display` - (Optional) Whether the profile is displayed to end users.

* `account_name` - (Optional) account that will own the autoscale VM profile.

* `project_id` - (Optional) an optional project for the autoscale VM profile.

* `domain_id` - (Optional) The domain ID where the profile exists.

* `metadata` - (Optional) A mapping of metadata key/values to assign to the
    resource.

## Attributes Reference

The following attributes are exported:

* `id` - The autoscale VM profile ID.

## Import

Autoscale VM profiles can be imported using the `id`, e.g.

```shell
$ terraform import cloudstack_autoscale_vm_profile.default eb22f91-7454-4107-89f4-36afcdf33021
```

*NOTE: Import acceptance test coverage is currently skipped due to an upstream
cloudstack-go issue.*

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account_name` | string | Optional |
| `autoscale_user_id` | string | Optional |
| `counter_param_list` | map(string) | Optional |
| `destroy_vm_grace_period` | string | Optional |
| `display` | bool | Optional |
| `domain_id` | string | Optional |
| `id` | string | Optional |
| `metadata` | map(string) | Optional |
| `other_deploy_params` | map(string) | Optional |
| `project_id` | string | Optional |
| `service_offering` | string | Required |
| `template` | string | Required |
| `user_data` | string | Optional |
| `user_data_details` | map(string) | Optional |
| `user_data_id` | string | Optional |
| `zone` | string | Required |
<!-- END generated schema -->
