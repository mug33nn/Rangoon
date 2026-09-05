#include "ranpeas_common.h"

struct rb_utsname {
    char sysname[65];
    char nodename[65];
    char release[65];
    char version[65];
    char machine[65];
    char domainname[65];
};

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("System Information");
    struct rb_utsname uts;
    long ok = rb_syscall3(RB_SYS_uname, (long)&uts, 0, 0);
    if (ok == 0) {
        rb_kv("sysname", uts.sysname);
        rb_kv("nodename", uts.nodename);
        rb_kv("release", uts.release);
        rb_kv("version", uts.version);
        rb_kv("machine", uts.machine);
        rb_kv("domainname", uts.domainname);
    } else {
        rb_kv("uname", "unavailable");
    }
    rb_readlink_path("cwd", "/proc/self/cwd");
    rb_preview_file("OS Release", "/etc/os-release", 20, 4096);
    rb_preview_file("Uptime", "/proc/uptime", 3, 256);
    rb_preview_file("Memory", "/proc/meminfo", 16, 4096);
    rb_preview_file("CPU", "/proc/cpuinfo", 24, 4096);

    RANGOON_BOF_RETURN();
}
