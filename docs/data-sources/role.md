---
subcategory: "Identity and Access"
page_title: "ABLESTACK Mold: cloudstack_role"
---

# cloudstack_role

Use this data source to get information about a role for use in other resources.

## Example Usage

```hcl
variable "initial_password" {
  type      = string
  sensitive = true
}

data "cloudstack_role" "admin" {
  filter {
    name  = "name"
    value = "Admin"
  }
}

resource "cloudstack_account" "example" {
  email        = "example@example.com"
  first_name   = "John"
  last_name    = "Doe"
  password     = var.initial_password
  username     = "johndoe"
  account_type = 1
  role_id      = data.cloudstack_role.admin.id
}
```

## Argument Reference

The following arguments are supported:

* `filter` - (Required) One or more name/value pairs to filter off of. See the example below for usage.

## Filter Example

```hcl
data "cloudstack_role" "admin" {
  filter {
    name  = "name"
    value = "Admin"
  }
}
```

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the role.
* `name` - The name of the role.
* `type` - The type of the role.
* `description` - The description of the role.
* `is_public` - Whether the role is public or not.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `description` | string | Read-only |
| `id` | string | Read-only |
| `is_public` | bool | Read-only |
| `name` | string | Read-only |
| `type` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
