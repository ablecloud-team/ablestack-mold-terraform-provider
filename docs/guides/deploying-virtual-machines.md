---
page_title: "Deploy a KVM virtual machine"
---

# Deploy a KVM virtual machine

Start with an existing network, an executable KVM template in Ready state and
an offering that matches primary storage. The example was exercised with
Rocky Linux 9, a 2 vCPU / 4 GiB thin offering, an existing L2 network and a
100 GiB root volume on Glue RBD. Those sizes come from the offering and
template. Use a unique VM name and an isolated state.

<!-- VM example -->
```hcl
terraform {
  required_providers {
    cloudstack = {
      source  = "ablecloud-team/ablestack"
      version = "~> 0.2.0"
    }
  }
}

provider "cloudstack" {}

variable "zone_id" { type = string }
variable "network_id" { type = string }
variable "offering" { type = string }
variable "template" { type = string }
variable "name" { type = string }
variable "label" { type = string }
data "cloudstack_zone" "target" {
  filter {
    name  = "id"
    value = "^${var.zone_id}$"
  }
}
resource "cloudstack_instance" "probe" {
  name             = var.name
  display_name     = var.label
  zone             = data.cloudstack_zone.target.id
  network_id       = var.network_id
  service_offering = var.offering
  template         = var.template
  start_vm         = true
  expunge          = var.expunge
}

variable "expunge" {
  description = "Permanently remove this VM on destroy. Only enable for a disposable test."
  type        = bool
  default     = false
}

output "vm_id" {
  value = cloudstack_instance.probe.id
}
```

Supply the four UUIDs through `TF_VAR_zone_id`, `TF_VAR_network_id`,
`TF_VAR_offering` and `TF_VAR_template`. Set the credentials described in
[Authentication](./authentication). Save the configuration above as `main.tf`.

```sh
export TF_VAR_name=mold-example-01
export TF_VAR_label=mold-example-01
terraform init
terraform validate
terraform plan -out=create.plan
terraform apply create.plan
terraform output -raw vm_id
export TF_VAR_label=mold-example-01-updated
terraform plan -out=rename.plan
terraform apply rename.plan
terraform plan -detailed-exitcode
```

Review each plan before applying. Expect one creation, then one in-place
display name update. Verify the same UUID and Running state in Mold.
The final plan should exit 0. Check the guest separately for application readiness.

## Clean up only the example

Run `terraform plan -destroy` and check the exact VM ID before `terraform destroy`.
Default destruction may retain a recoverable VM until the expunge interval.
For disposable tests only, set `TF_VAR_expunge=true` before the initial apply
and keep it set through destroy. This requests permanent removal. Verify both
the VM and its root volume in Mold, and check `terraform state list`.
