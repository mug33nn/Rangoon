// arm64 macOS test shellcode: single return instruction.
// Injected via rinject, the created thread's LR points at the exit(0)
// stub, so this ends the target cleanly instead of looping.
.text
.global _sc_entry
_sc_entry:
    ret
