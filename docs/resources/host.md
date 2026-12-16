---
subcategory: "Infrastructure"
page_title: "ABLESTACK Mold: cloudstack_host"
---

# cloudstack_host

Register a hypervisor host in Mold.

```hcl
variable "cluster_id" {
  type = string
}

variable "host_password" {
  type      = string
  sensitive = true
}

variable "host_url" {
  type = string
}

variable "host_user" {
  type = string
}

variable "pod_id" {
  type = string
}

variable "zone_id" {
  type = string
}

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

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `allocation_state` | string | Optional |
| `cluster_id` | string | Optional |
| `cluster_name` | string | Optional |
| `create_timeout` | number | Optional |
| `destroy_timeout` | number | Optional |
| `force_destroy` | bool | Optional |
| `host_tags` | list(string) | Optional |
| `hypervisor` | string | Required |
| `id` | string | Optional |
| `name` | string | Read-only |
| `password` | string | Optional, sensitive |
| `pod_id` | string | Required |
| `prevent_destroy` | bool | Optional |
| `resource_state` | string | Read-only |
| `state` | string | Read-only |
| `url` | string | Required |
| `username` | string | Optional |
| `zone_id` | string | Required |
<!-- END generated schema -->
