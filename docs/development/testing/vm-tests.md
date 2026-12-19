---
type: How-to
title: "Run the real-kernel tests and the local CI in a VM"
description: "Where neither root nor privileged containers are at hand, run the real-kernel tests or all of scripts/ci-local.sh as root in a Debian 13 live VM: scripts/vm-tests/prepare.sh makes the payload disk, guest.sh runs in the VM, results come back on the serial console and the payload."
status: draft
tags: [development, testing, how-to, qemu, ci]
timestamp: "2026-12-18T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-18T00:00:00Z }
---

# Run the real-kernel tests and the local CI in a VM

The real-kernel tests need root or a privileged container
(`scripts/netns-tests.sh`), and `scripts/ci-local.sh` needs Docker that
may start privileged containers. An agent behind a Docker gate that
refuses `--privileged`, or a host without either, can run both as root
in a VM instead. The VM is the Debian 13 live ISO
(`debian-live-13.x-amd64-standard.iso`), the release the appliance is
built on, booted with KVM and given network access.

## Steps

1. Make the payload on the host. No root is needed.

   ```sh
   sh scripts/vm-tests/prepare.sh netns   # the real-kernel tests of the working tree
   sh scripts/vm-tests/prepare.sh ci      # all of ci-local.sh, on the committed HEAD
   sh scripts/vm-tests/prepare.sh ci test # only ci-local.sh's test job
   ```

   `VMTEST_RUN=<regexp>` runs only the real-kernel tests it matches
   (`netns`), such as `VMTEST_RUN=TestFabricBehind`.
   `VMTEST_POST=<script>` puts a script on the payload that `guest.sh`
   runs as root after the tests, to look into a failure. Its output
   goes to `results/post.log`.

   It writes `dist/vm-tests/<mode>/payload.img`:
   - `netns`: the test binaries, `testudo`, and the Traefik, FreeRADIUS and
     SPIRE packages for Debian 13. Build FreeRADIUS first with
     `sh scripts/freeradius/build.sh --target debian-13`. The guest unpacks
     only SPIRE's binaries, not its units, so the tests run its daemons in
     their own network namespaces.
   - `ci`: a shallow checkout of the branch, with `origin/main`.

2. Boot the live ISO with 4 CPUs and 8 GiB. Attach the payload as the
   first virtio disk. For `ci`, attach an empty disk of 120 GiB or more as
   the second virtio disk; qcow2 keeps it small on the host. Through the
   qemu MCP, that is `vm_start` with the ISO as `cdrom` (boot 1), the
   payload as `virtio`, and for `ci` a `disk_create` qcow2 as a second
   `virtio` drive.

3. Press Enter at the boot menu. On the console (user `user`, already
   signed in), type:

   ```sh
   sudo mount /dev/vda /mnt
   sudo sh /mnt/guest.sh
   ```

   With `vm_send_keys`, send one command per call.

4. Follow the serial console. `guest.sh` writes its own lines there:
   `VMTEST-READY` once the tools are in place, `VMTEST-RESULT <binary>`
   per test binary (`netns`), `ci-local.sh`'s own steps (`ci`), and
   `VMTEST-DONE failed=<n>` at the end.

5. Read the logs after the VM stops:

   ```sh
   debugfs -R 'ls -l /results' dist/vm-tests/ci/payload.img
   debugfs -R 'cat /results/ci-local/test-unit.log' dist/vm-tests/ci/payload.img
   ```

## What differs from CI, and what guest.sh does about it

In `netns` mode the tests run on the VM itself, not in a container. Three
things the test container lacks would make tests fail that pass in CI.
`guest.sh` removes them before the tests run:

| Difference | Symptom | Done |
|---|---|---|
| AppArmor confines Kea, chronyd, unbound and charon to Debian's paths | Kea: "Unable to open PID file" under `/tmp` | `aa-teardown` |
| systemd runs, and the FreeRADIUS package installs `testudo-radius.service` | netops starts radiusd as that unit, outside the test's namespace: "FreeRADIUS does not answer" | the unit is removed |
| The packages start their own daemons | charon: "already running (/var/run/charon.pid exists)" | the units are stopped, charon killed |

In `ci` mode `ci-local.sh` runs as in CI, with its real-kernel tests in
privileged containers of the VM's own Docker. `guest.sh` makes the VM
behave like the CI runner in three ways:

- It applies the AppArmor additions that ci.yml gives the runner, for the
  profiles that exist.
- It switches off unprivileged user namespaces
  (`kernel.unprivileged_userns_clone=0`). The runner does not allow them,
  so the real-kernel tests skip in `test-unit` and run in `test-netns`.
  Debian allows them, and then they run unprivileged, where eBPF maps are
  refused.
- It caps the open-files limit of Docker's containers at 1048576. Debian's
  `docker.io` leaves it at about 2^30, and FRR sizes its poll tables by it:
  watchfrr asks for 8 GiB, aborts, and `frrstage` fails with "FRR is not
  reachable".

## Limits

- Changing the payload while the VM has it mounted does not work: the
  guest keeps its own view of the disk. Make a new payload and boot again.
- The live system keeps everything else in memory. Only the work disk
  (`ci`) and the payload's `results/` survive the VM.
