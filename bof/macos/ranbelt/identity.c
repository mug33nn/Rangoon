#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Current User");
    uid_t uid = getuid();
    uid_t euid = geteuid();
    gid_t gid = getgid();
    rb_kv_int("uid", uid);
    rb_kv_int("euid", euid);
    rb_kv_int("gid", gid);

    struct passwd *pw = getpwuid(uid);
    if (pw) {
        rb_kv("username", pw->pw_name);
        rb_kv("home", pw->pw_dir);
        rb_kv("shell", pw->pw_shell);
    }

    int ng = getgroups(0, NULL);
    if (ng > 0 && ng < 128) {
        gid_t groups[128];
        ng = getgroups(ng, groups);
        rb_section("Current User Groups");
        for (int i = 0; i < ng; i++) {
            struct group *gr = getgrgid(groups[i]);
            rb_printf("  - %ld %s", (long)groups[i], gr ? gr->gr_name : "-");
        }
    }

    rb_section("Local Users");
    setpwent();
    int count = 0;
    while ((pw = getpwent()) != NULL) {
        rb_printf("  - %-24s uid=%ld gid=%ld home=%s shell=%s",
                  pw->pw_name, (long)pw->pw_uid, (long)pw->pw_gid, pw->pw_dir, pw->pw_shell);
        if (++count >= RANBELT_MAX_ITEMS) {
            rb_printf("  ... capped at %d users", RANBELT_MAX_ITEMS);
            break;
        }
    }
    endpwent();

    rb_section("Admin Group");
    struct group *admin = getgrnam("admin");
    if (admin && admin->gr_mem) {
        for (char **m = admin->gr_mem; *m; m++) rb_printf("  - %s", *m);
    } else {
        rb_printf("  - admin group unavailable");
    }

    RANGOON_BOF_RETURN();
}
