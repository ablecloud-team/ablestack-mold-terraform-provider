---
page_title: "ABLESTACK Provider"
description: |-
  Manage ABLESTACK Mold infrastructure using signed API calls.
---

# ABLESTACK Provider

Use the local name `cloudstack` for the existing resource and data source names.
Supply `CLOUDSTACK_API_URL` (including `/client/api`), `CLOUDSTACK_API_KEY`
and `CLOUDSTACK_SECRET_KEY` at runtime. Mold uses HMAC-SHA256 and expiring
signatures. Synchronize the client and server clocks.

## Example usage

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

data "cloudstack_zone" "target" {
  filter {
    name  = "name"
    value = "^Zone$"
  }
}
```

Use either API credentials or a CloudMonkey profile. Do not combine both.

## Argument Reference

The following arguments are supported:

* `api_url` - (Optional) This is the CloudStack API URL. It can also be sourced
  from the `CLOUDSTACK_API_URL` environment variable.

* `api_key` - (Optional) This is the CloudStack API key. It can also be sourced
  from the `CLOUDSTACK_API_KEY` environment variable.

* `secret_key` - (Optional) This is the CloudStack secret key. It can also be
  sourced from the `CLOUDSTACK_SECRET_KEY` environment variable.

* `config` - (Optional) The path to a `CloudMonkey` config file. If set the API
  URL, key and secret will be retrieved from this file.

* `profile` - (Optional) Used together with the `config` option. Specifies which
  `CloudMonkey` profile in the config file to use.

* `http_get_only` - (Optional) Some cloud providers only allow HTTP GET calls to
  their CloudStack API. If using such a provider, you need to set this to `true`
  in order for the provider to only make GET calls and no POST calls. It can also
  be sourced from the `CLOUDSTACK_HTTP_GET_ONLY` environment variable.

* `timeout` - (Optional) A value in seconds. This is the time allowed for Cloudstack
  to complete each asynchronous job triggered. If unset, this can be sourced from the
  `CLOUDSTACK_TIMEOUT` environment variable. Otherwise, this will default to 300
  seconds.
