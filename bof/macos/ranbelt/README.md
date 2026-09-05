# Ranbelt macOS BOF Pack

Ranbelt is a small read-only macOS host-enumeration BOF pack for Rangoon.

Each command is one `.c` file compiled to one `.o` file. Import `ranbelt.json` in the Rangoon Scripts tab, then run the command from a macOS session.

## Files

- `rangoon_bof.h` - Rangoon BOF SDK header.
- `ranbelt_common.h` - shared helper functions for output, path checks, and bounded directory listings.
- `*.c` - BOF source files.
- `*.o` - compiled BOF object files.
- `ranbelt.json` - script manifest to import into Rangoon.

## Compile on macOS

From this folder:

```sh
clang -c -O1 -fno-pic -fno-stack-protector -I . -o sysinfo.o sysinfo.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o identity.o identity.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o processes.o processes.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o software.o software.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o persistence.o persistence.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o network.o network.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o security.o security.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o creds_inventory.o creds_inventory.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o files.o files.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o tcc_mdm.o tcc_mdm.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o storage.o storage.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o containers.o containers.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o environment.o environment.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o hardware.o hardware.c
```

Or compile all at once:

```sh
for f in *.c; do clang -c -O1 -fno-pic -fno-stack-protector -I . -o "${f%.c}.o" "$f"; done
```

## Import

In Rangoon UI:

1. Open `Scripts`.
2. Import `bof/macos/ranbelt/ranbelt.json`.
3. Make sure the `path` column points to this folder.

## Commands

| Command | Purpose |
| --- | --- |
| `ranbelt-sysinfo` | macOS version/build, kernel, architecture, hardware, hostname, uptime |
| `ranbelt-identity` | current user, groups, local users, admin group |
| `ranbelt-processes` | running processes |
| `ranbelt-software` | installed apps, browsers, developer tools, receipts |
| `ranbelt-persistence` | LaunchAgents, LaunchDaemons, login/startup paths, shell startup files |
| `ranbelt-network` | interfaces, IPs, DNS preview, network config paths |
| `ranbelt-security` | SIP/Gatekeeper/XProtect/FileVault/Firewall/EDR path inventory |
| `ranbelt-creds-inventory` | credential-related file presence only; no secret values |
| `ranbelt-files` | writable locations, shared dirs, mounted volumes |
| `ranbelt-tcc-mdm` | MDM/profile/TCC database path inventory |
| `ranbelt-storage` | mounted filesystems and capacity metadata |
| `ranbelt-containers` | Docker/Podman/Colima/Lima/VM app inventory |
| `ranbelt-environment` | selected environment/context values |
| `ranbelt-hardware` | hardware and peripheral-related metadata |

## Safety model

These BOFs are intended for local lab host enumeration:

- They do not delete or modify files.
- They do not install persistence.
- They do not dump passwords, keychain items, browser credentials, tokens, or private key contents.
- Output is capped where directory/process listings can be large.

For checks that normally require external tools or Apple frameworks, the BOF reports file/path metadata instead of spawning commands.
