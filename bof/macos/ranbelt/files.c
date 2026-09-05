#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

#include <sys/mount.h>

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Files & Permissions");
    char cwd[1024];
    if (getcwd(cwd, sizeof(cwd))) rb_kv("Current directory", cwd);
    rb_path("Home", rb_home());
    rb_path("/tmp", "/tmp");
    rb_path("/private/tmp", "/private/tmp");
    rb_path("/Users/Shared", "/Users/Shared");
    rb_path("/Volumes", "/Volumes");

    rb_section("Writable Location Checks");
    rb_printf("%-28s %s", "/tmp writable", rb_yesno(access("/tmp", W_OK) == 0));
    rb_printf("%-28s %s", "/private/tmp writable", rb_yesno(access("/private/tmp", W_OK) == 0));
    rb_printf("%-28s %s", "home writable", rb_yesno(access(rb_home(), W_OK) == 0));

    rb_section("Mounted Volumes");
    struct statfs mounts[128];
    int n = getfsstat(mounts, sizeof(mounts), MNT_NOWAIT);
    if (n < 0) {
        rb_kv("mount list", "unavailable");
    } else {
        for (int i = 0; i < n && i < 128; i++) {
            rb_printf("  - %-20s on %-32s type=%s flags=0x%x",
                      mounts[i].f_mntfromname, mounts[i].f_mntonname, mounts[i].f_fstypename, mounts[i].f_flags);
        }
    }

    RANGOON_BOF_RETURN();
}
