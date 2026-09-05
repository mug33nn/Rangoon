# Modules

Rangoon currently keeps the agent task set explicit and built in. The safe
module foundation is a signed external-module manifest verifier in
`internal/modules`; it verifies an Ed25519 detached signature over a JSON
manifest and checks the referenced binary's SHA-256 before anything can use it.

This is intentionally not an in-memory loader and does not add evasion behavior.
Use it as a trust boundary for future lab modules that run as normal external
tools.

Rangoon also supports sandboxed WASI modules with the `wasm <file.wasm>
[args...]` session command. See [WASM modules](WASM_MODULES.md).

## Built-in benign modules

These task names are read-only inventory helpers:

| Module | Task |
|---|---|
| `sysinfo` | host/user/os/process metadata |
| `processes` | process inventory |
| `interfaces` | network interface inventory |
| `routes` | routing table |
| `disk_usage` | filesystem usage |
| `service_status <name>` | service status using system tools |

The older aliases still work: `info` for `sysinfo`, and `ps` for `processes`.

## Manifest shape

```json
{
  "name": "inventory",
  "version": "1.0.0",
  "description": "Example external lab module",
  "os": ["linux", "darwin"],
  "arch": ["amd64", "arm64"],
  "binary": "inventory",
  "sha256": "<hex sha256 of binary>"
}
```

Sign the manifest bytes with Ed25519 and store the detached signature beside
the manifest, for example `module.json.sig`.
