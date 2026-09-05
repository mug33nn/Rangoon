# rinject — shellcode injection notes

`rinject <pid> <file | hex:<bytes>>` injects operator-supplied raw
shellcode into an existing process. Rangoon does not generate shellcode
(same as Poseidon: the operator builds it with msfvenom or custom asm —
see `shellcode/`). `rinject` reads the file **on the target**, so
`upload` it first, or pass a `hex:` literal for tiny tests.

Quiet by design: a successful injection returns no output — the console
shows only its standard `[session] task completed` footer. Any failure
returns a single self-contained `rinject: ...` error line naming the
step that refused (arch mismatch, task_for_pid, mmap, write, thread
creation). The arch check runs before anything is written to the
target, so an arch error means the target was not touched.

## macOS flow (`rinject_darwin.go`)

```text
proc_pidpath ──► parse target Mach-O ──► arch mismatch? abort
task_for_pid(pid)
mach_vm_allocate(code, RW)          shellcode + exit(0) stub appended
mach_vm_allocate(stack, 64 KiB)
mach_vm_write(code)
mach_vm_protect(code, RX)           W^X: never RWX
thread_create_running(pc=code, lr=stub, sp=stack)
```

- A **new thread** is created; the target's own threads are untouched.
- If the shellcode returns, the appended stub calls `exit(0)` so the
  thread never runs off an uninitialized LR.
- On arm64 the flip RW→RX through `mach_vm_protect` is what makes the
  pages executable (and keeps the instruction cache coherent on Apple
  Silicon).

### Target requirements (all three, verified in testing)

1. **Task port**: same-uid target or root agent. `task_for_pid` fails
   with kr=5 on platform binaries and on copies of Apple-signed
   binaries (CS_RESTRICT travels with the signature).
2. **Unsigned-page execution**: a normally-hardened macOS process will
   not execute injected RX pages. Use an ad-hoc signed dev binary with
   permissive entitlements as the sacrificial target:

   ```sh
   cat > /tmp/sac.c <<'EOF'
   int main() { for(;;) pause(); }
   EOF
   clang -o /tmp/sac /tmp/sac.c
   cat > /tmp/ent.plist <<'EOF'
   <?xml version="1.0" encoding="UTF-8"?>
   <!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
   <plist version="1.0"><dict>
     <key>com.apple.security.get-task-allow</key><true/>
     <key>com.apple.security.cs.allow-unsigned-executable-memory</key><true/>
     <key>com.apple.security.cs.disable-library-validation</key><true/>
   </dict></plist>
   EOF
   codesign -s - -f --entitlements /tmp/ent.plist /tmp/sac
   /tmp/sac & echo $?
   ```

   Note `codesign --remove-signature` is a dead end on Apple Silicon:
   arm64 requires at least an ad-hoc signature to exec at all.
3. **Architecture**: shellcode must match the target's arch (including
   Rosetta x86_64 targets, which refuse arm64 shellcode).

## Linux flow (`rinject_linux.go`)

```text
readlink /proc/pid/exe ──► parse ELF ──► arch mismatch? abort
PTRACE_ATTACH + wait
save regs (orig PC)
remoteMmap(RWX)                     syscall hijack at PC: svc/syscall + brk/int3 stub
process_vm_writev(shellcode)        ptrace word-poke fallback
prepare continuation                arm64: LR = orig PC
                                    amd64: push orig PC on stack (16-byte aligned)
set PC = shellcode, PTRACE_SETREGS
PTRACE_DETACH                       thread resumes INTO the shellcode
```

- Pure Go, no cgo. The shellcode runs on the hijacked thread's own
  stack; if it returns, the thread resumes at the interrupted PC.
- Restrictions: same-uid target or root, and `kernel.yama.ptrace_scope`
  ≤ 1 (`sudo sysctl kernel.yama.ptrace_scope=0` in the lab VM if
  needed). SECCOMP-confined targets may block ptrace entirely.
- The syscall-hijack stub in `remoteMmap` temporarily overwrites 8
  bytes at the interrupted PC and restores them after — if the target
  thread is executing from a read-only page this write fails and the
  injection aborts before any state change.

## Verification ladder (lab)

1. `ret` via hex literal — proves write + execute; target must survive.
   - macOS: thread hits the exit(0) stub, process exits 0.
   - Linux: thread resumes; process keeps running.
2. `exit42.bin` — target dies with `echo $?` == 42: proves arguments
   (registers) reach the shellcode and syscalls execute.
3. `hello.bin` (macOS) — message appears on the target's stdout: proves
   PC-relative data works inside the injected page.
4. msfvenom `exec` payload — full round trip with a real tool.

## Console wiring

- implant: `rinject` case in `internal/implant/tasks.go`
- console: arg validation in `buildTask`, help under `help agent`,
  listed in the general/module tables, same in `rangoon-ui`.

## Related commands

- `rspawn` / `rspawnto`: spawn a sacrificial process and load the full
  agent binary into it (module-stomping-style migration), separate code
  path from `rinject`.
- `ranup-injection-check` BOF (`localLab/ranup`): pre-flight inspection
  of a pid's code-signing flags and injection likelihood without
  touching it.
