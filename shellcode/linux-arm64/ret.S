// arm64 Linux test shellcode: single return instruction.
// rinject sets LR to the interrupted PC, so the hijacked thread resumes
// where it was — the target keeps running normally.
.text
.global sc_entry
sc_entry:
    ret
