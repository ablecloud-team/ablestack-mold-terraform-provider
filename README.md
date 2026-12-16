# Terraform Provider for ABLESTACK Mold

This fork integrates [Apache CloudStack Terraform Provider](https://github.com/apache/cloudstack-terraform-provider)
with the [Mold Go SDK](https://github.com/ablecloud-team/ablestack-mold-go).
Both Terraform provider implementations use the same Mold client. It signs API
requests using HMAC-SHA256, signature version 3 and a 15-minute expiry.
Keep client and server clocks synchronized. Use HTTPS for API traffic.

## Registry installation

After initial publication, use the following configuration with Terraform.
Keep the local name `cloudstack` so existing `cloudstack_*` resources resolve
to this provider. For a development build, use the local instructions below.

```hcl
terraform {
  required_providers {
    cloudstack = {
      source  = "ablecloud-team/ablestack"
      version = "~> 0.1.0"
    }
  }
}
provider "cloudstack" {}
```

See [Release and Registry operations](RELEASING.md) for version selection,
GPG verification, offline mirrors and migration of existing state.

## Build and test

Use Go 1.23 or newer. From the repository root, run:

```sh
make build
make test
```

The unit suite checks GET and POST signatures against a local HTTP server.
The Apache simulator workflow is manual because its API authentication can
differ from Mold. Run acceptance tests only against an isolated, compatible
environment. They create and destroy resources.

## Try a local build

Use a new empty directory for the Terraform configuration. The example below
uses Linux amd64 and Terraform 1.12.2. The version 0.0.1 is a local label.

```sh
mkdir -p plugins/registry.terraform.io/ablecloud-team/ablestack/0.0.1/linux_amd64
cp "${GOBIN:-$(go env GOPATH)/bin}/terraform-provider-ablestack" \
  plugins/registry.terraform.io/ablecloud-team/ablestack/0.0.1/linux_amd64/terraform-provider-ablestack_v0.0.1
```

Save as `main.tf`:

```hcl
terraform {
  required_providers {
    cloudstack = {
      source  = "ablecloud-team/ablestack"
      version = "0.0.1"
    }
  }
}

provider "cloudstack" {}
```

```sh
terraform init -plugin-dir=./plugins -backend=false
terraform validate
```

For API calls, supply `CLOUDSTACK_API_URL`, `CLOUDSTACK_API_KEY` and
`CLOUDSTACK_SECRET_KEY` through the runtime environment. See the
[resource and data source documentation](website/).

The public CloudStack registry package uses a different SDK. Resource names
retain the `cloudstack_` prefix, but changing the provider source changes its
Terraform identity. Back up existing state and review provider bindings and
a plan in an isolated copy before upgrading.

## History

This codebase relicensed under APLv2 and donated to the Apache CloudStack
project under an [IP
clearance](https://github.com/apache/cloudstack/issues/5159) process and
imported on 26th July 2021.

## License

Licensed under the Apache License, Version 2.0 (the "License"); you may not use
this file except in compliance with the License. You may obtain a copy of the
License at <http://www.apache.org/licenses/LICENSE-2.0>
