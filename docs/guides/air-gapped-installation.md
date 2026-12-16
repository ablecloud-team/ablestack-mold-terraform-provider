---
page_title: "Install without internet access"
---

# Install without internet access

On a connected workstation, use a configuration that pins the intended
version. Install the publisher public key using a trusted channel. Compare
its fingerprint with `4D92 D7AF 9B39 D028 D7B6 C3CF 72E4 B6C1 FD6E 9F47`
for releases signed with the initial key. Confirm any subsequent rotation
with the publisher. Build a mirror for the platforms actually used.

```sh
terraform providers lock -platform=linux_amd64 -platform=windows_amd64
terraform providers mirror -platform=linux_amd64 -platform=windows_amd64 ./mirror
```

Transfer the mirror and reviewed lock file together. On the offline machine
run `terraform init -plugin-dir=/path/to/mirror -lockfile=readonly` and
`terraform validate`. Mirror every provider required by the modules.

For manual GitHub downloads, verify the detached signature against SHA256SUMS,
then compare each ZIP and manifest with the signed hashes before copying it.
Do not delete a lock file to resolve a checksum mismatch. Check the version,
target architecture and signing key first.
