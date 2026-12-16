---
page_title: "Select a Mold network"
---

# Select a Mold network

Find the network UUID in the same zone and project as the VM. Check that
the account can attach a NIC and that the network offering provides the
required services. Pass that UUID as `network_id` to [the VM](./deploying-virtual-machines).

| Network | Check before deployment |
|---|---|
| L2 | Confirm VLAN reachability on each KVM host. Arrange external DHCP or guest addressing when Mold does not provide it. |
| Shared | Confirm address pools, gateway, DNS and account visibility. |
| Isolated | Confirm source NAT, virtual router capacity and system template readiness if the offering requires them. |
| VPC | Select the intended tier and review its ACL and routing. |

For an additional NIC, inspect [cloudstack_nic](../resources/nic) and check the
guest default route after attachment. Separate public IP, firewall and NAT
changes from initial boot. A Running VM alone does not prove network access.
