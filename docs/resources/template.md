---
subcategory: "Images and Templates"
page_title: "ABLESTACK Mold: cloudstack_template"
---

# cloudstack_template

For ABLESTACK Mold, use KVM. Other hypervisor fields are inherited API options and do not establish support in your deployment.

Registers a template into ABLESTACK Mold. This resource supports both regular VM templates and specialized templates for Mold Kubernetes service (CKS) clusters.

## Example Usage

### Basic Template

```hcl
variable "image_url" {
  type = string
}

variable "os_type" {
  type = string
}

variable "zone_id" {
  type = string
}

resource "cloudstack_template" "rocky" {
  name       = "rocky-9-cloudinit"
  format     = "QCOW2"
  hypervisor = "KVM"
  os_type    = var.os_type
  url        = var.image_url
  zone       = var.zone_id
}
```

### CKS Template for Kubernetes

```hcl
resource "cloudstack_template" "cks_ubuntu_template" {
  name         = "cks-ubuntu-2204-template"
  display_text = "CKS Ubuntu 22.04 Template for Kubernetes"
  url          = "https://images.example.com/cks-ubuntu-2204-kvm.qcow2.bz2"
  format       = "QCOW2"
  hypervisor   = "KVM"
  os_type      = "Ubuntu 22.04 LTS"
  zone         = "zone1"

  # CKS specific flag
  for_cks = true

  # Template properties
  is_extractable          = false
  is_featured             = false
  is_public               = false
  password_enabled        = true
  is_dynamically_scalable = true

  # Wait for template to be ready
  is_ready_timeout = 1800

  tags = {
    Environment = "CKS"
    Purpose     = "Kubernetes"
    OS          = "Ubuntu-22.04"
  }
}
```

## Argument Reference

The following arguments are supported:

### Required Arguments

* `name` - (Required) The name of the template.
* `format` - (Required) The format of the template. Valid values are `QCOW2`, `RAW`, `VHD`, `OVA`, and `ISO`.
* `hypervisor` - (Required) The target hypervisor for the template. Valid values include `KVM`, `XenServer`, `VMware`, `Hyperv`, and `LXC`. Changing this forces a new resource to be created.
* `os_type` - (Required) The OS Type that best represents the OS of this template.
* `url` - (Required) The URL of where the template is hosted. Changing this forces a new resource to be created.

### Optional Arguments

* `display_text` - (Optional) The display name of the template. If not specified, defaults to the `name`.
* `zone` - (Optional) The name or ID of the zone where this template will be created. Changing this forces a new resource to be created.
* `project` - (Optional) The name or ID of the project to create this template for. Changing this forces a new resource to be created.

### CKS-Specific Arguments

* `for_cks` - (Optional) Set to `true` to indicate this template is for Mold Kubernetes service (CKS). CKS templates have special requirements and capabilities. Defaults to `false`.

### User Data Integration

* `userdata_link` - (Optional) Link user data to this template. When specified, instances deployed from this template will inherit the linked user data. See [User Data Link](#user-data-link) below for more details.

### Template Properties

* `is_dynamically_scalable` - (Optional) Set to indicate if the template contains tools to support dynamic scaling of VM cpu/memory. Defaults to `false`.
* `is_extractable` - (Optional) Set to indicate if the template is extractable. Defaults to `false`.
* `is_featured` - (Optional) Set to indicate if the template is featured. Defaults to `false`.
* `is_public` - (Optional) Set to indicate if the template is available for all accounts. Check access policy before publishing.
* `password_enabled` - (Optional) Set to indicate if the template should be password enabled. Defaults to `false`.
* `is_ready_timeout` - (Optional) The maximum time in seconds to wait until the template is ready for use. Defaults to `300` seconds.

### Metadata and Tagging

* `tags` - (Optional) A mapping of tags to assign to the template.

## Attributes Reference

The following attributes are exported:

* `id` - The template ID.
* `display_text` - The display text of the template.
* `is_dynamically_scalable` - Set to "true" if the template is dynamically scalable.
* `is_extractable` - Set to "true" if the template is extractable.
* `is_featured` - Set to "true" if the template is featured.
* `is_public` - Set to "true" if the template is public.
* `password_enabled` - Set to "true" if the template is password enabled.
* `is_ready` - Set to `true` once the template is ready for use.
* `project` - The project name if the template is assigned to a project.

## User Data Link

The `userdata_link` block supports the following arguments:

* `userdata_id` - (Required) The ID of the user data to link to this template.
* `userdata_policy` - (Optional, defaults to ALLOWOVERRIDE) The user data policy for instances deployed from this template. Valid values:
  * `ALLOWOVERRIDE` - Allow instances to override the linked user data with their own
  * `APPEND` - Append instance-specific user data to the template's linked user data
  * `DENYOVERRIDE` - Prevent instances from overriding the linked user data

When a `userdata_link` is configured, the following additional attributes are exported:

* `userdata_name` - The name of the linked user data
* `userdata_params` - The parameters defined in the linked user data

### Example Template with User Data

```hcl
# Create user data
resource "cloudstack_user_data" "web_init" {
  name = "web-server-initialization"

  userdata = base64encode(<<-EOF
    #!/bin/bash
    apt-get update
    apt-get install -y nginx
    echo "<h1>Welcome to $${app_name}!</h1>" > /var/www/html/index.html
    systemctl enable nginx
    systemctl start nginx
  EOF
  )

  params = ["app_name"]
}

# Create template with linked user data
resource "cloudstack_template" "web_template" {
  name         = "web-server-template"
  display_text = "Web Server Template with Auto-Setup"
  format       = "QCOW2"
  hypervisor   = "KVM"
  os_type      = "Ubuntu 22.04"
  url          = "https://images.example.com/ubuntu-22.04.qcow2"
  zone         = "zone1"

  userdata_link {
    userdata_id     = cloudstack_user_data.web_init.id
    userdata_policy = "ALLOWOVERRIDE"
  }
}

# Deploy instance using template with user data
variable "offering_id" { type = string }
variable "network_id" { type = string }
resource "cloudstack_instance" "web_server" {
  name             = "web-01"
  template         = cloudstack_template.web_template.id
  zone             = "zone1"
  service_offering = var.offering_id
  network_id       = var.network_id

  # Pass parameters to the linked user data
  userdata_details = {
    "app_name" = "Production Web App"
  }
}
```

### Example CKS Template Usage

```hcl
# Data source to use existing CKS template
data "cloudstack_template" "cks_template" {
  template_filter = "executable"

  filter {
    name  = "name"
    value = "cks-ubuntu-2204-template"
  }
}

# Use in Kubernetes cluster
resource "cloudstack_kubernetes_cluster" "example" {
  name               = "example-cluster"
  zone               = "zone1"
  kubernetes_version = "1.25.0"
  service_offering   = "Medium Instance"

  node_templates = {
    "control" = data.cloudstack_template.cks_template.name
    "worker"  = data.cloudstack_template.cks_template.name
  }
}
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `display_text` | string | Optional |
| `for_cks` | bool | Optional |
| `format` | string | Required |
| `hypervisor` | string | Required |
| `id` | string | Optional |
| `is_dynamically_scalable` | bool | Optional |
| `is_extractable` | bool | Optional |
| `is_featured` | bool | Optional |
| `is_public` | bool | Optional |
| `is_ready` | bool | Read-only |
| `is_ready_timeout` | number | Optional |
| `name` | string | Required |
| `os_type` | string | Required |
| `password_enabled` | bool | Optional |
| `project` | string | Optional |
| `tags` | map(string) | Optional |
| `url` | string | Required |
| `zone` | string | Optional |
| `userdata_link` | list block | Optional |
| `userdata_link.userdata_id` | string | Required |
| `userdata_link.userdata_name` | string | Read-only |
| `userdata_link.userdata_params` | string | Read-only |
| `userdata_link.userdata_policy` | string | Optional |
<!-- END generated schema -->
