


.text
.global _sc_entry
_sc_entry:
    mov     x0, #42
    mov     x16, #1
    svc     #0
