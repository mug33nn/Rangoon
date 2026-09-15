# RanPEAS Linux BOF Pack

RanPEAS is a small, read-only Linux host-enumeration BOF pack for Rangoon.

It is inspired by the useful inventory/checklist style of linPEAS, but it is intentionally smaller and safer for BOF usage.

## What it does not do

RanPEAS intentionally does not:

- search the filesystem for password/API-key regexes
- brute force passwords
- run `sudo -l`
- run network scans
- write test files
- modify persistence
- dump private keys, tokens, browser credentials, or credential file contents

Credential-related checks are inventory-only: they report whether common paths exist.

## Files

- `rangoon_bof.h` - Rangoon BOF SDK header.
- `ranpeas_common.h` - Linux syscall and output helpers.
- `*.c` - BOF source files.
- `*.o` - Linux amd64 ELF BOF objects used by `ranpeas.json`.
- `*.arm64.o` - optional Linux arm64 ELF BOF objects.
- `ranpeas.json` - script manifest to import into Rangoon.

## Compile for Linux amd64

From this folder:

```sh
for f in *.c; do
  clang -target x86_64-linux-gnu -c -O1 -ffreestanding -fno-builtin -fno-pic -fno-stack-protector -I . -o "${f%.c}.o" "$f"
done
```

## Compile for Linux arm64

From this folder:

```sh
for f in *.c; do
  clang -target aarch64-linux-gnu -c -O1 -ffreestanding -fno-builtin -fno-pic -fno-stack-protector -I . -o "${f%.c}.arm64.o" "$f"
done
```

`ranpeas.json` references the amd64 `.o` files by default.
For Linux arm64 sessions, use `ranpeas-arm64.json`.

## Import

In Rangoon UI:

1. Open `Scripts`.
2. Import the manifest that matches the Linux session architecture:
   - amd64: `bof/linux/ranpeas/ranpeas.json`
   - arm64: `bof/linux/ranpeas/ranpeas-arm64.json`
3. Make sure the `path` column points to this folder.

## Commands

| Command | Purpose |
| --- | --- |
| `ranpeas-sysinfo` | kernel, hostname, architecture, OS release, uptime, CPU, memory |
| `ranpeas-identity` | UID/GID context, users, groups, identity status |
| `ranpeas-privileges` | capabilities, seccomp, sudo/admin inventory, common privileged paths |
| `ranpeas-processes` | process list from `/proc` |
| `ranpeas-software` | package managers, dev tools, applications, `/opt` |
| `ranpeas-persistence` | systemd, cron, init, startup, shell startup locations |
| `ranpeas-network` | interfaces, routes, socket tables, DNS, hosts, network config paths |
| `ranpeas-security` | SELinux, AppArmor, Yama, firewall/audit tools, EDR/AV paths |
| `ranpeas-containers` | Docker/container/Kubernetes context, sockets, tools |
| `ranpeas-files` | common directories, mounts, filesystem types |
| `ranpeas-storage` | partitions, mounts, block devices, disk ID directories |
| `ranpeas-creds-inventory` | credential-related path presence only |
| `ranpeas-environment` | process context and environment variable names only |
| `ranpeas-hardware` | CPU, memory, DMI, USB, PCI inventory |
