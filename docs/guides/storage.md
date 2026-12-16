---
page_title: "Use Glue RBD storage"
---

# Use Glue RBD storage

Mold places root volumes using the template, service offering and eligible
storage pools. Start with a ready pool and check its scope, capacity and tags.
Choose a compatible offering instead of supplying a Ceph key or a raw RBD path
to the instance. In the lab the thin offering booted successfully. A separate
sparse offering returned 530. The code alone does not identify the cause.

For a data disk, select a [disk offering](../resources/disk_offering),
create a [volume](../resources/volume) in the VM zone and manage its
[attachment](../resources/attach_volume) separately. Check the volume UUID
and device inside the guest before formatting. Unmount before detaching.
Removing an attachment detaches the disk. Review volume destruction separately.

Host-local storage can constrain migration. Confirm the backend supports
snapshots and test restore before relying on a retention schedule.
