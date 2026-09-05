# Script import flow

This note explains how Rangoon imports a JSON script manifest and turns it into
commands that can be used from a Beacon terminal.

## Summary

The script JSON import is mainly a UI feature.

```text
JSON manifest
  -> UI backend reads and validates it
  -> UI frontend stores command mappings
  -> operator types a loaded command in the Beacon terminal
  -> UI maps command name to a local .wasm file
  -> UI backend reads the .wasm file
  -> server queues a normal wasm task
  -> agent executes the WASM module
```

The server does not import or understand the JSON manifest. The server only
sees a normal task:

```text
cmd  = wasm
args = [base64(wasm bytes), arg1, arg2, ...]
```

## Manifest format

Example:

```json
{
  "name": "hello-wasm",
  "version": "0.1.0",
  "description": "Benign hello module",
  "commands": [
    {
      "name": "hello",
      "usage": "hello [args...]",
      "description": "Print hello and agent metadata",
      "wasm": "hello.wasm"
    }
  ]
}
```

Required command fields:

```text
name    command typed by the operator
one payload field: wasm, bof, dylib, or macho
```

Payload fields:

```text
wasm    .wasm file path; terminal args are passed as WASI argv
bof     native object file path; terminal args are joined and passed to go(args,args_len)
        macOS agents expect Mach-O objects; Linux agents expect ELF ET_REL objects
dylib   Mach-O dylib file path
macho   Mach-O executable file path; terminal args are passed to the executable runner
```

Relative payload paths are resolved from the JSON manifest folder.

Optional command fields:

```text
usage
description
args
```

Unsupported by the current script importer:

```text
load_type
entry_point
capability grants such as filesystem/network/process execution
```

## UI backend

Implemented in:

```text
rangoon-ui/app.go
```

Main structs:

```go
type WASMManifest struct {
    Path        string                `json:"path"`
    Name        string                `json:"name"`
    Version     string                `json:"version,omitempty"`
    Description string                `json:"description,omitempty"`
    Commands    []WASMManifestCommand `json:"commands"`
}

type WASMManifestCommand struct {
    Name        string   `json:"name"`
    Usage       string   `json:"usage,omitempty"`
    Description string   `json:"description,omitempty"`
    WASM        string   `json:"wasm"`
    Args        []string `json:"args,omitempty"`
}
```

Main import method:

```go
LoadWASMManifest(path string)
```

It performs these steps:

```text
1. trim and absolutize the selected path
2. if the selected file is .wasm, create a one-command manifest automatically
3. if the selected file is .json, read and parse it
4. sanitize each command name
5. require each command to have a wasm path
6. resolve relative wasm paths from the JSON file's folder
7. return the normalized manifest to the frontend
```

## UI frontend

Implemented in:

```text
rangoon-ui/frontend/src/main.js
```

Important functions:

```text
loadWASMModuleFromPrompt()
loadWASMManifestPath(path)
findWASMCommand(commandName)
runWASMCommand(mod, argLine)
formatLoadedWASMCommands()
formatWASMCommandHelp(mod)
```

After loading a manifest, the UI stores one record per command:

```js
{
  id: "hello:/absolute/path/hello.wasm",
  manifestPath: "/absolute/path/hello.json",
  command: "hello",
  module: "hello-wasm",
  version: "0.1.0",
  path: "/absolute/path/hello.wasm",
  usage: "hello [args...]",
  description: "Print hello and agent metadata",
  defaultArgs: []
}
```

Loaded script commands are saved in browser local storage:

```text
localStorage["rangoon.wasmModules"]
```

That is why loaded script commands can remain visible after reopening the UI.

## Help behavior

When the operator types:

```text
help
```

The UI appends loaded script commands to the normal help output.

When the operator types:

```text
help hello
```

The UI checks loaded script commands first:

```js
findWASMCommand("hello")
```

If a match exists, the UI prints help locally. The server is not contacted.

## Command execution behavior

When the operator types:

```text
hello one two
```

The UI parses the command line and checks whether `hello` is a loaded script
command.

If yes, the UI calls:

```js
QueueWASMModule(sessionID, wasmPath, args)
```

The UI backend then reads the local `.wasm` file:

```go
module, err := os.ReadFile(modulePath)
taskArgs := append([]string{base64.StdEncoding.EncodeToString(module)}, args...)
taskID, err := client.Enqueue(sessionID, "wasm", taskArgs)
```

The queued task sent to the server is equivalent to:

```text
wasm <base64 wasm bytes> one two
```

## Server behavior

The server does not need script-specific logic.

It stores and delivers the task using the normal task queue:

```text
queued -> sent -> completed / failed
```

The server sees:

```text
task.Cmd     = wasm
task.Args[0] = base64 wasm bytes
task.Args[1:] = operator arguments
```

## Agent behavior

Implemented in:

```text
internal/implant/tasks.go
internal/implant/wasm.go
```

Task dispatcher:

```go
case "wasm":
    if len(t.Args) == 0 {
        return "", fmt.Errorf("wasm: want <module-b64> [args...]")
    }
    return runWASMModule(t.Args[0], t.Args[1:])
```

WASM runner:

```text
1. base64 decode module bytes
2. validate WASM magic/version
3. enforce module size limit
4. create wazero runtime
5. apply memory limit, timeout, and output limit
6. configure WASI
7. pass selected RANGOON_* metadata env vars
8. run module _start
9. capture stdout/stderr
10. return output as task result
```

## Update checklist

To add more JSON fields:

```text
1. update WASMManifest / WASMManifestCommand in rangoon-ui/app.go
2. update loadWASMModuleFromPrompt() and loadWASMManifestPath() in main.js
3. update formatLoadedWASMCommands() and formatWASMCommandHelp()
4. rebuild the Wails app
```

To change WASM execution behavior:

```text
1. update internal/implant/wasm.go
2. update internal/implant/wasm_test.go
3. run go test ./...
4. rebuild agents/payloads that include the implant code
```

To change how script commands become tasks:

```text
1. update QueueWASMModule() in rangoon-ui/app.go
2. update frontend call sites in main.js
3. verify the server still receives cmd="wasm"
```

## Build reminder

If you change frontend code:

```sh
cd rangoon-ui/frontend
npm run build
```

Then rebuild the desktop binary. `npm run build` alone is not enough because
Wails embeds `frontend/dist` into the Go binary.

Preferred Wails build:

```sh
cd rangoon-ui
$(go env GOPATH)/bin/wails build -m -nopackage
./build/bin/rangoon-ui
```

Fallback macOS build when the Wails CLI is not installed:

```sh
cd rangoon-ui
go build \
  -tags "desktop,production" \
  -ldflags "-s -w -extldflags '-framework UniformTypeIdentifiers'" \
  -o build/bin/rangoon-ui .

cp build/bin/rangoon-ui build/bin/rangoon-ui.app/Contents/MacOS/rangoon-ui
./build/bin/rangoon-ui
```

Do not use plain `go build`; it creates a binary without the required Wails
tags.
