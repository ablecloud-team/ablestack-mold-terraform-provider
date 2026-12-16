---
subcategory: "VPC and VPN"
page_title: "ABLESTACK Mold: cloudstack_vpc_offering"
---

# cloudstack_vpc_offering

Use this datasource to get information about a VPC offering for use in other resources.

### Example Usage

```hcl
data "cloudstack_vpc_offering" "vpc-off-data-source" {
  filter {
    name  = "name"
    value = "Default VPC offering"
  }
}
```

### Argument Reference

* `filter` - (Required) One or more name/value pairs to filter off of. You can apply filters on any exported attributes.

## Attributes Reference

The following attributes are exported:

* `name` - The name of the VPC offering.
* `display_text` - An alternate display text of the VPC offering.
* `enable` - Whether the VPC offering is enabled.
* `for_nsx` - Whether this VPC offering is meant to be used for NSX.
* `internet_protocol` - The internet protocol supported by the VPC offering.
* `network_mode` - The mode with which the VPC will operate.
* `routing_mode` - The routing mode for the VPC offering.
* `specify_as_number` - Whether the VPC offering supports choosing an AS number.
* `is_default` - `true` if this is the default VPC offering.
* `supported_services` - The list of supported services for this VPC offering.
* `service_provider_list` - The map of service providers for the supported services.
* `service_capability_list` - The map of service capabilities for this VPC offering.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `display_text` | string | Read-only |
| `enable` | bool | Read-only |
| `for_nsx` | bool | Read-only |
| `id` | string | Optional |
| `internet_protocol` | string | Read-only |
| `is_default` | bool | Read-only |
| `name` | string | Read-only |
| `network_mode` | string | Read-only |
| `routing_mode` | string | Read-only |
| `service_capability_list` | list(object) | Read-only |
| `service_provider_list` | map(string) | Read-only |
| `specify_as_number` | bool | Read-only |
| `supported_services` | set(string) | Read-only |
| `filter` | set block | Required |
| `filter.name` | string | Required |
| `filter.value` | string | Required |
<!-- END generated schema -->
