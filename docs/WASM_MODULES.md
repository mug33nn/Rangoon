# WASM modules

Rangoon supports sandboxed WASI modules through the `wasm` session command.

This is not a native object loader. The agent uses `wazero` to run a `.wasm`
module in a constrained runtime.

For the detailed UI/server/implant implementation flow, see
[WASM implementation flow](wasm_implementation.md).

## Build the example module

From the Rangoon repository root:

```sh
GOOS=wasip1 GOARCH=wasm go build -o wasm_script/hello.wasm ./examples/wasm/hello
```

The example prints:

- a hello message
- host metadata exposed by the agent as WASI environment variables
- optional command arguments

## Run from the CLI console

```text
rangoon> interact 1
agent(<session-id>)> wasm ./hello.wasm one two
```

## Run from the desktop UI

Select a session, open/interact with its Beacon tab, then type:

```text
wasm ./wasm_script/hello.wasm one two
```

The UI backend reads the local `.wasm` file from the operator machine and sends
the base64 module bytes as a task argument.

## CNA-like command manifests

The desktop UI can load a local manifest JSON file. The manifest maps a
friendly Beacon command name to one or more `.wasm` files. A common layout is:

```text
wasm_script/
  hello.json
  hello.wasm
```

Example:

```json
{
  "name": "hello-wasm",
  "version": "0.1.0",
  "description": "Benign hello/hostname WASM module for Rangoon labs",
  "commands": [
    {
      "name": "hello",
      "usage": "hello [args...]",
      "description": "Print a hello message, agent hostname, OS/arch, and optional args",
      "wasm": "hello.wasm"
    }
  ]
}
```

Relative `wasm` paths are resolved relative to the manifest file.

UI workflow:

```text
Modules -> Script Manager -> Load
./wasm_script/hello.json
```

Then in the Beacon terminal:

```text
beacon> help
beacon> help hello
beacon> hello one two
```

This is the WASM equivalent of loading a client-side command mapping. It is not
a CNA interpreter and it does not support native `.o` execution.

## Sandbox limits

The agent-side WASM runner intentionally uses a narrow WASI configuration:

- no filesystem preopens
- no network host imports
- no inherited process environment
- empty stdin
- 8 MiB module size limit
- 16 MiB WASM linear memory limit
- 1 MiB captured stdout/stderr limit
- 10 second timeout

The agent exposes only these metadata values as environment variables:

| Variable | Meaning |
|---|---|
| `RANGOON_HOSTNAME` | agent hostname |
| `RANGOON_USERNAME` | agent username |
| `RANGOON_UID` | user ID |
| `RANGOON_GID` | group ID |
| `RANGOON_OS` | runtime OS |
| `RANGOON_ARCH` | runtime architecture |
| `RANGOON_PID` | agent process ID |
| `RANGOON_CWD` | agent working directory |
| `RANGOON_GO_VERSION` | agent Go runtime version |

## Module ABI

Use command-style WASI modules that export `_start`.

The easiest path for Go modules:

```sh
GOOS=wasip1 GOARCH=wasm go build -o module.wasm ./path/to/module
```

The module should write results to stdout/stderr. Rangoon captures the output
and returns it as the task result.

## Design boundary

This feature is the safe external module mechanism for Rangoon. It is designed
for benign lab modules and avoids native in-memory loading behavior.
