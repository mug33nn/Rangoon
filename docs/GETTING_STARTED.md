# Getting started with Rangoon

Rangoon has two operator interfaces. Both connect to the same Rangoon server;
choose one guide and follow it from start to finish.

| Interface | Guide | What you use |
|---|---|---|
| Desktop UI | [UI guide](UI.md) | Wails window, menus, and Beacon tabs. |
| CLI | [CLI guide](CLI.md) | Server console or `rangoon-client` terminal. |

The server is required for both interfaces. `go run ./cmd/rangoon-server`
starts the server and its embedded CLI console by default. Opening the UI does
not replace the server process. If you want to operate only through the UI,
start the server with `-no-console` as shown in the UI guide.

The `rangoon-client` process is optional. It connects to the server's operator
API and provides the same `rangoon>` console on another terminal or machine.

For Mythic payload-type integration, use the separate [Mythic guide](MYTHIC_USAGE.md).
For building full macOS payloads on Linux, see [Darwin cross-compilation](DARWIN_CROSS_COMPILE.md).
