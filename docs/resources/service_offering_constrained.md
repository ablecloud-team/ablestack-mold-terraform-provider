---
subcategory: "Offerings and Configuration"
page_title: "ABLESTACK Mold: cloudstack_service_offering_constrained"
---

# cloudstack_service_offering_constrained

For ABLESTACK Mold, use KVM. Other hypervisor fields are inherited API options and do not establish support in your deployment.

Provides an ABLESTACK Mold Constrained Service Offering resource. This resource allows you to create and manage service offerings with constrained CPU and memory parameters.

## Example Usage

```hcl
resource "cloudstack_service_offering_constrained" "example" {
  display_text = "Example Constrained Offering"
  name         = "example_constrained"

  cpu_speed      = 2500
  max_cpu_number = 10
  min_cpu_number = 2
  max_memory     = 4096
  min_memory     = 1024

  host_tags          = "tag1,tag2"
  network_rate       = 1024
  deployment_planner = "UserDispersingPlanner"

  dynamic_scaling_enabled = false
  is_volatile             = false
  limit_cpu_use           = false
  offer_ha                = false
  zone_ids                = ["zone-uuid"]

  disk_offering = {
    cache_mode               = "none"
    disk_offering_strictness = true
    provisioning_type        = "thin"
    storage_type             = "local"
  }

  gpu = {
    vgpu_profile_id = "gpu-profile-uuid"
    count           = 1
    display         = false
  }
}
```

## Argument Reference

The following arguments are supported:

- `display_text` (String, Required) - The display text of the service offering.
- `name` (String, Required) - The name of the service offering.
- `cpu_speed` (Int, Required) - CPU speed in MHz.
- `max_cpu_number` (Int, Required) - Maximum number of CPUs.
- `min_cpu_number` (Int, Required) - Minimum number of CPUs.
- `max_memory` (Int, Required) - Maximum memory in MB.
- `min_memory` (Int, Required) - Minimum memory in MB.
- `deployment_planner` (String, Optional) - The deployment planner for the service offering.
- `disk_offering_id` (String, Optional) - The ID of the disk offering.
- `domain_ids` (Set of String, Optional) - The ID(s) of the containing domain(s), null for public offerings.
- `dynamic_scaling_enabled` (Bool, Optional, Default: false) - Enable dynamic scaling of the service offering.
- `host_tags` (String, Optional) - The host tag for this service offering.
- `is_volatile` (Bool, Optional, Default: false) - Service offering is volatile.
- `limit_cpu_use` (Bool, Optional, Default: false) - Restrict the CPU usage to committed service offering.
- `network_rate` (Int, Optional) - Data transfer rate in megabits per second.
- `offer_ha` (Bool, Optional, Default: false) - Enable HA for the service offering.
- `zone_ids` (Set of String, Optional) - The ID(s) of the zone(s).

### Nested Blocks

#### `disk_offering` (Block, Optional)

- `cache_mode` (String, Required) - The cache mode to use for this disk offering. One of `none`, `writeback`, or `writethrough`.
- `disk_offering_strictness` (Bool, Required) - True/False to indicate the strictness of the disk offering association with the compute offering.
- `provisioning_type` (String, Required) - Provisioning type used to create volumes. Valid values are `thin`, `sparse`, `fat`.
- `root_disk_size` (Int, Optional) - The root disk size in GB.
- `storage_type` (String, Required) - The storage type of the service offering. Values are `local` and `shared`.
- `storage_tags` (String, Optional) - The tags for the service offering.

#### `disk_hypervisor` (Block, Optional)

- `bytes_read_rate` (Int, Required) - IO requests read rate of the disk offering.
- `bytes_read_rate_max` (Int, Required) - Burst requests read rate of the disk offering.
- `bytes_read_rate_max_length` (Int, Required) - Length (in seconds) of the burst.
- `bytes_write_rate` (Int, Required) - IO requests write rate of the disk offering.
- `bytes_write_rate_max` (Int, Required) - Burst IO requests write rate of the disk offering.
- `bytes_write_rate_max_length` (Int, Required) - Length (in seconds) of the burst.

#### `disk_storage` (Block, Optional)

- `customized_iops` (Bool, Optional) - True if disk offering uses custom IOPS, false otherwise.
- `hypervisor_snapshot_reserve` (Int, Optional) - Hypervisor snapshot reserve space as a percent of a volume (for managed storage using Xen or VMware).
- `max_iops` (Int, Optional) - Max IOPS of the compute offering.
- `min_iops` (Int, Optional) - Min IOPS of the compute offering.

#### `gpu` (Block, Optional)

- `vgpu_profile_id` (String, Required) - The ID of the vGPU profile to associate with the service offering.
- `count` (Int, Optional, Computed) - The number of GPUs to assign to the guest VM.
- `display` (Bool, Optional, Computed, Default: false) - Whether the GPU is presented as a display device to the guest VM.

## Attributes Reference

In addition to the arguments above, the following attributes are exported:

- `id` - The UUID of the service offering.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `cpu_speed` | number | Required |
| `deployment_planner` | string | Optional |
| `disk_hypervisor` | single object | Optional |
| `disk_hypervisor.bytes_read_rate` | number | Required |
| `disk_hypervisor.bytes_read_rate_max` | number | Required |
| `disk_hypervisor.bytes_read_rate_max_length` | number | Required |
| `disk_hypervisor.bytes_write_rate` | number | Required |
| `disk_hypervisor.bytes_write_rate_max` | number | Required |
| `disk_hypervisor.bytes_write_rate_max_length` | number | Required |
| `disk_offering` | single object | Optional |
| `disk_offering.cache_mode` | string | Required |
| `disk_offering.disk_offering_strictness` | bool | Required |
| `disk_offering.provisioning_type` | string | Required |
| `disk_offering.root_disk_size` | number | Optional |
| `disk_offering.storage_tags` | string | Optional |
| `disk_offering.storage_type` | string | Required |
| `disk_offering_id` | string | Optional |
| `disk_storage` | single object | Optional |
| `disk_storage.customized_iops` | bool | Optional |
| `disk_storage.hypervisor_snapshot_reserve` | number | Optional |
| `disk_storage.max_iops` | number | Optional |
| `disk_storage.min_iops` | number | Optional |
| `display_text` | string | Required |
| `domain_ids` | set(string) | Optional |
| `dynamic_scaling_enabled` | bool | Optional |
| `gpu` | single object | Optional |
| `gpu.count` | number | Optional |
| `gpu.display` | bool | Optional |
| `gpu.vgpu_profile_id` | string | Required |
| `host_tags` | string | Optional |
| `id` | string | Read-only |
| `is_volatile` | bool | Optional |
| `limit_cpu_use` | bool | Optional |
| `max_cpu_number` | number | Required |
| `max_memory` | number | Required |
| `min_cpu_number` | number | Required |
| `min_memory` | number | Required |
| `name` | string | Required |
| `network_rate` | number | Optional |
| `offer_ha` | bool | Optional |
| `zone_ids` | set(string) | Optional |
<!-- END generated schema -->
