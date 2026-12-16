---
subcategory: "Compute"
page_title: "ABLESTACK Mold: cloudstack_instance"
---

# cloudstack_instance

Use this datasource to get information about an instance for use in other resources.

### Example Usage

```hcl
data "cloudstack_instance" "my_instance" {
  filter {
    name  = "name"
    value = "server-a"
  }

  nic {
    ip_address = "10.1.1.37"
  }
}
```

### Argument Reference

* `filter` - (Required) One or more name/value pairs to filter off of. You can apply filters on any exported attributes.
* `project` - (Optional) The name or ID of the project the instance is deployed in. Required to find instances that belong to a project.

## Attributes Reference

The following attributes are exported:

* `instance_id` - The ID of the virtual machine.
* `account` - The account associated with the virtual machine.
* `project` - The project the virtual machine is associated with.
* `display_name` - The user generated name. The name of the virtual machine is returned if no displayname exists.
* `state` - The state of the virtual machine.
* `host_id` - The ID of the host for the virtual machine.
* `zone_id` - The ID of the availability zone for the virtual machine.
* `created` - The date when this virtual machine was created.
* `nic` - The list of nics associated with vm.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account` | string | Read-only |
| `created` | string | Read-only |
| `display_name` | string | Read-only |
| `host_id` | string | Read-only |
| `id` | string | Optional |
| `instance_id` | string | Read-only |
| `project` | string | Optional |
| `state` | string | Read-only |
| `tags` | map(string) | Optional |
| `zone_id` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
| `nic` | list block | Optional |
| `nic.ip_address` | string | Optional |
<!-- END generated schema -->
