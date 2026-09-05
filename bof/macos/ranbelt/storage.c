#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

#include <sys/mount.h>

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Storage");
    struct statfs mounts[128];
    int n = getfsstat(mounts, sizeof(mounts), MNT_NOWAIT);
    if (n < 0) {
        rb_kv("mount list", "unavailable");
        RANGOON_BOF_RETURN();
    }

    for (int i = 0; i < n && i < 128; i++) {
        unsigned long long total = (unsigned long long)mounts[i].f_blocks * (unsigned long long)mounts[i].f_bsize;
        unsigned long long freeb = (unsigned long long)mounts[i].f_bavail * (unsigned long long)mounts[i].f_bsize;
        rb_printf("  - mount=%s", mounts[i].f_mntonname);
        rb_printf("    source=%s type=%s flags=0x%x", mounts[i].f_mntfromname, mounts[i].f_fstypename, mounts[i].f_flags);
        rb_printf("    total_bytes=%llu available_bytes=%llu", total, freeb);
    }

    rb_section("Volume Directories");
    rb_list_dir("/Volumes", "/Volumes", 40, NULL);

    RANGOON_BOF_RETURN();
}
