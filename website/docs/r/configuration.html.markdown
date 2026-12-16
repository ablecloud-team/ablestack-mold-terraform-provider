---
page_title: "ABLESTACK: cloudstack_configuration"
description: |-
  Manage a Mold configuration setting.
---

# cloudstack_configuration

Manage a Mold configuration setting.

```hcl
resource "cloudstack_configuration" "example" {
  name  = var.setting_name
  value = var.setting_value
}
```

Set the required `name` and desired `value`. Choose the scope supported by the setting using `account_id`, `cluster_id`, `domain_id`, `image_store_uuid`, `store_id` or `zone_id`. Omitting a scope may affect the entire installation. Destroy resets the setting.
