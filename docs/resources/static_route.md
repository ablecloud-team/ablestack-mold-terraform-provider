---
subcategory: "VPC and VPN"
page_title: "ABLESTACK Mold: cloudstack_static_route"
---

# cloudstack_static_route

Creates a static route for the given private gateway or VPC.

## Example Usage

Using a private gateway:

```hcl
variable "gateway_id" {
  type = string
}

resource "cloudstack_static_route" "default" {
  cidr       = "10.0.0.0/16"
  gateway_id = var.gateway_id
}
```

Using a nexthop IP address:

```hcl
variable "vpc_id" {
  type = string
}

resource "cloudstack_static_route" "with_nexthop" {
  cidr    = "10.0.0.0/16"
  nexthop = "192.168.1.1"
  vpc_id  = var.vpc_id
}
```

## Argument Reference

The following arguments are supported:

* `cidr` - (Required) The CIDR for the static route. Changing this forces
    a new resource to be created.

* `gateway_id` - (Optional) The ID of the Private gateway. Changing this forces
    a new resource to be created. Conflicts with `nexthop` and `vpc_id`.

* `nexthop` - (Optional) The IP address of the nexthop for the static route.
    Changing this forces a new resource to be created. Conflicts with `gateway_id`.
    Must be used together with `vpc_id`. **Requires ABLESTACK Mold 4.22.0+**.

* `vpc_id` - (Optional) The ID of the VPC. Required when using `nexthop`.
    Changing this forces a new resource to be created. Conflicts with `gateway_id`.

**Note:** Either `gateway_id` or (`nexthop` + `vpc_id`) must be specified.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the static route.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `cidr` | string | Required |
| `gateway_id` | string | Optional |
| `id` | string | Optional |
| `nexthop` | string | Optional |
| `vpc_id` | string | Optional |
<!-- END generated schema -->
