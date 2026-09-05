# Rangoon desktop UI

`rangoon-ui` is a Wails desktop operator client. It connects to the existing
Rangoon operator API and does not replace `rangoon-server`, `rangoon-client`,
or `rangoon-tui`.

## What it currently includes

- Login popup for the operator API.
- Session table with Cobalt Strike-style table layout.
- Session status icons for active/dead sessions, with a sparkle marker for high-privilege metadata.
- Listener bottom tab for listener list and actions.
- Light-themed popup dialogs for login, listener creation/edit, payload generation, session metadata, and help.
- Payload generation dialog from a selected listener.
- Selected-session note/tag dialog.
- Top menu for Server, View, Payloads, Listeners, Modules, Sessions, and Help.
- Compact toolbar shortcuts below the menu.
- Draggable splitter between the session table and console.
- Resizable session/listener table columns.
- Bottom event log.
- Closable bottom tabs for listener view and per-session consoles.
- Downloads bottom tab, opened from `View -> Downloads`.
- Proxy Pivots bottom tab, opened from `View -> Proxy Pivots`.
- Jobs bottom tab, opened from `View -> Jobs`.
- Per-session bottom tab with a `beacon>` command prompt.
- Selecting a bottom Beacon tab also selects/highlights that session in the top table.
- Console-style `help` output from the bottom `beacon>` prompt.

The UI supports `download <remote-path>` and `upload <local-path> [remote-path]`
from a Beacon terminal. `screenshot` save handling remains CLI-oriented for now.

## Prerequisites

- Go matching `go.mod`
- Node/NPM
- Wails CLI

Install Wails if needed:

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

If your shell cannot find `wails`, use the full path:

```sh
$(go env GOPATH)/bin/wails version
```

## Run the server

Example headless server:

```sh
go run ./cmd/rangoon-server \
  -api-addr 0.0.0.0:9443 \
  -no-console \
  -no-listener \
  -operator-password='change-this-long-password' \
  -tls-hosts localhost,127.0.0.1,192.168.0.204 \
  -rotate-tls
```

`-no-listener` skips creating the default listener. Saved listeners are still
restored automatically. Add `-no-restore-listeners` when you want to start only
the operator API with no restored beacon listeners.

For a remote UI client, copy `server-state/server.crt` to the UI machine and
use the server's reachable API URL, for example:

```text
https://192.168.0.204:9443
```

## Run the UI in development

From the UI project directory:

```sh
cd rangoon-ui
$(go env GOPATH)/bin/wails dev
```

Connect with:

```text
API URL:     https://127.0.0.1:9443
CA cert:     ../server-state/server.crt
Password:    change-this-long-password
Client name: rangoon-ui
```

When running from `rangoon-ui/`, use `../server-state/server.crt` and
`../server-state/operator-token` for local token/cert files.

Token file is optional. If you start the server with
`-operator-password=...`, use the password field and leave token file empty.
The token file is only for bearer-token login using the server-generated
`server-state/operator-token` file.

If the UI is connected but a newly started CLI/TUI client fails TLS verification
with `x509: certificate signed by unknown authority` or `ECDSA verification
failure`, the running server may be serving an older certificate from memory
while `server-state/server.crt` was overwritten by a later `-rotate-tls` start.
Either restart the server and reconnect all clients using the current
`server-state/server.crt`, or export the live cert from the running API and use
that cert for the temporary client:

```sh
openssl s_client -connect 127.0.0.1:9443 -servername 127.0.0.1 -showcerts </dev/null 2>/dev/null \
  | openssl x509 -out live-server.crt
```

Normal rule: use `-rotate-tls` only when the server's reachable IP/DNS changed,
then reconnect the UI with the newly generated cert.

After successful login, the login popup closes and the main UI shows the
session table.

## UI workflow

- `Server` / `Connect` opens the login popup.
- `Listeners` opens the listener manager popup.
- `Add Listener` opens the listener popup in new-listener mode.
- `Payloads` / `Generate Payload` opens the payload generator popup.
- `Session` / `Note/Tags` opens the selected-session metadata popup.
- `Help` opens the UI help/about popup.
- Each popup has an `X` close button.
- Each popup also has simple window-style controls:
  - `-` hides the popup.
  - `□` toggles maximized popup size.
  - `×` closes the popup.

`Sessions` means the full session table. `Session` means actions for the
currently selected session.

Right-click a session row for:

- Note / Tags
- Color
- Exit
- Remove

Exit queues the normal agent exit task for the selected session. Remove calls
the operator API and deletes that session from the server's active registry and
persisted history. Remove is cleanup only; it does not send an exit task, so use
Exit first when you want the agent to stop.

The UI hides only the exact removed session row in the current UI window while
the server delete request is processed. It does not persist hidden rows in
browser storage. If you need to display locally hidden rows again before the
next refresh, use `Sessions > Show Removed Rows`.

Session colors are UI-only and saved locally in the UI browser storage.

Popup windows can be moved by dragging their title/header area. The `-`, `□`,
and `×` controls minimize, maximize/restore, and close the popup.

The divider between the session table and the bottom console can be dragged to
resize the console area.

The session table's `listener` column shows the named listener that received the
session when that metadata is available. Older/default sessions may fall back to
the only active listener name, a matching listener bind address, or `default`.

Table columns can be resized by dragging the right edge of a column header.

Session icon meanings:

- Bright monitor: active/live session.
- Gray monitor: inactive/dead historical session.
- Sparkle marker: metadata indicates high privilege, such as UID `0`, `root`, `Administrator`, or `SYSTEM`.

Listener edit is implemented as a restart because the current operator API has
add/stop listener operations, not a separate update operation. The UI stops the
old listener and adds the updated definition; if adding the new definition
fails, it attempts to restore the old listener.

Listener Delete uses the existing stop/remove listener API. In the current
server model, listeners are live jobs, so deleting a listener removes that
listener job from the server.

Listener definitions are server-side state. Closing the UI does not stop
listeners. Saved listener definitions are restored when the server restarts.
Explicit listener Remove/Delete stops the listener and removes its saved
definition.

## Build the UI

From the UI project directory:

```sh
cd rangoon-ui
$(go env GOPATH)/bin/wails build -m -nopackage
```

The binary is written to:

```text
rangoon-ui/build/bin/rangoon-ui
```

Important: `npm run build` only rebuilds the frontend assets in
`rangoon-ui/frontend/dist`. The desktop app embeds those assets into the Go
binary, so after changing frontend code you must rebuild the Wails/Go binary
too.

Full manual build:

```sh
cd rangoon-ui/frontend
npm run build

cd ..
$(go env GOPATH)/bin/wails build -m -nopackage
```

If the Wails CLI is not installed, but dependencies are already available, this
fallback build also works on macOS:

```sh
cd rangoon-ui/frontend
npm run build

cd ..
go build \
  -tags "desktop,production" \
  -ldflags "-s -w -extldflags '-framework UniformTypeIdentifiers'" \
  -o build/bin/rangoon-ui .

cp build/bin/rangoon-ui build/bin/rangoon-ui.app/Contents/MacOS/rangoon-ui
```

Run the rebuilt app:

```sh
./build/bin/rangoon-ui
```

Do not use plain `go build` for the UI. A plain build lacks the required Wails
build tags and exits with:

```text
Wails applications will not build without the correct build tags.
```

## Linux build notes

Wails supports Linux desktop builds, but Linux needs GTK/WebKit development
packages. On newer Ubuntu versions, Wails may require:

```sh
$(go env GOPATH)/bin/wails build -tags webkit2_41
```

Build and test the Linux UI on a Linux machine first. Keep
`rangoon-client` available as the fallback operator client.

## Session console behavior

Select a session in the table, then type commands in the bottom prompt:

```text
beacon> help
beacon> help both
beacon> help macos
beacon> help native
beacon> modules
beacon> ps
beacon> jobs
beacon> jobkill t3
beacon> shell whoami
beacon> wasm ./hello.wasm one two
```

Results are routed back into that session's bottom tab. The UI also persists
the exact terminal transcript to the server, including typed commands, local
help output, typo/wrong command errors, `tasks`, `jobs`, script commands,
queued-task status lines, and task results. When you close and reopen the UI,
opening a Beacon tab restores from that transcript first. It remains available
until you delete the server state/log files.

The structured terminal transcript is:

```text
server-state/logs/operator_terminal.jsonl
```

Beacon terminal lines include local UI timestamps in `[HH:MM:SS]` format for
command queue time and result arrival time.

`jobs` lists queued/sent/running tasks for the selected session. `tasks` lists
full task history. `jobkill <task-id>` cancels a task only while it is still
queued on the server; already sent/running tasks require future cooperative
agent-side cancellation.

Terminal text can be selected with the mouse. Right-click the Event Log or a
Beacon terminal tab for `Copy Selection`, `Copy Tab Output`, or `Clear Tab`.
Right-click the `beacon>` command input for `Cut`, `Copy`, `Paste`, and
`Select All`. Cmd/Ctrl+C, Cmd/Ctrl+V, Cmd/Ctrl+X, and Cmd/Ctrl+A are also
handled while the command input is focused.

The UI sends normal tasks through the operator API. It does not add new agent
capabilities.

For `wasm <file.wasm> [args...]`, the UI backend reads the local `.wasm` file
from the operator machine and sends it to the selected session as a sandboxed
WASI task. See `docs/WASM_MODULES.md`.

## File transfers

Open `View -> Downloads` to show server-side download records.

Use transfers from an active Beacon terminal:

```text
beacon> download /remote/path/file.txt
beacon> upload /local/path/tool.txt /remote/path/tool.txt
beacon> upload /local/path/tool.txt
```

Current implementation:

- The UI asks the operator API to create a server-side download record.
- The server queues agent `download_chunk` tasks for the selected session.
- Each chunk is written under `server-state/downloads/<session-id-prefix>/`.
- The Downloads tab records host, file name, remote path, requesting operator,
  received/total size, chunk count, status, and time.
- The task result shown to operators is sanitized, for example:
  `download saved on server: /remote/path/file.txt (1234 bytes, 1 chunks)`.
- `Sync Files` copies the selected server-side file to the current operator
  machine.
- `Delete Files` removes the selected server-side downloaded file and record.
- Uploads are staged on the server under
  `server-state/uploads/<session-id-prefix>/`, then delivered to the agent with
  agent `upload_chunk` tasks.
- If the remote path is omitted, the UI uses the current Beacon working
  directory with the local filename. If the UI has not learned the cwd yet, it
  sends the filename only, which the agent resolves relative to its current cwd.
- Upload records are kept in server/API state for audit/debugging, but the UI
  Downloads tab shows downloaded files only.
- All connected operators can open `View -> Downloads` and see the same
  server-side download records.

This mirrors the Cobalt Strike team-server pattern: the server is the source of
truth for file transfer records, and each operator syncs completed downloads
from the server when needed.

## Proxy pivots and jobs

Open `View -> Proxy Pivots` to show the current server-side SOCKS pivot. The
current implementation supports one SOCKS listener at a time.

Start SOCKS from a Beacon terminal:

```text
beacon> socks 1080
```

Stop SOCKS from the Proxy Pivots panel or from a Beacon terminal:

```text
beacon> socks stop
```

Open `View -> Jobs` to show queued, sent, and running tasks for live,
non-exiting sessions. This panel is for active Rangoon tasks, not historical
commands. Historical commands/results remain in each Beacon terminal log.

`Cancel Queued` only cancels tasks that have not been delivered to an agent
yet. Sent/running tasks may already be executing and should be stopped with
their own command where supported, for example:

```text
beacon> rportfwd stop <bind-port>
beacon> jobkill <task-id>
```

`Exit Session` queues the normal agent exit task for the selected job's session.
OS process termination should be implemented as a separate explicit process
action against a selected PID, not as a generic Jobs-panel action.

## Multi-operator terminal attribution

When multiple UI clients connect to the same operator API, each client should
use a distinct `Client name` in the login dialog. Terminal commands, transfer
requests, task ownership, and live result events are tagged with that operator
name. Your own terminal lines are shown normally; lines generated by another
operator are prefixed with that operator name.

## Script Manager

The desktop UI has a `Modules -> Script Manager` tab. Use this tab to load
script definitions into the operator UI. You do not execute scripts from this
manager panel; after loading, run the loaded command from a Beacon terminal so
you can provide the correct arguments.

Buttons:

| Button | Behavior |
|---|---|
| `Load` | Add a local manifest JSON or `.wasm` path to the UI list. |
| `Unload` | Remove the selected path from the UI list. |
| `Reload` | Mark the selected path as reloaded. The backend always re-reads the file when you run it. |
| `Script Help` | Open a popup with help for the selected script command, or list loaded script commands. |

The module list is stored in browser local storage on the operator machine.
It does not upload modules to the server when you load a script. The `.wasm`,
`.o`, Mach-O, or dylib payload file is read and sent only when you type the
loaded command in a Beacon terminal.

Manifest-loaded commands can be used directly in the Beacon prompt:

```text
beacon> help
beacon> help hello
beacon> hello one two
```
