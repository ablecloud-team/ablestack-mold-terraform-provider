---
page_title: "Authenticate to the Mold API"
---

# Authenticate to the Mold API

Obtain an API key pair for the intended account from the Mold user management
screen or the administrator. Check its zone, project and VM permissions.
Do not rotate an existing key used by another integration. The SDK signs
requests with HMAC-SHA256, signature version 3 and a 15-minute expiry.
Synchronize clocks. Keep secret values out of command history and debug logs.

## Environment

```sh
export CLOUDSTACK_API_URL=https://mold.example.com:18443/client/api
export CLOUDSTACK_CA_CERT_FILE=/etc/ablestack/mold-ca.pem
export CLOUDSTACK_TIMEOUT=900
```

Inject `CLOUDSTACK_API_KEY` and `CLOUDSTACK_SECRET_KEY` separately. Replace the
port with the HTTPS port of your installation. Omit the CA variable for a
publicly trusted chain. Verify the CA fingerprint with your administrator.
The endpoint must match a certificate subject alternative name.

## CloudMonkey profile

Use a protected INI file supplied by your operator. Its named section must
contain `url`, `apikey` and `secretkey`. These are API credentials, not a UI
username and password. Do not combine a profile with explicit API arguments.

```hcl
provider "cloudstack" {
  config       = "/run/secrets/cloudmonkey.ini"
  profile      = "mold"
  ca_cert_file = "/etc/ablestack/mold-ca.pem"
  timeout      = 900
}
```

Both the SDK and Framework resources use the same settings. In 0.1.0 the
Framework offering resources did not consume profiles consistently. When
upgrading, remove stale environment values, configure trust and run a read-only
zone plan first. Avoid disabling certificate verification in production.
