---
subcategory: "Infrastructure"
page_title: "ABLESTACK Mold: cloudstack_pod"
---

# cloudstack_pod

Look up a Mold pod by name.

```hcl
data "cloudstack_pod" "example" {
  filter {
    name  = "name"
    value = "^Pod-1$"
  }
}
```

Provide a filter with a field name and regular expression. Select a unique pod. The result includes `pod_id`, `name`, `zone_id`, `gateway` and `netmask`.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `allocation_state` | string | Read-only |
| `capacity` | list(object) | Read-only |
| `end_ip` | string | Read-only |
| `gateway` | string | Read-only |
| `id` | string | Optional |
| `ip_ranges` | list(object) | Read-only |
| `name` | string | Read-only |
| `netmask` | string | Read-only |
| `pod_id` | string | Read-only |
| `start_ip` | string | Read-only |
| `vlan_id` | string | Read-only |
| `zone_id` | string | Read-only |
| `zone_name` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
