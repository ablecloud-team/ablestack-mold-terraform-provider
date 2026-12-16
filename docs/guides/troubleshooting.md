---
page_title: "Troubleshoot Mold operations"
---

# Troubleshoot Mold operations

| Symptom | First checks |
|---|---|
| Certificate error after upgrading | Check the API hostname or IP against certificate SANs, verify the issuer and supply the PEM trust bundle. |
| API 401 | Confirm the API endpoint, account key pair, API access, client clock and signature expiry. |
| Error 530 during deployment | Read the asynchronous job and Mold events. Check host capacity, network services, template readiness and storage eligibility. |
| Timeout | Check whether the original job completed before retrying. Use a positive decimal timeout in seconds. |
| Missing or ambiguous result | Confirm account, domain, project and zone scope. Prefer a unique ID. |
| Unexpected replacement | Compare the state address, actual UUID, template, network and immutable arguments. |
| Empty Registry documentation | Compare the versioned and latest pages with the tagged docs and Registry version metadata. Report UI errors separately from installation errors. |

If deployment fails before Terraform receives the ID, an Error VM can still
exist. Check its UUID and root volume against the job and workspace.
Do not delete objects based only on name. Import an intended survivor or have
the owner remove the confirmed failed test object, then refresh the plan.
