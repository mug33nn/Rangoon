# RanUp macOS BOF Pack

RanUp is a separate macOS BOF pack for deeper process inspection and future
process-analysis research.

The first command is metadata-only. It does not inject into a process, modify a
process, or write files.

## Files

- `rangoon_bof.h` - local wrapper for the macOS Rangoon BOF SDK header.
- `ranup_common.h` - small output and argument helpers.
- `process_inspect.c` - source for `ranup-process-inspect`.
- `process_inspect.o` - compiled Mach-O BOF object.
- `injection_check.c` - source for `ranup-injection-check`.
- `injection_check.o` - compiled Mach-O BOF object.
- `ranup.json` - manifest to import into Rangoon.

## Compile

From this folder:

```sh
clang -c -O1 -fno-pic -fno-stack-protector -I . -o process_inspect.o process_inspect.c
clang -c -O1 -fno-pic -fno-stack-protector -I . -o injection_check.o injection_check.c
```

## Import

In Rangoon UI:

1. Open `Scripts`.
2. Import `bof/macos/ranup/ranup.json`.
3. Run from a macOS Beacon terminal.

## Usage

```text
ranup-process-inspect <pid>
ranup-injection-check <pid>
```

Example:

```text
ranup-process-inspect 65390
ranup-injection-check 65390
```

Current output:

`ranup-process-inspect`:

- PID, PPID, UID/GID
- command and process name
- process flags and status
- process start time
- executable path
- parent executable path
- executable file architecture/slices
- code-signing load-command and CodeDirectory metadata
- mapped library/file paths visible through `libproc`
- non-invasive injection-likelihood indicators
- command-line arguments when macOS allows access

`ranup-injection-check`:

- PID, PPID, UID/GID
- command and executable path
- agent architecture
- target executable Mach-O slices
- live process code-signing flags from `csops(CS_OPS_STATUS)`
- hardened runtime, library validation, platform binary/path, restricted policy, and `get-task-allow` indicators
- conservative assessment

`ranup-injection-check` does not call `task_for_pid`, does not write memory,
does not create threads, and does not inject.

## Planned next steps

This is intentionally not implemented yet:

1. Optional experimental `inject_*` modules.

Any future injection module should stay experimental and outside default help.
