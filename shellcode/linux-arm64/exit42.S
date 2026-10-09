


.text
.global sc_entry
sc_entry:
    mov     x0, #42
    mov     x8, #93
    svc     #0
