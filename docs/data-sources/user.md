---
subcategory: "Identity and Access"
page_title: "ABLESTACK Mold: cloudstack_user"
---

# cloudstack_user

Use this datasource to get information about an ABLESTACK Mold user for use in other resources.

### Example Usage

```hcl
data "cloudstack_user" "user-data-source" {
  filter {
    name  = "first_name"
    value = "jon"
  }
}
```

### Argument Reference

* `filter` - (Required) One or more name/value pairs to filter off of. You can apply filters on any exported attributes.

## Attributes Reference

The following attributes are exported:

* `account` - The account name of the userg.
* `email` - The user email address.
* `first_name` - The user firstname.
* `last_name` - The user lastname.
* `username` - The user name

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account` | string | Read-only |
| `email` | string | Read-only |
| `first_name` | string | Read-only |
| `id` | string | Optional |
| `last_name` | string | Read-only |
| `username` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
