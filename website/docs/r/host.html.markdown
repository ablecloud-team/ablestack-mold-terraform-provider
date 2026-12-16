---
page_title: "ABLESTACK: cloudstack_host"
description: |-
  Register a hypervisor host in Mold.
---

# cloudstack_host

Register a hypervisor host in Mold.

```hcl
resource "cloudstack_host" "example" {
  hypervisor      = "KVM"
  url             = var.host_url
  zone_id         = var.zone_id
  pod_id          = var.pod_id
  cluster_id      = var.cluster_id
  username        = var.host_user
  password        = var.host_password
  prevent_destroy = true
}
```

The hypervisor, URL, zone and pod are required. Choose at most one of `cluster_id` and `cluster_name`. Protect the state as it can contain host credentials. After import supply the URL and credentials explicitly and check for planned replacement before applying.
