---
subcategory: "Identity and Access"
page_title: "ABLESTACK Mold: cloudstack_domain"
---

# cloudstack_domain

A `cloudstack_domain` data source retrieves information about a domain within ABLESTACK Mold.

## Example Usage

```hcl
data "cloudstack_domain" "my_domain" {
  filter {
    name  = "name"
    value = "ROOT"
  }
}
```

## Argument Reference

The following arguments are supported:

* `filter` - (Required) A block to filter the domains. The filter block supports the following:
  * `name` - (Required) The name of the filter.
  * `value` - (Required) The value of the filter.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the domain.
* `name` - The name of the domain.
* `network_domain` - The network domain for the domain.
* `parent_domain_id` - The ID of the parent domain.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `domain_id` | string | Read-only |
| `id` | string | Optional |
| `name` | string | Read-only |
| `network_domain` | string | Read-only |
| `parent_domain_id` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
