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
