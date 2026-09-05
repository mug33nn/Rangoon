// amd64 Linux test shellcode: single return instruction.
// rinject pushes the interrupted PC on the stack, so the hijacked thread
// resumes where it was — the target keeps running normally.
.text
.global sc_entry
sc_entry:
    ret
