---
subcategory: "Projects and Quotas"
page_title: "ABLESTACK Mold: cloudstack_limits"
---

# cloudstack_limits

Use this data source to retrieve information about ABLESTACK Mold resource limits for accounts, domains, and projects.

## Example Usage

```hcl
# Get all resource limits for a specific domain
data "cloudstack_limits" "domain_limits" {
  domain_id = "domain-uuid"
}

# Get instance limits for a specific account
data "cloudstack_limits" "account_instance_limits" {
  type      = "instance"
  account   = "acct1"
  domain_id = "domain-uuid"
}

# Get primary storage limits for a project
data "cloudstack_limits" "project_storage_limits" {
  type    = "primarystorage"
  project = "project-uuid"
}
```

## Argument Reference

The following arguments are supported:

* `type` - (Optional) The type of resource to list the limits. Available types are:
  * `instance`
  * `ip`
  * `volume`
  * `snapshot`
  * `template`
  * `project`
  * `network`
  * `vpc`
  * `cpu`
  * `memory`
  * `primarystorage`
  * `secondarystorage`
* `account` - (Optional) List resources by account. Must be used with the `domain_id` parameter.
* `domain_id` - (Optional) List only resources belonging to the domain specified.
* `project` - (Optional) List resource limits by project.

## Attributes Reference

The following attributes are exported:

* `limits` - A list of resource limits. Each limit has the following attributes:
  * `resourcetype` - The type of resource.
  * `resourcetypename` - The name of the resource type.
  * `max` - The maximum number of the resource. A value of `-1` indicates unlimited resources. A value of `0` means zero resources are allowed, though the ABLESTACK Mold API may return `-1` for a limit set to `0`.
  * `account` - The account of the resource limit.
  * `domain` - The domain name of the resource limit.
  * `domain_id` - The domain ID of the resource limit.
  * `project` - The project name of the resource limit.
  * `projectid` - The project ID of the resource limit.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account` | string | Optional |
| `domain_id` | string | Optional |
| `id` | string | Optional |
| `limits` | list(object) | Read-only |
| `project` | string | Optional |
| `type` | string | Optional |
<!-- END generated schema -->
