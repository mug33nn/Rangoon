#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Filesystem Context");
    rb_readlink_path("cwd", "/proc/self/cwd");
    rb_readlink_path("exe", "/proc/self/exe");
    rb_path("/tmp", "/tmp");
    rb_path("/var/tmp", "/var/tmp");
    rb_path("/dev/shm", "/dev/shm");
    rb_path("/home", "/home");
    rb_path("/mnt", "/mnt");
    rb_path("/media", "/media");
    rb_path("/opt", "/opt");

    rb_preview_file("Mounts", "/proc/mounts", 120, 8191);
    rb_preview_file("Filesystems", "/proc/filesystems", 80, 4096);
    rb_kv("note", "does not write test files and does not scan for secrets");

    RANGOON_BOF_RETURN();
}
