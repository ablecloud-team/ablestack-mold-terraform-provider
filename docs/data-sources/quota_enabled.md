---
subcategory: "Projects and Quotas"
page_title: "ABLESTACK Mold: cloudstack_quota_enabled"
---

# cloudstack_quota_enabled

Use this data source to check whether the quota system is enabled in the ABLESTACK Mold management server.

## Example Usage

```hcl
# Check if quota system is enabled
data "cloudstack_quota_enabled" "quota_status" {
}

# Use the quota status in conditional logic
resource "cloudstack_quota_tariff" "cpu_tariff" {
  count = data.cloudstack_quota_enabled.quota_status.enabled ? 1 : 0

  name       = "CPU Usage Tariff"
  usage_type = 1
  value      = 0.05
}
```

## Argument Reference

This data source takes no arguments.

## Attribute Reference

The following attributes are exported:

* `enabled` - A boolean value indicating whether the quota system is enabled in ABLESTACK Mold.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `enabled` | bool | Read-only |
| `id` | string | Optional |
<!-- END generated schema -->
