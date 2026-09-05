// arm64 macOS test shellcode: exit(42).
// Verify from the shell that spawned the target: echo $? prints 42.
// macOS arm64 syscall convention: number in x16, args from x0.
.text
.global _sc_entry
_sc_entry:
    mov     x0, #42         // status = 42
    mov     x16, #1         // SYS_exit
    svc     #0
