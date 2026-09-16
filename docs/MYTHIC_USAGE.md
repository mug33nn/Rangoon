# Rangoon Mythic Usage Guide

This guide explains how to use Rangoon as a Mythic payload type in an
authorized lab environment.

Rangoon has two modes:

- **Rangoon mode**: the implant talks to the normal Rangoon server.
- **Mythic mode**: the implant talks to Mythic using the Mythic `http` C2
  profile and Mythic tasking format.

The Mythic integration is isolated from the normal Rangoon server/client. It is
only used by payloads built with `transport=mythic-http`.

## What you need

Install these on the same machine where you manage Mythic payload types:

- Mythic
- Mythic `http` C2 profile
- Go version matching `go.mod`
- Docker / Docker Compose
- the Rangoon source code

If you downloaded Rangoon from GitHub, start from the repository root:

```bash
cd Rangoon
```

## Install the Rangoon payload type

Package the Mythic payload type:

```bash
./integrations/mythic/package_payload_type.sh
```

This creates:

```text
.mythic-build/rangoon/
```

Install that generated package into Mythic:

```bash
cd /path/to/Mythic
sudo ./mythic-cli install folder /path/to/Rangoon/.mythic-build/rangoon
```

Start or restart Mythic:

```bash
sudo ./mythic-cli start
```

If Rangoon was already installed and you are updating it, rebuild only the
Rangoon container:

```bash
sudo docker compose up -d --build --force-recreate rangoon
```

Check that Mythic sees the service:

```bash
sudo ./mythic-cli status
sudo ./mythic-cli logs rangoon --lines 80
```

## Build a Rangoon payload

Open the Mythic web UI and create a new payload.

### 1. Select payload type

Choose:

```text
rangoon
```

### 2. Select target OS

Choose the target you want to build for:

```text
Linux
macOS
```

### 3. Configure payload options

Use these values as a simple starting point:

```text
goos: linux or darwin
goarch: amd64 or arm64
sleep: 10
jitter: 20
```

Use:

- `goos=linux` for Linux
- `goos=darwin` for macOS
- `goarch=amd64` for Intel/AMD 64-bit
- `goarch=arm64` for Apple Silicon or ARM64 Linux

For macOS payloads, choose the build mode:

```text
macos_build: basic
```

Use `basic` when the Rangoon Mythic payload-type service is running on Linux,
which is the normal Mythic Docker setup. This creates a macOS Mach-O payload
that can check in and run normal Mythic/Rangoon commands, but it does not
include macOS cgo-only native runners such as BOF, Mach-O, dylib, wasm, or
rinject.

Use:

```text
macos_build: native
```

only when the payload is built by a macOS/darwin+cgo builder. This is required
for BOF/Mach-O/dylib/wasm/rinject support in a macOS payload. A Linux Mythic
server can also build this mode if the Rangoon payload-type image includes a
Darwin cross-toolchain such as osxcross.

To package a Linux Mythic service image with an existing osxcross install:

```bash
export RANGOON_OSXCROSS_ROOT=/opt/osxcross
./integrations/mythic/package_payload_type.sh
cd /path/to/Mythic
sudo ./mythic-cli install folder /path/to/Rangoon/.mythic-build/rangoon
sudo ./mythic-cli build rangoon
```

The osxcross directory must contain `target/bin/o64-clang` for macOS amd64
builds and/or `target/bin/oa64-clang` for macOS arm64 builds. Rangoon does not
download or ship the Apple macOS SDK; provide your own SDK/toolchain on the
Linux builder before packaging.

For first-time osxcross setup on Linux, including SDK packaging, dependency
installation, standalone Rangoon usage, and Mythic packaging, see:

```text
docs/DARWIN_CROSS_COMPILE.md
```

### 4. Select commands

The current Mythic payload type registers core and extended text-output
commands.

Core commands:

```text
cd
exit
info
ls
ps
pwd
sleep
sysinfo
whoami
```

Extended wrappers currently present:

```text
askpass
browser_history
cat
clipboard
creds
defenses
disk_usage
env
exec
find
id_rsa
interfaces
jxa
keychain
keychain_find
link_tcp
netstat
osa
persist_list
portscan
privesc
rinject
rportfwd
rspawn
rspawnto
routes
service_status
shell
spotlight
sshexec
tcc
wifi
```

Extended wrappers currently present:

```text
askpass
browser_history
cat
clipboard
creds
defenses
disk_usage
env
exec
find
id_rsa
interfaces
jxa
keychain
keychain_find
link_tcp
netstat
osa
persist_list
portscan
privesc
rinject
rportfwd
rspawn
rspawnto
routes
service_status
shell
spotlight
sshexec
tcc
wifi
```

File API commands (operator attaches a file in the Mythic UI modal, the
agent fetches it chunk by chunk, or the agent pushes files back):

```text
bof       (modal: .o file + arguments)   runs the object in memory
wasm      (modal: .wasm + arguments)     runs the module in the sandbox
macho     (modal: binary + arguments)    loads a Mach-O executable
dylib     (modal: .dylib)                loads a dylib in memory (macOS)
upload    (modal: file + remote path)    writes the file on the target
download  <path>                         pulls the file back to Mythic
screenshot                                captures to Mythic (macOS)
rinject   (modal: pid + shellcode file,  injects via hex or file
           or pid + hex literal)
```

These wrappers pass Mythic task arguments into Rangoon's internal command
dispatcher; file commands go through the Mythic file API (512 KiB chunks,
`upload` request entries to fetch, two-stage `download` entries to send
files back).

Select the commands you want available in Mythic.

### 5. Select C2 profile

Choose:

```text
http
```

Do not choose `None`.

If the dropdown shows both `None` and `http`, select `http`, then click
`Include Profile`.

### 6. Configure the `http` C2 profile

Rangoon supports plaintext and AES-encrypted Mythic HTTP. For encrypted
traffic (recommended):

```text
AESPSK: aes256_hmac
encrypted_exchange_check: true
callback_host: http://YOUR_MYTHIC_HOST
callback_port: 80
post_uri: /agent_message
```

For plaintext (testing only):

```text
AESPSK: none
encrypted_exchange_check: false
```

Then build the payload.

## Run commands from Mythic

After the payload checks in, open the callback in Mythic and task it with
commands such as:

```text
pwd
ls
cd /tmp
ps
sysinfo
info
sleep 20
exit
```

`exit` stops the Rangoon Mythic beacon loop.

## Important notes

### AESPSK

Both profile modes are supported:

```text
AESPSK: aes256_hmac   + encrypted_exchange_check: true   (encrypted, recommended)
AESPSK: none          + encrypted_exchange_check: false  (plaintext, testing)
```

With `aes256_hmac`, Mythic generates a per-payload key at build time and
passes it to the Rangoon builder through the `AESPSK` profile parameter. The
normal Rangoon server/client mode does not use this setting.

If an older Rangoon payload type install is in place, reinstall it:

```bash
./integrations/mythic/package_payload_type.sh
cd /path/to/Mythic
sudo ./mythic-cli install folder /path/to/Rangoon/.mythic-build/rangoon
sudo docker compose up -d --build --force-recreate rangoon
```

A known limitation of the current response mapper: task completion is
reported (status `success`) but `user_output` text may not appear in the
UI for some commands — full response formatting is the next phase.

### HTTPS / 443

Port `443` and HTTPS are separate from Mythic AESPSK.

Plain HTTP testing setup:

```text
http://YOUR_MYTHIC_HOST:80
```

HTTPS/443 is configured in Mythic’s `http` C2 profile. Use a callback host that
starts with `https://` and configure the profile/listener for port `443`.
Rangoon embeds the callback URL Mythic gives to the builder.

## Troubleshooting

### Error: `Rangoon needs exactly one selected http C2 profile`

Start a new payload build and select only the `http` C2 profile.

Make sure `None` is not selected.

### AESPSK build or callback errors

Check that the `http` C2 profile uses one matching pair:

```text
AESPSK: aes256_hmac   and encrypted_exchange_check: true
AESPSK: none          and encrypted_exchange_check: false
```

If you changed the profile mode, rebuild the payload and reinstall/restart the
Rangoon Mythic container.

### `http` or `exit` does not appear in Mythic

Refresh the Mythic page.

If it still does not appear, rebuild the Rangoon service:

```bash
cd /path/to/Mythic
sudo docker compose up -d --build --force-recreate rangoon
sudo ./mythic-cli status
```

### Payload builds, but no callback appears

Check:

- the target test machine can reach `callback_host`
- `callback_host` is a real reachable IP or hostname
- `callback_host` is not `0.0.0.0`
- the Mythic `http` C2 container is running
- `post_uri` is `/agent_message`
- local firewall or routing is not blocking the connection

## Current feature status

Working:

- Mythic payload build
- Mythic `http` C2 profile
- plaintext testing mode
- AESPSK profile mode
- check-in
- tasking
- text responses
- core command wrappers
- extended text-output command wrappers
- `exit`

Not implemented yet:

- Mythic file API integration for upload/download
- file-backed BOF execution through Mythic
- file-backed WASM execution through Mythic
- file-backed Mach-O object/executable execution through Mythic
- file-backed dylib execution through Mythic
- screenshots through Mythic file handling
- SOCKS/proxy
- native Rangoon module JSON loading through Mythic
