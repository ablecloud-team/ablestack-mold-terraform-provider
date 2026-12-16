---
page_title: "Design an Auto Scaling policy"
---

# Design an Auto Scaling policy

Confirm support for Auto Scaling on the selected load balancer and network.
Record the counter provider, metric units, sampling interval and quota.
Resolve a counter by ID before constructing a threshold.

```hcl
variable "counter_id" {
  type = string
}

data "cloudstack_counter" "selected" {
  id = var.counter_id
}
```

Create separate [conditions](../resources/condition) and
[policies](../resources/autoscale_policy) for scaling up and down. Choose
non-overlapping thresholds. Make the quiet period longer than measured
startup time. Bind the VM profile and load balancer rule to the
[group](../resources/autoscale_vm_group). Start with a low maximum and
check the member count, health checks and quota in an isolated environment.
This feature depends on the deployment and was not exercised in the VM test.
