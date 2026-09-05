# WASM script manifests

This folder is for UI-loaded WASM command manifests.

Build the example module:

```sh
GOOS=wasip1 GOARCH=wasm go build -o wasm_script/hello.wasm ./examples/wasm/hello
```

Load the manifest in the desktop UI:

```text
Modules -> Script Manager -> Load
./wasm_script/hello.json
```

Then in a Beacon terminal:

```text
help
help hello
hello one two
```
