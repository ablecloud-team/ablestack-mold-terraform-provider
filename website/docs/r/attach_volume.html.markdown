---
page_title: "ABLESTACK: cloudstack_attach_volume"
description: |-
  Attach an existing data volume to a virtual machine.
---

# cloudstack_attach_volume

Attach an existing data volume to a virtual machine.

```hcl
resource "cloudstack_attach_volume" "example" {
  volume_id          = var.volume_id
  virtual_machine_id = var.vm_id
}
```

Both IDs are required. Optionally set `device_id`. Read `attached` for the attachment status. Destroying the attachment detaches the volume.
