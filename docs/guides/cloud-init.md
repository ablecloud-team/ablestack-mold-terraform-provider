---
page_title: "Initialize a guest with Cloud-init"
---

# Initialize a guest with Cloud-init

Choose a cloud image with Cloud-init and the expected Mold metadata source.
For a simple boot payload pass the encoded value below as `user_data` to a
[VM](../resources/instance). Check the guest log and file after first boot.

```hcl
locals {
  boot_payload = base64encode(<<-YAML
    #cloud-config
    write_files:
      - path: /etc/mold-example
        content: installed
  YAML
  )
}
```

For a shared script, register [user data](../resources/user_data), then use
`userdata_id` and `userdata_details` with the parameter names declared there.
Check any template linkage policy before overriding it. For lookups supply
an exact name or ID and project scope when needed. Keep credentials out of
boot payloads, plans and state.
