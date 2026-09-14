# Rangoon

Rangoon is a macOS/Linux Command & Control framework for authorized local testing.

This repository contains:

- `cmd/rangoon-server` - server and embedded console
- `cmd/rangoon-client` - CLI operator client
- `cmd/rangoon-implant` - generated agent source
- `rangoon-ui` - desktop operator UI
- `integrations/mythic` - Mythic payload type MVP
- `bof` - macOS/Linux BOF SDK and example BOF packs
- `wasm_script` - WASM script example
- `macho_script` - Mach-O script example
- `shellcode` - raw shellcode test sources

Use only in systems you own or have explicit permission to test.

## Prerequisites

- Go, matching `go.mod`
- Node.js/npm for the desktop UI frontend
- macOS or Linux lab machine

Verify the repository:

```sh
go test ./...
```

## Start the server

Local-only default:

```sh
go run ./cmd/rangoon-server
```

Private LAN listener:

```sh
go run ./cmd/rangoon-server \
  -addr 0.0.0.0:8443 \
  -listener-url https://192.168.0.206:8443
```

Headless server with operator password:

```sh
go run ./cmd/rangoon-server \
  -addr 0.0.0.0:8443 \
  -api-addr 0.0.0.0:9443 \
  -no-console \
  -operator-password 'change-this-password' \
  -tls-hosts localhost,127.0.0.1,192.168.0.206 \
  -rotate-tls
```

If the server IP changes, regenerate the certificate with `-tls-hosts` and `-rotate-tls`.

## Mythic payload type MVP

Rangoon can also be packaged as a Mythic payload type for basic Mythic HTTP
check-in, tasking, and response handling.

Current Mythic mode supports plaintext Mythic `http` C2 with AESPSK disabled.
See:

```text
docs/MYTHIC_USAGE.md
```

Package it:

```sh
./integrations/mythic/package_payload_type.sh
```

## Build the desktop UI

```sh
cd rangoon-ui/frontend
npm install
npm run build

cd ..
go build -tags "desktop,production" \
  -ldflags "-s -w -extldflags '-framework UniformTypeIdentifiers'" \
  -o build/bin/rangoon-ui .
```

Run it:

```sh
./build/bin/rangoon-ui
```

Connect with:

- API URL: `https://127.0.0.1:9443` or your server IP
- CA cert: `../server-state/server.crt`
- password: the value from `-operator-password`

## Connect with CLI

CLI:

```sh
go run ./cmd/rangoon-client \
  -url https://127.0.0.1:9443 \
  -state server-state
```

Password auth:

```sh
go run ./cmd/rangoon-client \
  -url https://192.168.0.206:9443 \
  -ca server-state/server.crt \
  -password 'change-this-password' \
  -name client-a
```

## Create a listener

From the console/client:

```text
rangoon> listener add lab-https --type=https-beacon --bind=0.0.0.0:8443 --url=https://192.168.0.206:8443
rangoon> listeners
```

Common listener types:

- `https-beacon`
- `https-mtls-beacon`
- `websocket-tls`
- `quic`
- `tcp-beacon`

`--bind` is where the server listens.
`--url` is what the generated agent connects to.

## Generate an agent

From the console/client:

```text
rangoon> generate --listener=lab-https --os=darwin --arch=arm64 --sleep=30 --jitter=20
rangoon> generate --listener=lab-https --os=linux --arch=amd64 --sleep=30 --jitter=20
```

Output goes to `out/`.

Payload formats:

- macOS: Mach-O executable
- Linux: ELF executable

Run the generated agent on your lab host. A session should appear in the UI or console.

## Basic session usage

List sessions:

```text
rangoon> sessions
```

Interact:

```text
rangoon> interact 1
beacon> help
beacon> info
beacon> pwd
beacon> ls
beacon> whoami
beacon> ps
```

Return to the server prompt:

```text
beacon> back
```

## File transfer

Download from the agent:

```text
beacon> download /tmp/test.txt
```

Upload to the agent:

```text
beacon> upload /local/path/test.txt /tmp/test.txt
```

Delete a remote test file:

```text
beacon> rm /tmp/test.txt
```

## BOF usage

Read the BOF SDK guide:

```text
bof/README.md
```

Direct BOF run:

```text
beacon> bof /absolute/path/to/bof/macos/sample.o hello
beacon> bof /absolute/path/to/bof/linux/sample.o hello
```

Import BOF JSON in the UI:

```text
bof/macos/sample.json
bof/linux/sample.json
bof/macos/ranbelt/ranbelt.json
bof/linux/ranpeas/ranpeas.json
```

Then run the imported command from a matching macOS/Linux session.

## More usage

See:

```text
docs/USAGE.md
```
