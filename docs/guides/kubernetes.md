---
page_title: "Prepare a Mold Kubernetes cluster"
---

# Prepare a Mold Kubernetes cluster

Check that the Kubernetes service is enabled. Ask the administrator which
Kubernetes versions, node templates and ISO combinations are available in
the target zone. Verify quota, network access and node offering capacity.
A version string from an example is not a compatibility guarantee.

Use [cloudstack_kubernetes_cluster](../resources/kubernetes_cluster) to
create the cluster. Wait for Running state and reachable endpoints before
reading its configuration from a separate workspace.

```hcl
variable "cluster_id" {
  type = string
}

data "cloudstack_kubernetes_cluster_config" "target" {
  cluster_id = var.cluster_id
}
```

The returned kubeconfig can grant cluster administration. Restrict access
to state. Check nodes and storage before deploying workloads. Remove workloads
and check retained volumes before cluster teardown. This scenario needs a
Kubernetes-enabled lab and is outside the basic VM test.
