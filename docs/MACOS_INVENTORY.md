# Rangoon macOS inventory

This page is the single inventory for the current macOS-focused Rangoon items.
It is documentation only: it does not change module behavior, command names,
task dispatch, transports, credentials handling, or persistence behavior.

Rangoon identifies macOS agents as `darwin`. In the console, use:

```text
agent(<session-id>)> modules
agent(<session-id>)> help modules
agent(<session-id>)> help both
agent(<session-id>)> help macos
agent(<session-id>)> help darwin
agent(<session-id>)> help native
agent(<session-id>)> help <module-name>
```

The console separates command visibility into:

- `help both`: commands usable on both macOS and Linux sessions.
- `help macos`: macOS-only platform modules.
- `help native`: local WASM/BOF/Mach-O/dylib module commands.
- `help modules`: full table-style inventory.

## Status labels

| Label | Meaning |
|---|---|
| Inventory | Read-only host, OS, filesystem, process, network, or configuration inventory. |
| Sensitive | Touches user-private data, secrets, prompts, screen contents, or broad content search. Keep this to explicit authorized lab use. |
| Control | Changes the lab host state or runs caller-supplied logic. Use only on disposable lab hosts. |
| Network | Performs network discovery or network plumbing. Keep it inside the lab network. |

## macOS platform modules

These are the platform-specific modules currently registered in
`internal/console/modules.go` for `darwin`.

| Command | Current category | Status | Purpose |
|---|---:|---|---|
| `jxa <script>` | core | Control | Runs JavaScript for Automation through the macOS automation bridge. |
| `osa <script>` | core | Control | Runs AppleScript through `osascript`. |
| `askpass [text]` | core | Sensitive | Displays a native password prompt. |
| `tcc` | enumeration | Inventory / Sensitive | Enumerates user and system TCC permission database entries. |
| `spotlight <query>` | enumeration | Sensitive | Searches indexed macOS content through Spotlight. |
| `ps_net` | enumeration | Inventory | Maps listening/network sockets to local processes. |
| `screenshot` | enumeration | Sensitive | Captures the current macOS screen. |
| `browser_history [base-dir]` | enumeration | Sensitive | Inventories browser history locations/content for supported browsers. |
| `wifi` | enumeration | Inventory | Lists network services and preferred SSIDs. |
| `wifi passwords` | enumeration | Sensitive | Attempts to read Wi-Fi secrets from Keychain-backed items. |
| `privesc` | privesc | Inventory / Sensitive | Produces a local privilege/escalation-relevant checklist. |
| `keychain` | credentials | Sensitive | Inventories Keychain metadata. |
| `keychain_find <service>` | credentials | Sensitive | Attempts to read one Keychain item by service name. |
| `clipboard` | credentials | Sensitive | Reads the current pasteboard contents. |
| `clipboard_watch [secs]` | credentials | Sensitive | Watches pasteboard changes for a bounded duration. |
| `hostsweep <base-prefix\|cidr>` | lateral | Network | Discovers hosts in a lab subnet. |
| `persist_shellrc <cmd>` | persistence | Control | Appends a caller-supplied command to shell profile locations. |
| `persist_list` | persistence | Inventory | Inventories persistence-relevant locations. |

## Universal commands commonly useful on macOS

These are not macOS modules; they are general Rangoon commands that also work
against macOS sessions when the underlying platform supports them.

| Command | Status | Purpose |
|---|---|---|
| `info` / `sysinfo` | Inventory | Refreshes session host, user, OS, architecture, PID, and runtime metadata. |
| `ps` / `processes` | Inventory | Lists processes. |
| `env` | Inventory / Sensitive | Lists environment variables. |
| `pwd` | Inventory | Shows the current working directory. |
| `ls [path]` | Inventory | Lists a directory. |
| `find <path> [glob]` | Inventory / Sensitive | Searches for files by name pattern. |
| `netstat` | Inventory | Lists network connections. |
| `interfaces` | Inventory | Lists network interfaces. |
| `routes` | Inventory | Lists routes. |
| `disk_usage` | Inventory | Lists filesystem usage. |
| `service_status <name>` | Inventory | Checks a service using available system tools. |
| `defenses` | Inventory / Sensitive | Inventories local security tooling indicators. |
| `read <path>` | Sensitive | Reads a remote file as base64. |
| `write <remote> <b64data>` | Control | Writes a remote file. |
| `download <remote> [local]` | Sensitive | Copies a remote file into local `downloads/`. |
| `upload <local> [remote]` | Control | Uploads a local file to the remote host; defaults to the Beacon working directory using the local filename. |
| `get <url> <remote-path>` | Control / Network | Instructs the agent to download a URL to a remote path. |
| `rm <path>` | Control | Deletes a remote file or directory. |
| `exec <prog> [args...]` | Control | Executes a program directly without a shell. |
| `shell <cmdline>` | Control | Executes through `/bin/sh -c`. |
| `portscan <host> <ports...>` | Network | Performs TCP connect checks inside the lab. |
| `socks [port]` / `socks stop` | Network | Starts or stops SOCKS5 tunneling through the session. |
| `rportfwd <port> <host> <dport>` / `rportfwd stop <port>` | Network | Starts or stops reverse port forwarding. |
| `sshexec <host> <user> <key> <cmd...>` | Control / Network | Runs a command over SSH with a private key. |
| `persist [name] [remove]` | Control | Installs or removes the built-in macOS LaunchAgent persistence path. |
| `selfdelete` | Control | Deletes the agent binary from disk. |
| `sleep <sec> [jitter 0-1]` | Control | Changes beacon timing. |
| `kill` | Control | Tasks the agent to exit. |

## Implementation map

| Area | File |
|---|---|
| macOS module registry and `help macos` output | `internal/console/modules.go` |
| Console command routing and module help lookup | `internal/console/console.go` |
| Agent task dispatch for module command names | `internal/implant/tasks.go` |
| Darwin implementations | `internal/implant/macos_darwin.go` |
| Non-Darwin stubs | `internal/implant/macos_other.go` |
| Darwin helper tests | `internal/implant/macos_test.go` |

## Recommended organization rule

Keep future macOS additions in one of these buckets:

- Inventory: read-only facts about the host.
- Sensitive: user-private data, screen, clipboard, secrets, or broad content
  search.
- Control: file writes, startup changes, command execution, or caller-supplied
  scripts.
- Network: discovery, proxying, forwarding, or remote service interaction.

This keeps the console, documentation, tests, and future UI safer to organize:
inventory actions can be shown by default; sensitive, control, and network
actions should be clearly labeled before use in a lab.
