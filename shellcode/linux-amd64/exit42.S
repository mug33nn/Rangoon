



.text
.global sc_entry
sc_entry:
    mov     $42, %edi
    mov     $60, %eax
    syscall
