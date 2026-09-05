# Rangoon BOF SDK

This folder is intentionally simple.

```text
bof/
  README.md
  macos/
    rangoon_bof.h
    sample.c
    sample.json
    sample.o
  linux/
    rangoon_bof.h
    sample.c
    sample.json
    sample.o
```

Use `macos/` when the Beacon is running on macOS.
Use `linux/` when the Beacon is running on Linux.

## Write A BOF

Create a C file that includes the SDK header:

```c
#include "rangoon_bof.h"

RANGOON_BOF_ENTRY
{
    BOF_PRINT("hello from my BOF");

    if (BOF_HAS_ARGS()) {
        BOF_PRINT(BOF_ARG_STRING());
    }

    RANGOON_BOF_RETURN();
}
```

The entry point is:

```c
long go(const unsigned char *args, unsigned long args_len)
```

The text you type after the BOF command is passed in `args`.
Use `BOF_ARG_STRING()` to read it as a C string.

## Compile For macOS

From the `bof/` folder:

```bash
clang -c -O1 -fno-pic -fno-stack-protector \
  -I macos \
  -o macos/sample.o \
  macos/sample.c
```

This creates a Mach-O object:

```text
macos/sample.o
```

Use this only with a macOS Beacon.

## Compile For Linux

Use this section when you are on macOS and want to build a Linux `.o`.

For a Linux arm64 Beacon:

```bash
clang -target aarch64-linux-gnu -c -O1 -fno-pic -fno-stack-protector \
  -I linux \
  -o linux/sample.o \
  linux/sample.c
```

For a Linux amd64 Beacon:

```bash
clang -target x86_64-linux-gnu -c -O1 -fno-pic -fno-stack-protector \
  -I linux \
  -o linux/sample.o \
  linux/sample.c
```

This creates an ELF object:

```text
linux/sample.o
```

Use this only with a Linux Beacon.

Important: if you compile `linux/sample.o` for arm64, it is for Linux arm64.
If you compile it for amd64, it is for Linux amd64. Recompile it when you
change target architecture.

## Compile On Linux

Use this section when you are already on a Linux machine or Linux VM.

From the `bof/` folder:

```bash
gcc -c -O1 -fno-pic -fno-stack-protector \
  -I linux \
  -o linux/sample.o \
  linux/sample.c
```

or with clang:

```bash
clang -c -O1 -fno-pic -fno-stack-protector \
  -I linux \
  -o linux/sample.o \
  linux/sample.c
```

This builds `linux/sample.o` for the Linux machine you are currently using.
For example:

- on Linux arm64, it creates a Linux arm64 object
- on Linux amd64, it creates a Linux amd64 object

Use the object only with a Beacon running on the same architecture.

## Run Directly

From a selected Beacon terminal:

```text
beacon> bof /Users/mug33nn/Documents/Loader/Rangoon/bof/macos/sample.o hello
```

or:

```text
beacon> bof /Users/mug33nn/Documents/Loader/Rangoon/bof/linux/sample.o hello
```

## Run From The UI Script Manager

Load the JSON file that matches the Beacon OS:

```text
bof/macos/sample.json
bof/linux/sample.json
```

Then run:

```text
beacon> sample-macos-bof hello
```

or:

```text
beacon> sample-linux-bof hello
```

## Write A BOF JSON File

The JSON file tells Rangoon which command name should load which `.o` file.

Keep the JSON file in the same folder as the `.o` file:

```text
bof/macos/mytool/
  mytool.json
  whoami_plus.c
  whoami_plus.o
```

Simple one-command example:

```json
{
  "name": "mytool",
  "version": "0.1.0",
  "description": "My macOS BOF tools",
  "commands": [
    {
      "name": "whoami-plus",
      "usage": "whoami-plus [args]",
      "description": "Run whoami_plus.o",
      "bof": "whoami_plus.o"
    }
  ]
}
```

Then load it in the UI:

```text
Modules -> Script Manager -> Load
bof/macos/mytool/mytool.json
```

After loading, run it from a matching Beacon terminal:

```text
beacon> whoami-plus
beacon> whoami-plus hello
```

Multi-command example:

```json
{
  "name": "host-tools",
  "version": "0.1.0",
  "description": "Small host inventory BOFs",
  "commands": [
    {
      "name": "host-sysinfo",
      "usage": "host-sysinfo",
      "description": "Collect basic host information",
      "bof": "sysinfo.o"
    },
    {
      "name": "host-processes",
      "usage": "host-processes",
      "description": "List running processes",
      "bof": "processes.o"
    }
  ]
}
```

JSON fields:

| Field | Required | Meaning |
|---|---:|---|
| `name` | yes | Module/package name shown in the Scripts table. |
| `version` | yes | Module version shown in the Scripts table. |
| `description` | yes | Short module description. |
| `commands` | yes | List of BOF commands to register. |
| `commands[].name` | yes | Command typed in the Beacon terminal. |
| `commands[].usage` | yes | Help text for command usage. |
| `commands[].description` | yes | Help text for what the command does. |
| `commands[].bof` | yes | Object file path, usually relative to the JSON file. |

Important rules:

- Use unique command names.
- Keep command names simple, for example `ranbelt-sysinfo`.
- The `.o` path can be relative to the JSON file.
- Load macOS BOF JSON only for macOS sessions.
- Load Linux BOF JSON only for Linux sessions.
- Recompile the `.o` after changing the `.c` file.
- Reload the JSON in the UI after changing command names, usage, or descriptions.

## SDK Helpers

Use these first:

| Helper | Meaning |
|---|---|
| `RANGOON_BOF_ENTRY` | Defines the `go(args,args_len)` entry point. |
| `RANGOON_BOF_RETURN()` | Returns from the BOF. |
| `BOF_PRINT(s)` | Prints one line. |
| `BOF_HAS_ARGS()` | Checks if args were provided. |
| `BOF_ARG_STRING()` | Reads args as a C string. |
| `BOF_LINE(name,size)` | Creates a small stack string builder. |
| `bof_line_str`, `bof_line_u64`, `bof_line_hex64` | Builds output without `printf`. |

There are also Beacon-style helper names:

| Helper | Meaning |
|---|---|
| `BeaconOutput(type,data,len)` | Prints output bytes. |
| `BeaconDataParse` | Parses a packed argument buffer. |
| `BeaconDataExtract` / `BeaconDataString` | Reads a packed string or byte field. |
| `BeaconDataInt` / `BeaconDataShort` / `BeaconDataByte` | Reads packed integer fields. |
| `BeaconPrintf` / `BOF_PRINTF` | Formatted output, only with `-DRANGOON_BOF_ENABLE_LIBC_PRINTF`. |

For your first BOFs, avoid `BeaconPrintf`, `printf`, `malloc`, and OS library
calls. Start with `BOF_PRINT`, `BOF_ARG_STRING`, and `BOF_LINE`.

## Common Mistakes

- macOS Beacon cannot load `linux/sample.o`.
- Linux Beacon cannot load `macos/sample.o`.
- Linux arm64 Beacon needs a Linux arm64 object.
- Linux amd64 Beacon needs a Linux amd64 object.
- The output must be an object file. Use `-c`.
- If you edit `sample.c`, compile again before loading the `.o`.
