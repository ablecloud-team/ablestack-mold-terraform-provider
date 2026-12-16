---
page_title: "Import an existing VM"
---

# Import an existing VM

Back up encrypted state and confirm that no other workspace owns the VM.
Use a disposable copy of the state first. Define the matching configuration
with the correct zone, network, service offering and template, then obtain
the VM UUID and project from Mold. Import does not generate a complete HCL file.

```sh
terraform init
terraform import cloudstack_instance.probe "$MOLD_VM_UUID"
terraform state show cloudstack_instance.probe
terraform plan
```

Review the state output privately. Align project, boot mode, disk sizes and
power state before applying. A stopped VM may need `start_vm = false`.
Do not apply a replacement plan simply to finish an import. Other resources
can use a different import identifier. Consult the resource reference first.
