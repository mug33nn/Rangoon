#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Storage");
    rb_preview_file("Partitions", "/proc/partitions", 80, 8191);
    rb_preview_file("Mounts", "/proc/mounts", 120, 8191);
    rb_list_dir("Block Devices", "/sys/block", 80, 0);
    rb_list_dir("By UUID", "/dev/disk/by-uuid", 80, 0);
    rb_list_dir("By ID", "/dev/disk/by-id", 80, 0);

    RANGOON_BOF_RETURN();
}
