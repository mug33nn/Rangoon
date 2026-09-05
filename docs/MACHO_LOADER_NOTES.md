# Mach-O memory loader — engineering notes (v0.14)

This documents the bugs found and fixed while building
`internal/implant/mach_o.go` — the in-memory loader for all three
Mach-O payload types. Every fix below was verified locally with the
test payloads in `macho_script/`.

Run the tests yourself:

```bash
cd macho_script
go run . object   # MH_OBJECT  (BOF path)
go run . exec     # MH_EXECUTE (in-memory, chained fixups)
go run . dylib    # MH_DYLIB   (dlopen + captured constructors)
```

Debug traces (relocation walk, chain walk, section layout):

```bash
RG_DBG=1 go run . object   # etc.
```

---

## Fix 1 — import name parsing (chained fixups)

**Symptom:** `chained fixups: import 0 has empty name`

`dyld_chained_import` packs `lib_ordinal:8 | weak_import:1 | name_offset:23`
into a uint32. The name offset lives in **bits 9–31**, not the low bits:

```go
// wrong:  nameOff := uint32(v & 0x7FFFFF)   // reads ordinal+weak
// right:
nameOff := v >> 9
```

## Fix 2 — segment starts layout (chained fixups)

**Symptom:** garbage page counts / missed fixups.

`dyld_chained_starts_in_segment` field offsets (from the SDK's
`fixup-chains.h` — read it, don't trust memory):

| offset | field | type |
|---|---|---|
| +0 | size | u32 |
| +4 | page_size | u16 — **raw** 0x1000/0x4000, NOT log2 |
| +6 | pointer_format | u16 |
| +8 | segment_offset | u64 |
| +16 | max_valid_pointer | u32 |
| +20 | page_count | u16 |
| +22 | page_start[] | u16 each |

Pointer formats 2 (`DYLD_CHAINED_PTR_64`, vmaddr) and 6
(`DYLD_CHAINED_PTR_64_OFFSET`, runtime offset) share the same 64-bit
entry layout; the rebase path treats the target as offset-from-image
either way.

## Fix 3 — page_start == 0 is valid

**Symptom:** fixups silently never applied; execution jumps to a raw
bind entry (`PC=0x8010...`).

Only `0xFFFF` (`DYLD_CHAINED_PTR_START_NONE`) means "no fixups on this
page". A `page_start` of **0** means the chain begins at offset 0 of the
page — treat it as a normal chain.

## Fix 4 — runtime addressing for pc-relative relocations

**Symptom:** BOF `bof_output()` printed garbage; adrp immediates were
huge/negative.

Defined symbols and section-target relocations must be stored as
**runtime addresses** (`base + image_offset`), not image offsets.
PAGE21 computes `(target_page - pc_page) >> 12` — with an offset-only
target this goes negative and produces a wild adrp. Extern-resolved
targets (dlsym / injected API) are already runtime addresses.

## Fix 5 — GOT_LOAD_PAGEOFF12 is an indirect load

**Symptom:** strings read from wrong memory (objects compiled without
`-fno-pic`).

The GOT-load pair is `adrp xN, <page>` + **`ldr xN, [xN, #imm]`** — it
loads *through* a GOT slot. Without building a GOT, rewrite the LDR into
an ADD that forms the symbol address directly (Rn/Rt/imm12 field
positions are identical between the encodings):

```go
instr = (instr & 0x3FFFFF) | 0x91000000  // LDR -> ADD
instr = (instr &^ 0xFFF000) | ((t & 0xFFF) << 10)
```

## Fix 6 — stdout capture deadlock

**Symptom:** agent hung forever after running a payload.

The capture swaps fd 1/2 onto a pipe via dup2. `read()` on the pipe
blocks until all write ends close — but the dup'd descriptors *are*
write ends. Restore the real fds **before** reading:

```c
// wrong: close(pipe_wr); read(pipe_rd);        // blocks forever
// right: dup2(saved, 1); dup2(saved_err, 2);   // release write ends
//        close(pipe_wr); read(pipe_rd);
```

---

## Known-good constraints

- Objects: compile with `clang -c` (plain `gcc -c` also works now that
  GOT-load pairs are rewritten; `-fno-pic` remains the most tested path)
- Executables: modern default linking (`-Wl,-fixup_chains`) required —
  classic LC_DYLD_INFO binaries are not handled in v1
- dylibs: temp-file `dlopen` (disk-backed) in v1; constructor output is
  captured back through the beacon
- Apple Silicon: `MAP_JIT` + `pthread_jit_write_protect_np` toggle with
  the goroutine pinned to one OS thread (the toggle is per-thread)
- arm64 only in v1 (amd64 object relocs unimplemented)

## Symbol resolution chain

Externs resolve in order: `dlsym(RTLD_DEFAULT)` → libSystem umbrella
handles (`libSystem.B.dylib`, `libsystem_c`, `libsystem_kernel`) →
static libc table. The chain exists because dyld closures only bind
symbols the host binary references — `_getppid` etc. need the explicit
handles. dlsym takes names WITHOUT the C leading underscore; the static
table is keyed WITH it — `resolve_symbol()` handles both.
