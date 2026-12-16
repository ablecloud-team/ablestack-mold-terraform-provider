<!--
Licensed to the Apache Software Foundation (ASF) under one
or more contributor license agreements.  See the NOTICE file
distributed with this work for additional information
regarding copyright ownership.  The ASF licenses this file
to you under the Apache License, Version 2.0 (the
"License"); you may not use this file except in compliance
with the License.  You may obtain a copy of the License at
  http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing,
software distributed under the License is distributed on an
"AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
KIND, either express or implied.  See the License for the
specific language governing permissions and limitations
under the License.

-->

# ABLESTACK provider releases

## Identity and responsibility

Publish from [ablecloud-team/terraform-provider-ablestack](https://github.com/ablecloud-team/terraform-provider-ablestack)
to `registry.terraform.io/ablecloud-team/ablestack`. Keep the HCL name `cloudstack` and resource prefix `cloudstack_`.
Version `0.1.0` is published. Preserve its signed assets. The next candidate is `0.2.0` because HTTPS verification changes the default.

## One-time setup

1. Enable GitHub Actions for this repository. Require PR checks on main and restrict
   creation, update and deletion of `v*` tags to trusted release maintainers.
2. Create a protected `release` environment with a reviewer. Allow only main and
   protected version tags. Grant the workflow permission to write repository contents.
3. Provision a dedicated passphrase-protected RSA signing key (4096 bits recommended).
   Keep a protected backup and revocation certificate. Set environment secrets
   `GPG_PRIVATE_KEY` (ASCII armored) and `PASSPHRASE`, and environment variable
   `GPG_FINGERPRINT` (full uppercase 40-character primary fingerprint).
   No Mold credentials are required for packaging.
4. Sign into the [Terraform Registry](https://registry.terraform.io/) with GitHub.
   Confirm organization OAuth access, repository visibility and webhook permissions.
   An organization admin adds the armored **public** key for `ablecloud-team`
   in User Settings → Signing Keys. Confirm that the renamed fork can be selected.

## Build and publish

- PRs and pushes to main build an unsigned `0.0.1` test bundle. To rehearse a
  specific version, dispatch **Release Terraform Provider** on main, enter a version
  without `v` and leave **publish** unchecked. Inspect the run artifact.
- For publication, use the same dispatch with **publish** checked, or push an
  authorized tag such as `v0.1.0` at the latest main commit. Do not do both.
  Versions support `X.Y.Z` and `-alpha.N`, `-beta.N` or `-rc.N` suffixes.
  Review the commit and the package job before approving the environment.
- GoReleaser builds Linux and macOS amd64/arm64 and Windows amd64 ZIPs.
  The package job verifies the ZIPs and Protocol 6 manifest, then loads the
  Linux amd64 ZIP using Terraform. The protected job signs SHA256SUMS, verifies
  the detached signature and compares all eight downloaded assets byte for
  byte before and after making the draft public. A manual publish creates
  the tag within the same workflow. A tag push needs no additional dispatch.
- If a run fails, check the tag and any draft first. Rerun **all jobs** after
  resolving a transient failure. If a manual run created a tag, review the
  existing ref before retrying. Never move a published tag or replace assets.
  An existing draft or release blocks publication. Review unpublished drafts
  manually. Use a fresh version to correct a public release.

## Registry and offline verification

After the first public GitHub release, select **Publish → Provider** in the
Registry and select `ablecloud-team/terraform-provider-ablestack`. Confirm the
version, key and rendered documentation. Later releases are ingested by the
Registry release webhook. Check webhook delivery and Registry resync if needed.
After ingestion, dispatch **Verify Terraform Registry** with the version to
install from the public Registry and validate the schema without Mold credentials.
See [HashiCorp publishing requirements](https://developer.hashicorp.com/terraform/registry/providers/publishing).

For offline installation, import the trusted public key after confirming its
fingerprint through an independent channel. In a directory with all eight assets:

```sh
base=terraform-provider-ablestack_0.1.0
gpg --verify "${base}_SHA256SUMS.sig" "${base}_SHA256SUMS" &&
sha256sum -c "${base}_SHA256SUMS" || exit 1
mkdir -p mirror/registry.terraform.io/ablecloud-team/ablestack
cp "${base}"_*.zip mirror/registry.terraform.io/ablecloud-team/ablestack/
```

Copy the mirror to the offline client. Use `terraform init -plugin-dir=/path/to/mirror`
with the same source address. Include any other providers the configuration requires.

## Existing state

Back up state securely and check `terraform providers` in every module. Only when
all resources using the old provider should migrate, update source constraints
and run `terraform state replace-provider registry.terraform.io/cloudstack/cloudstack registry.terraform.io/ablecloud-team/ablestack`
in a test copy. Substitute the actual old address when different. Review the
new lock file and a full plan before applying. Test create, in-place update,
no-change plan and destroy in a dedicated Mold project before production use.

## Documentation release checks

Run `make docs-check` and review the CA migration note. After publishing, check
both the version-specific Registry documentation and the latest view in a
fresh browser session. Verify the overview, category navigation, VM resource,
zone data source and guides against the release tag. For a blank page, record
the version and browser errors (including providerDocs or ownerName), compare
the indexed documents and webhook delivery, then retry in a clean session.
A successful CLI installation alone cannot verify browser rendering.
