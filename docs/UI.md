# Rangoon desktop UI guide

Use this guide when you want to operate from the Rangoon window. The UI
connects to a running Rangoon server; it is not itself the server. Use Rangoon
only on systems you own or are authorized to test.

## 1. Get and verify the source

From a terminal on the operator machine:

```sh
git clone https://github.com/mug33nn/Rangoon.git
cd Rangoon
go mod download
go test ./cmd/... ./internal/...
```

You need Go matching `go.mod` and Node.js/npm for the UI build.

## 2. Start the server

For a local lab, open a separate terminal at the repository root and run:

```sh
go run ./cmd/rangoon-server \
  -no-console \
  -operator-password 'change-this-password'
```

The default beacon listener is `127.0.0.1:8443`; the operator API used by the
UI is `https://127.0.0.1:9443`. Keep this server process running.

For a LAN lab, replace `YOUR_SERVER_IP` with the reachable server IP:

```sh
go run ./cmd/rangoon-server \
  -addr 0.0.0.0:8443 \
  -api-addr 0.0.0.0:9443 \
  -listener-url https://YOUR_SERVER_IP:8443 \
  -operator-password 'change-this-password' \
  -tls-hosts localhost,127.0.0.1,YOUR_SERVER_IP \
  -rotate-tls \
  -no-console
```

`-addr` is the beacon listener bind address. `-api-addr` is where the UI
connects. `-listener-url` is placed in generated agents. The API URL's hostname
or IP must be included in `-tls-hosts`.

## 3. Build and open the UI

From the repository root on macOS:

```sh
cd rangoon-ui
npm --prefix frontend install
npm --prefix frontend run build
CGO_LDFLAGS='-framework UniformTypeIdentifiers' go build -tags production -o build/bin/rangoon-ui .
./build/bin/rangoon-ui
```

Run the binary from `rangoon-ui/` so the default CA path in the Connect dialog
points at `../server-state/server.crt`. If your server is on another machine,
copy its `server.crt` securely and enter that file's path instead. Plain
`go build` without the Wails `production` tag creates a binary that reports a
missing build-tags error when launched.

In the **Connect to Rangoon** dialog, enter:

| Field | Local lab example |
|---|---|
| API URL | `https://127.0.0.1:9443` |
| CA cert | `../server-state/server.crt` |
| Password | the value of `-operator-password` |
| Client name | `rangoon-ui` |

For a remote server, use `https://YOUR_SERVER_IP:9443` and the copied CA
certificate. The UI remembers the last successful API URL.

## 4. Create a listener and generate an agent

The server starts a default listener unless you used `-no-listener`. In the UI,
open **Listeners → Manage Listeners** to inspect it. Use **Listeners → Add
Listener** for another listener; choose a free bind port and a public URL
reachable from the lab host. A bind address such as `0.0.0.0:8444` is not a
valid public URL.

Open **Payloads → Generate Payload**, choose the listener, target OS and
architecture, then click **Generate**. Generated payloads are written to
`out/`. Run one on your authorized lab host; its session appears in the UI.
For full macOS builds on Linux, see [Darwin cross-compilation](DARWIN_CROSS_COMPILE.md).

## 5. Use a Beacon session

Select a session from the Sessions table to open its Beacon tab. The `beacon>`
input in that tab runs commands in the selected session. For example:

```text
beacon> help
beacon> info
beacon> whoami
beacon> pwd
beacon> ls
beacon> sleep 30 20
```

`sleep 30 20` sets a 30-second sleep with 20% jitter. In the Sessions table,
**Last** shows time since check-in and **Sleep** estimates the next check-in.
File commands such as `read`, `download`, and `upload` also go in the Beacon
tab. The UI uses local operator files for uploads and module imports.

## 6. Modules and playbooks

Open **Modules → Script Manager → Load** to import a module manifest, for
example `bof/macos/sample.json`, `bof/linux/sample.json`, or
`wasm_script/hello.json`. Run imported commands from the selected Beacon tab.
Only use modules that match the session OS and architecture. See
[bof/README.md](../bof/README.md) for BOF builds and examples.

Open **Modules → Playbooks** to create a local command list:

1. Select a session, then click **New** in Playbooks.
2. Add commands and optional arguments.
3. Choose whether to stop or continue on a command error, and set an optional
   delay.
4. Save the playbook, select it, and click **Run**.

Output appears in the normal Beacon terminal. Playbooks are saved on the UI
operator machine, not shared between machines.

To change the UI color theme, open **View → Themes**.

## 7. SOCKS and the proxy terminal

Start SOCKS from the selected session's **Beacon terminal**:

```text
beacon> socks 1080
```

Open **View → Proxy Pivots** to see the running SOCKS listener. The panel has
**Terminal**, **Stop**, **Refresh**, and **Help** buttons. **Terminal** opens a
separate `proxy>` tab for commands running on the UI operator machine through
`proxychains4` (or `proxychains`). It is not the Beacon terminal.

Configure your proxychains installation manually on the UI operator machine.
The config file path depends on that machine's installation. The SOCKS listener
binds to `127.0.0.1` on the **Rangoon server machine**. When the UI and server
run on the same machine, add that listener to the proxy list, for example:

```text
socks5 127.0.0.1 1080
```

Rangoon does not edit or generate this config. With proxychains installed and
available in the UI process's `PATH`, you can enter a local command in the
`proxy>` tab, for example:

```text
proxy> curl https://example.com
```

If the UI runs on a different machine from the server, `127.0.0.1:1080` on
the UI machine does not reach the server's listener. The Proxy Terminal needs
a reachable local forwarding path to that server-side listener before these
commands can use it.

The `proxy>` tab also accepts `socks [port]`, `socks stop`, `help`, and `clear`.
Starting SOCKS there requires a selected Beacon session. **Stop** in Proxy
Pivots stops the SOCKS listener. A working local listener does not guarantee
that a target is reachable through the selected session.

## Troubleshooting

- If the UI reports a TLS certificate error, check that the API URL's IP or
  hostname appears in the server's `-tls-hosts`, rotate the certificate if it
  changed, and use the matching `server.crt` in the UI.
- If the UI shows old assets, rebuild the frontend and the `production` binary
  using the commands in section 3, then restart the UI.
- If Proxy Terminal cannot find `proxychains4` or `proxychains`, install it on
  the UI operator machine and make it visible in the UI process's `PATH`.
- Do not commit generated `server-state/`, `out/`, `downloads/`, `logs/`, or UI
  build output.
