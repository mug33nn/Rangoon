# WASM implementation flow

Rangoon's script-module flow is modeled after a client-side command mapping
workflow, but the execution backend is sandboxed WASI/WASM, not native object
loading.

## High-level flow

```text
Operator UI
  -> loads wasm_script/hello.json
  -> registers command "hello"
  -> operator types: hello one two
  -> UI maps hello -> wasm_script/hello.wasm
  -> UI backend reads hello.wasm
  -> server queues task: cmd=wasm, args=[base64(wasm), "one", "two"]
  -> implant receives task
  -> implant decodes WASM bytes
  -> implant starts wazero WASI sandbox
  -> module runs _start
  -> stdout/stderr captured
  -> result returns to server/UI
```

## 1. Script manifest

Example:

```text
wasm_script/
  hello.json
  hello.wasm
```

Manifest:

```json
{
  "name": "hello-wasm",
  "version": "0.1.0",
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

The important mapping is:

```text
hello -> hello.wasm
```

Relative `wasm` paths are resolved from the JSON file's folder.

## 2. UI load flow

Implemented in:

```text
rangoon-ui/app.go
```

Backend method:

```go
LoadWASMManifest(path string)
```

It:

```text
reads hello.json
parses JSON
normalizes command names
resolves relative wasm paths
returns command records to the frontend
```

The frontend stores loaded commands in browser local storage. After loading,
one command record looks like:

```text
command: hello
module: hello-wasm
path: /absolute/path/to/wasm_script/hello.wasm
description: Print a hello message...
```

## 3. Help flow

When the operator types:

```text
help
```

The UI appends loaded script commands to normal help.

When the operator types:

```text
help hello
```

The UI checks loaded script commands first:

```text
findWASMCommand("hello")
```

Then prints manifest help:

```text
Script command: hello
usage: hello [args...]
module: hello-wasm 0.1.0
path: /.../wasm_script/hello.wasm
what: Print a hello message...
```

This is UI-side command help, similar in concept to a client-side script system.

## 4. Command execution flow

When the operator types:

```text
hello one two
```

The frontend:

```text
parses command line
finds loaded command "hello"
maps it to hello.wasm
calls QueueWASMModule(sessionID, modulePath, args)
```

Implemented in:

```text
rangoon-ui/frontend/src/main.js
rangoon-ui/app.go
```

Backend method:

```go
QueueWASMModule(sessionID, modulePath, args)
```

It:

```text
reads the local .wasm file from the operator machine
base64-encodes the module bytes
queues an implant task with cmd="wasm"
```

Task shape:

```json
{
  "cmd": "wasm",
  "args": [
    "<base64 wasm bytes>",
    "one",
    "two"
  ]
}
```

## 5. Server/task queue flow

The server does not need WASM-specific logic.

It only stores and delivers a normal task:

```text
cmd  = wasm
args = [base64(module), arg1, arg2, ...]
```

The task uses the normal lifecycle:

```text
queued -> sent -> completed / failed
```

## 6. Implant dispatch flow

Implemented in:

```text
internal/implant/tasks.go
```

Dispatcher:

```go
case "wasm":
    if len(t.Args) == 0 {
        return "", fmt.Errorf("wasm: want <module-b64> [args...]")
    }
    return runWASMModule(t.Args[0], t.Args[1:])
```

The implant receives:

```text
t.Cmd     = "wasm"
t.Args[0] = base64 wasm bytes
t.Args[1:] = operator arguments
```

Then it calls:

```go
runWASMModule(moduleB64, args)
```

## 7. Implant WASM runtime

Implemented in:

```text
internal/implant/wasm.go
```

Core steps:

```go
wasmBytes, err := base64.StdEncoding.DecodeString(moduleB64)
```

Validation:

```text
module is not empty
module size <= 8 MiB
module header has WASM magic: 00 61 73 6d
module version is 1
```

Timeout:

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
```

Runtime:

```go
rConfig := wazero.NewRuntimeConfig().
    WithCloseOnContextDone(true).
    WithMemoryLimitPages(256)
r := wazero.NewRuntimeWithConfig(ctx, rConfig)
```

Memory limit:

```text
256 WASM pages * 64 KiB = 16 MiB
```

The runner now has an internal `WASMRunOptions` type for bounded resource
controls:

```go
type WASMRunOptions struct {
    MemoryLimitMB  int
    Timeout        time.Duration
    MaxOutputBytes int
    Env            map[string]string
}
```

These options are clamped by the implant:

```text
memory: 1 MiB to 64 MiB
timeout: default 10 seconds, max 30 seconds
output: default 1 MiB, max 4 MiB
env: only extra keys starting with RANGOON_USER_
```

The public task path still uses `runWASMModule(moduleB64, args)`, which applies
the default sandboxed settings.

WASI:

```go
wasi_snapshot_preview1.MustInstantiate(ctx, r)
```

Module configuration:

```go
config := wazero.NewModuleConfig().
    WithName("").
    WithArgs("rangoon-wasm", args...).
    WithEnv("RANGOON_HOSTNAME", meta.Hostname).
    WithEnv("RANGOON_USERNAME", meta.Username).
    WithEnv("RANGOON_OS", meta.OS).
    WithEnv("RANGOON_ARCH", meta.Arch).
    WithStdout(out).
    WithStderr(out).
    WithStdin(strings.NewReader(""))
```

Execution:

```go
r.InstantiateWithConfig(ctx, wasmBytes, config)
```

For command-style WASI modules, `InstantiateWithConfig` calls `_start`.

## 8. Sandbox properties

Current sandbox:

```text
no filesystem preopens
no network host imports
no inherited environment
empty stdin
10 second timeout
16 MiB WASM memory limit
8 MiB module size limit
1 MiB stdout/stderr capture limit
```

The agent exposes only specific metadata environment variables:

```text
RANGOON_HOSTNAME
RANGOON_USERNAME
RANGOON_UID
RANGOON_GID
RANGOON_OS
RANGOON_ARCH
RANGOON_PID
RANGOON_CWD
RANGOON_GO_VERSION
```

## 9. Output flow

The WASM module writes to stdout/stderr.

The implant captures output with a bounded buffer and returns it as task data:

```go
return strings.TrimRight(out.String(), "\n"), nil
```

That becomes:

```go
protocol.Result{
    TaskID: t.ID,
    Data:   output,
}
```

The server forwards the result to the UI.

## 10. Example module

Source:

```text
examples/wasm/hello/main.go
```

Build:

```sh
GOOS=wasip1 GOARCH=wasm go build -o wasm_script/hello.wasm ./examples/wasm/hello
```

Load:

```text
Modules -> Script Manager -> Load
./wasm_script/hello.json
```

Run:

```text
hello one two
```

Expected result:

```text
hello from Rangoon WASM module
hostname: <agent-hostname>
os/arch: darwin/arm64
args: [one two]
```

## Summary

The UI manifest provides command registration and help support. The implant
only receives a normal `wasm` task and executes the supplied module inside the
WASI sandbox.

This is the safe module path for Rangoon. It is not a native `.o` loader.

## localLab merge note

`localLab` contains several WASM loader experiments. Only the safe parts were
merged:

```text
merged:
  - explicit WASM magic/version validation
  - reusable bounded run options
  - memory/timeout/output clamps
  - optional extra env limited to RANGOON_USER_* keys

not merged:
  - host filesystem imports
  - host network imports
  - host process/shell execution imports
  - inherited full environment
  - stealth loaders
  - credential/browser dumping manifests
  - native Mach-O/.o/.dylib loaders
```

The reason is architectural: Rangoon's script system should be an auditable,
sandboxed module system. `localLab` can still be used for isolated local
experiments, but the agent should not inherit those broad host capabilities.
