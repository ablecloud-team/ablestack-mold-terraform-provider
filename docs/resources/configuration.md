---
subcategory: "Offerings and Configuration"
page_title: "ABLESTACK Mold: cloudstack_configuration"
---

# cloudstack_configuration

Manage a Mold configuration setting.

```hcl
variable "setting_name" {
  type = string
}

variable "setting_value" {
  type = string
}

resource "cloudstack_configuration" "example" {
  name  = var.setting_name
  value = var.setting_value
}
```

Set the required `name` and desired `value`. Choose the scope supported by the setting using `account_id`, `cluster_id`, `domain_id`, `image_store_uuid`, `store_id` or `zone_id`. Omitting a scope may affect the entire installation. Destroy resets the setting.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account_id` | string | Optional |
| `category` | string | Read-only |
| `cluster_id` | string | Optional |
| `description` | string | Read-only |
| `domain_id` | string | Optional |
| `id` | string | Optional |
| `image_store_uuid` | string | Optional |
| `is_dynamic` | bool | Read-only |
| `name` | string | Required |
| `scope` | string | Read-only |
| `store_id` | string | Optional |
| `value` | string | Optional |
| `zone_id` | string | Optional |
<!-- END generated schema -->
