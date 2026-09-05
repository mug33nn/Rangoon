#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Current Identity");
    rb_kv_u64("uid", rb_getuid());
    rb_kv_u64("euid", rb_geteuid());
    rb_kv_u64("gid", rb_getgid());
    rb_kv_u64("egid", rb_getegid());
    rb_readlink_path("cwd", "/proc/self/cwd");

    const char *keys[] = {"Name:", "Uid:", "Gid:", "Groups:"};
    rb_print_matching_lines("Self Status Identity", "/proc/self/status", keys, 4, 12);
    rb_preview_file("Local Users (/etc/passwd)", "/etc/passwd", 80, 8191);
    rb_preview_file("Local Groups (/etc/group)", "/etc/group", 80, 8191);

    RANGOON_BOF_RETURN();
}
