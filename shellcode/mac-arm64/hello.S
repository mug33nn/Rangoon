// arm64 macOS test shellcode: write(1, "rangoon-injected\n") then exit(0).
// Output goes to the TARGET process stdout — run the target in a visible
// terminal to see the message.
.text
.global _sc_entry
_sc_entry:
    adr     x1, msg         // x1 = buffer (PC-relative)
    mov     x2, #17         // x2 = length
    mov     x0, #1          // x0 = stdout
    mov     x16, #4         // SYS_write
    svc     #0
    mov     x0, #0          // status = 0
    mov     x16, #1         // SYS_exit
    svc     #0
msg:
    .ascii "rangoon-injected\n"
