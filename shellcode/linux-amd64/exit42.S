// amd64 Linux test shellcode: exit(42).
// Verify with: echo $? after the target dies (42).
// Linux amd64 syscall convention: number in rax, args from rdi.
// AT&T syntax (clang/gcc default on this target).
.text
.global sc_entry
sc_entry:
    mov     $42, %edi       // status = 42
    mov     $60, %eax       // __NR_exit
    syscall
