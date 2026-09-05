#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Privilege Context");
    rb_kv_u64("uid", rb_getuid());
    rb_kv_u64("euid", rb_geteuid());
    rb_kv_u64("gid", rb_getgid());
    rb_kv_u64("egid", rb_getegid());

    const char *keys[] = {"Uid:", "Gid:", "Groups:", "CapInh:", "CapPrm:", "CapEff:", "CapBnd:", "CapAmb:", "NoNewPrivs:", "Seccomp:"};
    rb_print_matching_lines("Capabilities / Seccomp", "/proc/self/status", keys, 10, 24);

    rb_section("Sudo / Admin Inventory");
    rb_path("sudo binary", "/usr/bin/sudo");
    rb_path("su binary", "/bin/su");
    rb_path("sudoers", "/etc/sudoers");
    rb_list_dir("sudoers.d", "/etc/sudoers.d", 80, 0);
    rb_kv("note", "does not run sudo -l and does not brute force passwords");

    rb_section("Common SUID/Privileged Paths");
    rb_path("pkexec", "/usr/bin/pkexec");
    rb_path("passwd", "/usr/bin/passwd");
    rb_path("mount", "/usr/bin/mount");
    rb_path("umount", "/usr/bin/umount");
    rb_path("chsh", "/usr/bin/chsh");
    rb_path("chfn", "/usr/bin/chfn");

    RANGOON_BOF_RETURN();
}
