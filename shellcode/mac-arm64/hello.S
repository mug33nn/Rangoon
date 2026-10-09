


.text
.global _sc_entry
_sc_entry:
    adr     x1, msg
    mov     x2, #17
    mov     x0, #1
    mov     x16, #4
    svc     #0
    mov     x0, #0
    mov     x16, #1
    svc     #0
msg:
    .ascii "rangoon-injected\n"
