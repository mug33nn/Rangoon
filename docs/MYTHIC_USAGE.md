# Rangoon Mythic Usage Guide

This guide explains how to use Rangoon as a Mythic payload type in an
authorized lab environment.

Rangoon has two modes:

- **Rangoon mode**: the implant talks to the normal Rangoon server.
- **Mythic mode**: the implant talks to Mythic using the Mythic `http` C2
  profile and basic tasking format.

The Mythic integration is currently an MVP for basic commands.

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

### 4. Select commands

The current Mythic MVP supports:

```text
cd
exit
info
ls
ps
pwd
sleep
sysinfo
```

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

For the current Rangoon Mythic MVP, use plaintext Mythic HTTP:

```text
AESPSK: none
encrypted_exchange_check: false / off
callback_host: http://YOUR_MYTHIC_HOST
callback_port: 80
post_uri: /agent_message
```

Example:

```text
callback_host: http://YOUR_MYTHIC_HOST
callback_port: 80
post_uri: /agent_message
AESPSK: none
encrypted_exchange_check: false
```

Then build the payload.

## Run commands from Mythic

After the payload checks in, open the callback in Mythic and task it with basic
commands:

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

The current Rangoon Mythic mode supports:

```text
AESPSK: none
encrypted_exchange_check: false
```

It does not yet support:

```text
AESPSK: aes256_hmac
encrypted_exchange_check: true
```

That requires adding Mythic encrypted message support to the implant.

### HTTPS / 443

Port `443` and HTTPS are separate from Mythic AESPSK.

The current recommended starting setup is:

```text
http://YOUR_MYTHIC_HOST:80
```

After the basic mode is stable, HTTPS can be added separately.

## Troubleshooting

### Error: `Rangoon MVP needs exactly one selected http C2 profile`

Start a new payload build and select only the `http` C2 profile.

Make sure `None` is not selected.

### Error: `Set the http C2 AESPSK/crypto option to none`

In the `http` C2 profile settings, change:

```text
AESPSK: none
encrypted_exchange_check: false / off
```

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
- Mythic `http` C2 profile with AESPSK disabled
- basic check-in
- basic tasking
- basic responses
- `exit`

Not implemented yet:

- Mythic AESPSK encrypted exchange
- HTTPS/443 default profile
- file upload/download through Mythic
- screenshots
- SOCKS/proxy
- advanced Rangoon module commands through Mythic
