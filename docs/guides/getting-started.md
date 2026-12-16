---
page_title: "Get started with ABLESTACK Mold"
---

# Get started with ABLESTACK Mold

Use Terraform CLI with protocol 6 support (tested with 1.12.2).
Start with an empty directory, a non-production account and one accessible
Mold zone. Copy the provider overview example into `main.tf`. Read your
zone UUID from Mold. Set the [authentication variables](./authentication)
through a trusted shell or a CI secret manager.

```sh
terraform init
terraform providers
terraform validate
terraform plan -var="zone_id=$MOLD_ZONE_ID"
```

Confirm that Terraform resolved `registry.terraform.io/ablecloud-team/ablestack`,
that its signing key matches the publisher and the zone name is correct.
A successful init checks installation. The zone read checks actual API access.
Keep the dependency lock file in source control, store state in a restricted,
encrypted backend and never commit credential files, plans or state.

Continue with the [VM example](./deploying-virtual-machines) in its own directory.
