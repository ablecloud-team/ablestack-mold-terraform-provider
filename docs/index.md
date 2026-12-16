---
page_title: "ABLESTACK Mold Provider"
description: |-
  Provision virtual machines, storage and networks on ABLESTACK Mold.
---

# ABLESTACK Mold Provider

Use `ablecloud-team/ablestack` with the local name `cloudstack`. This preserves
existing `cloudstack_*` resource names. Repeat the source declaration in each
module that requires this provider. A different provider address in state
requires a [migration plan](./guides/migration-from-cloudstack).

## Install and read a zone

```hcl
terraform {
  required_providers {
    cloudstack = {
      source  = "ablecloud-team/ablestack"
      version = "~> 0.2.0"
    }
  }
}

provider "cloudstack" {}

variable "zone_id" {
  type = string
}

data "cloudstack_zone" "target" {
  filter {
    name  = "id"
    value = "^${var.zone_id}$"
  }
}

output "zone_name" {
  value = data.cloudstack_zone.target.name
}
```

Set `CLOUDSTACK_API_URL`, `CLOUDSTACK_API_KEY` and `CLOUDSTACK_SECRET_KEY`
at runtime. Use the HTTPS API endpoint ending in `/client/api`. For private
certificates install the issuing CA or set `CLOUDSTACK_CA_CERT_FILE` to its PEM
bundle **before upgrading from 0.1.0**. HTTPS certificate verification is now on by default.

- [Getting started](./guides/getting-started) and [authentication](./guides/authentication)
- [Deploy a KVM VM](./guides/deploying-virtual-machines), [networks](./guides/networking), [Glue RBD](./guides/storage) and [Cloud-init](./guides/cloud-init)
- [Kubernetes](./guides/kubernetes), [Auto Scaling](./guides/auto-scaling) and [administrator tasks](./guides/administration)
- [Import](./guides/import-existing-resources), [offline installation](./guides/air-gapped-installation) and [troubleshooting](./guides/troubleshooting)

## Provider configuration

**Credentials.** Use all three of `api_url`, `api_key` and `secret_key` (or their
environment variables), or both `config` and `profile` to read a CloudMonkey INI
section. An explicit profile takes precedence over credential environment variables.

**Transport.** `ca_cert_file` extends the system trust store. The diagnostic
option `insecure_skip_verify` defaults to false and conflicts with a CA file.
`http_get_only` defaults to false. Set `CLOUDSTACK_HTTP_GET_ONLY` only if required
by your endpoint. POST avoids URI length limits on larger requests.

**Async operations.** `timeout` defaults to 900 seconds. The environment variable
`CLOUDSTACK_TIMEOUT` accepts a positive decimal integer. Explicit provider options
take precedence. A timeout does not cancel the Mold job.

## Reading the references

Each resource or data source example is independent. Include the provider
requirement above once per module, replace example names and IDs with your own,
and supply declared inputs. Read-only fields are returned by the provider.
API options vary with Mold version, enabled plugins, zone and account privileges.
An example that validates does not establish that your infrastructure supports it.

<!-- BEGIN generated schema -->
## Schema

| Field | Type | Usage |
|---|---|---|
| `api_key` | string | Optional, sensitive |
| `api_url` | string | Optional |
| `ca_cert_file` | string | Optional |
| `config` | string | Optional |
| `http_get_only` | bool | Optional |
| `insecure_skip_verify` | bool | Optional |
| `profile` | string | Optional |
| `secret_key` | string | Optional, sensitive |
| `timeout` | number | Optional |
<!-- END generated schema -->
