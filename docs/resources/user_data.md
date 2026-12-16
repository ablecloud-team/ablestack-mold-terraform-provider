---
subcategory: "Images and Templates"
page_title: "ABLESTACK Mold: cloudstack_user_data"
---

# cloudstack_user_data

Registers user data in ABLESTACK Mold that can be used to initialize virtual machines during deployment. User data typically contains scripts, configuration files, or other initialization data that should be executed when a VM starts.

## Example Usage

### Basic User Data

```hcl
resource "cloudstack_user_data" "web_init" {
  name = "web-server-init"

  userdata = base64encode(<<-EOF
    #!/bin/bash
    apt-get update
    apt-get install -y nginx
    systemctl enable nginx
    systemctl start nginx
  EOF
  )
}
```

### Parameterized User Data

```hcl
resource "cloudstack_user_data" "app_init" {
  name = "app-server-init"

  userdata = base64encode(<<-EOF
    #!/bin/bash
    apt-get update
    apt-get install -y nginx

    # Use parameters passed from instance deployment
    echo "<h1>Welcome to $${app_name}!</h1>" > /var/www/html/index.html
    echo "<p>Environment: $${environment}</p>" >> /var/www/html/index.html
    echo "<p>Debug Mode: $${debug_mode}</p>" >> /var/www/html/index.html

    systemctl enable nginx
    systemctl start nginx
  EOF
  )

  # Define parameters that can be passed during instance deployment
  params = ["app_name", "environment", "debug_mode"]
}
```

### Project-Scoped User Data

```hcl
variable "project_id" {
  type = string
}

resource "cloudstack_user_data" "project_init" {
  name       = "project-specific-init"
  project_id = var.project_id

  userdata = base64encode(<<-EOF
    #!/bin/bash
    # Project-specific initialization
    echo "Initializing project environment..."
  EOF
  )
}
```

## Argument Reference

The following arguments are supported:

### Required Arguments

* `name` - (Required) The name of the user data. Must be unique within the account/project scope.
* `userdata` - (Required) The user data content to be registered. Should be base64 encoded. This is typically a cloud-init script or other initialization data.

### Optional Arguments

* `account` - (Optional) The account name for the user data. Must be used together with `domain_id`. If not specified, uses the current account.
* `domain_id` - (Optional) The domain ID for the user data. Required when `account` is specified.
* `project_id` - (Optional) The project ID to create this user data for. Cannot be used together with `account`/`domain_id`.
* `params` - (Optional) A list of parameter names that are declared in the user data content. These parameters can be passed values during instance deployment using `userdata_details`.

## Attributes Reference

The following attributes are exported:

* `id` - The user data ID.
* `name` - The name of the user data.
* `userdata` - The registered user data content.
* `account` - The account name owning the user data.
* `domain_id` - The domain ID where the user data belongs.
* `project_id` - The project ID if the user data is project-scoped.
* `params` - The list of parameter names defined in the user data.

## Usage with Templates and Instances

User data can be used in multiple ways:

### 1. Linked to Templates

```hcl
variable "user_data_app_init_id" {
  type = string
}

variable "os_type" { type = string }
variable "image_url" { type = string }
variable "zone_id" { type = string }
resource "cloudstack_template" "web_template" {
  name       = "web-server-template"
  zone       = var.zone_id
  format     = "QCOW2"
  hypervisor = "KVM"
  os_type    = var.os_type
  url        = var.image_url

  userdata_link {
    userdata_id     = var.user_data_app_init_id
    userdata_policy = "ALLOWOVERRIDE" # Allow instance to override
  }
}
```

### 2. Direct Instance Usage

```hcl
variable "user_data_app_init_id" {
  type = string
}

variable "zone_id" { type = string }
variable "offering_id" { type = string }
variable "network_id" { type = string }
variable "template_id" { type = string }
resource "cloudstack_instance" "web_server" {
  name             = "web-server-01"
  zone             = var.zone_id
  service_offering = var.offering_id
  network_id       = var.network_id
  template         = var.template_id

  userdata_id = var.user_data_app_init_id # Pass parameter values to the userdata script
  userdata_details = {
    "app_name"    = "My Web Application"
    "environment" = "production"
    "debug_mode"  = "false"
  }
}
```

## Import

User data can be imported using the user data ID:

```
terraform import cloudstack_user_data.example 12345678-1234-1234-1234-123456789012
```

## Notes

* User data content should be base64 encoded before registration
* Parameter substitution in user data uses the format `${parameter_name}`
* Parameters must be declared in the `params` list to be usable
* User data is immutable after creation - changes require resource recreation
* Maximum user data size depends on ABLESTACK Mold configuration (typically 32KB)

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `account` | string | Optional |
| `domain_id` | string | Optional |
| `id` | string | Optional |
| `name` | string | Required |
| `params` | set(string) | Optional |
| `project_id` | string | Optional |
| `userdata` | string | Required |
<!-- END generated schema -->
