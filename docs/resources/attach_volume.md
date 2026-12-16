---
subcategory: "Storage"
page_title: "ABLESTACK Mold: cloudstack_attach_volume"
---

# cloudstack_attach_volume

Attach an existing data volume to a virtual machine.

```hcl
variable "vm_id" {
  type = string
}

variable "volume_id" {
  type = string
}

resource "cloudstack_attach_volume" "example" {
  volume_id          = var.volume_id
  virtual_machine_id = var.vm_id
}
```

Both IDs are required. Optionally set `device_id`. Read `attached` for the attachment status. Destroying the attachment detaches the volume.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `attached` | string | Read-only |
| `device_id` | number | Optional |
| `id` | string | Optional |
| `virtual_machine_id` | string | Required |
| `volume_id` | string | Required |
<!-- END generated schema -->
