---
page_title: "Separate administrator and tenant work"
---

# Separate administrator and tenant work

Use a separate account, state and approval path for zone, pod, cluster,
host, physical network, offering and storage changes. Restrict tenant
workspaces to existing infrastructure IDs. Confirm the permissions of the
API account before using an administrative resource.

Inventory existing objects first. Import only resources you plan to own.
For hosts, supply the URL and credentials through protected inputs and
review replacement plans after import. For network changes, verify KVM
bridge labels, VLAN reachability and console access before applying.
For configuration settings, check the scope and whether a restart is needed.

Plan one dependency layer at a time. Stop if a plan replaces shared
infrastructure or detaches a live volume. The VM smoke test does not
exercise host onboarding or storage-pool registration.
