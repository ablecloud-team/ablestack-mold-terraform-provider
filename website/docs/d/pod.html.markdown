---
page_title: "ABLESTACK: cloudstack_pod"
description: |-
  Look up a Mold pod by name.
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
