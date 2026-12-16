---
page_title: "Migrate a provider address"
---

# Migrate a provider address

A repository rename does not update existing Terraform state. For a version
upgrade on the same `ablecloud-team/ablestack` address, update version constraints
and the CA configuration. No address replacement is needed.

For a migration from `cloudstack/cloudstack`, back up state and lock files,
pause concurrent runs and use an isolated backend copy. Confirm all resources
using the old address belong to the target Mold environment. Update the source
in each module but retain the local name `cloudstack`.

```sh
terraform providers
terraform state replace-provider registry.terraform.io/cloudstack/cloudstack registry.terraform.io/ablecloud-team/ablestack
terraform init -upgrade
terraform plan
```

The command rewrites every binding for the specified address in the selected
state. Do not run it for mixed deployments. Compare IDs, deletes and
replacements with the original plan. Restore the backup and previous
configuration if the migration is inconsistent. Address replacement alone
does not guarantee schema compatibility.
