# Rangoon

Rangoon is a macOS/Linux command-and-control lab framework for systems you own
or have explicit permission to test. It includes a Go server, a desktop
operator UI, a CLI operator client, generated agents, module examples, and an
optional Mythic integration.

## Choose your operator interface

Both interfaces use the same Rangoon server. Pick one guide; each includes its
own setup and first-session workflow.

| Interface | Start here | What you use |
|---|---|---|
| Desktop UI | [Desktop UI guide](docs/UI.md) | Wails window, menus, Beacon tabs, and Proxy Terminal. |
| CLI | [CLI guide](docs/CLI.md) | Embedded server console or optional `rangoon-client`. |

The server must keep running in either case. Starting `rangoon-server` normally
opens an embedded `rangoon>` CLI; the UI guide uses `-no-console` for a
server process without that prompt. The UI's `beacon>` tab sends commands to a
selected session. Its separate `proxy>` tab runs local commands through the
operator machine's proxychains setup.

## Requirements

- Go matching the version in `go.mod`.
- Node.js/npm for the desktop UI only.
- macOS or Linux lab hosts for generated agents.
- Optional Mythic and Docker for Mythic integration.
- Optional osxcross when a Linux builder needs full macOS native module support.

## Other guides

- [Getting started: choose UI or CLI](docs/GETTING_STARTED.md)
- [Usage guide index](docs/USAGE.md)
- [Mythic integration](docs/MYTHIC_USAGE.md)
- [Darwin cross-compilation](docs/DARWIN_CROSS_COMPILE.md)
- [BOF SDK and examples](bof/README.md)

Runtime state, generated payloads, downloads, logs, UI build output, and
compiled module artifacts are ignored by Git. Keep private certificates and
runtime files out of commits.
