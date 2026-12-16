---
subcategory: "Images and Templates"
page_title: "ABLESTACK Mold: cloudstack_user_data"
---

# cloudstack_user_data

Use this data source to retrieve information about an ABLESTACK Mold user data by either its name or ID.

## Example Usage

### Find User Data by Name

```hcl
variable "network_id" {
  type = string
}

variable "offering_id" {
  type = string
}

variable "template_id" {
  type = string
}

variable "zone_id" {
  type = string
}

data "cloudstack_user_data" "web_init" {
  filter {
    name  = "name"
    value = "web-server-init"
  }
}

# Use the user data in an instance
resource "cloudstack_instance" "web" {
  name             = "web-server"
  userdata_id      = data.cloudstack_user_data.web_init.id
  zone             = var.zone_id
  network_id       = var.network_id
  template         = var.template_id
  service_offering = var.offering_id
}
```

### Find User Data by ID

```hcl
variable "value" {
  type = string
}

data "cloudstack_user_data" "app_init" {
  filter {
    name  = "id"
    value = var.value
  }
}
```

### Find Project-Scoped User Data

```hcl
variable "project_id" {
  type = string
}

data "cloudstack_user_data" "project_init" {
  filter {
    name  = "project_id"
    value = var.project_id
  }

  filter {
    name  = "name"
    value = "project-specific-init"
  }
}
```

## Argument Reference

The following arguments are supported:

* `filter` - (Required) One or more name/value pairs to filter off of. You can apply multiple filters to narrow down the results. See [Filters](#filters) below for more details.

Filter by exact values. Use `project_id` for project scope. Multiple filters must all match a single record.

### Filters

The `filter` block supports the following arguments:

* `name` - (Required) The name of the filter. Valid filter names are:
  * `id` - Filter by user data ID
  * `name` - Filter by user data name
  * `account` - Filter by account name
  * `domain_id` - Filter by domain ID
  * `project_id` - Filter by project ID

* `value` - (Required) The value to filter by.

## Attributes Reference

The following attributes are exported:

* `id` - The user data ID.
* `name` - The name of the user data.
* `userdata` - The user data content.
* `account` - The account name owning the user data.
* `domain_id` - The domain ID where the user data belongs.
* `project_id` - The project ID if the user data is project-scoped.
* `params` - The list of parameter names defined in the user data (comma-separated string).

## Example with Template Integration

```hcl
variable "image_url" {
  type = string
}

variable "network_id" {
  type = string
}

variable "offering_id" {
  type = string
}

variable "os_type" {
  type = string
}

variable "zone_id" {
  type = string
}

# Find existing user data
data "cloudstack_user_data" "app_bootstrap" {
  filter {
    name  = "name"
    value = "application-bootstrap"
  }
}

# Use with template
resource "cloudstack_template" "app_template" {
  name         = "application-template"
  display_text = "Application Template with Bootstrap"
  format       = "QCOW2"
  hypervisor   = "KVM"
  os_type      = var.os_type
  url          = var.image_url
  zone         = var.zone_id

  userdata_link {
    userdata_id     = data.cloudstack_user_data.app_bootstrap.id
    userdata_policy = "ALLOWOVERRIDE"
  }
}

# Deploy instance with parameterized user data
resource "cloudstack_instance" "app_server" {
  name             = "app-server-01"
  template         = cloudstack_template.app_template.id
  zone             = var.zone_id
  network_id       = var.network_id
  service_offering = var.offering_id

  userdata_id = data.cloudstack_user_data.app_bootstrap.id

  userdata_details = {
    "environment"   = "production"
    "app_version"   = "v2.1.0"
    "debug_enabled" = "false"
  }
}
```

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account` | string | Read-only |
| `account_id` | string | Read-only |
| `domain` | string | Read-only |
| `domain_id` | string | Read-only |
| `id` | string | Optional |
| `name` | string | Read-only |
| `params` | string | Read-only |
| `project` | string | Read-only |
| `project_id` | string | Read-only |
| `userdata` | string | Read-only, sensitive |
| `userdata_id` | string | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
