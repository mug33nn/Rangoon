# Shellcode test sources

This folder contains small assembly sources used for local lab testing.

Generated `.bin` files are not committed. Build them when needed.

## Build

From the repository root:

```sh
./shellcode/build.sh shellcode/mac-arm64/ret.S
./shellcode/build.sh shellcode/mac-arm64/hello.S
./shellcode/build.sh shellcode/linux-arm64/ret.S
./shellcode/build.sh shellcode/linux-amd64/ret.S
```

The output is written beside the source file:

```text
shellcode/mac-arm64/ret.bin
shellcode/mac-arm64/hello.bin
shellcode/linux-arm64/ret.bin
shellcode/linux-amd64/ret.bin
```

## Files

| Source | Purpose |
|---|---|
| `mac-arm64/ret.S` | Return immediately. |
| `mac-arm64/exit42.S` | Exit with status 42. |
| `mac-arm64/hello.S` | Write a short test string, then exit. |
| `linux-arm64/ret.S` | Return immediately. |
| `linux-arm64/exit42.S` | Exit with status 42. |
| `linux-amd64/ret.S` | Return immediately. |
| `linux-amd64/exit42.S` | Exit with status 42. |

Use only in a controlled local lab process that you own.
