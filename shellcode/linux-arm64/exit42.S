// arm64 Linux test shellcode: exit(42).
// Verify with: echo $? after the target dies (42).
// Linux arm64 syscall convention: number in x8, args from x0.
.text
.global sc_entry
sc_entry:
    mov     x0, #42         // status = 42
    mov     x8, #93         // __NR_exit
    svc     #0
