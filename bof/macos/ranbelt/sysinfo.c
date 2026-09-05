#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

#include <sys/sysctl.h>
#include <sys/time.h>
#include <sys/utsname.h>

static void sysctl_str(const char *name, const char *label) {
    char buf[512];
    size_t len = sizeof(buf);
    if (sysctlbyname(name, buf, &len, NULL, 0) == 0) {
        buf[sizeof(buf) - 1] = 0;
        rb_kv(label, buf);
    } else {
        rb_kv(label, "unavailable");
    }
}

static void sysctl_int(const char *name, const char *label) {
    int value = 0;
    size_t len = sizeof(value);
    if (sysctlbyname(name, &value, &len, NULL, 0) == 0) rb_kv_int(label, value);
    else rb_kv(label, "unavailable");
}

static void sysctl_u64(const char *name, const char *label) {
    unsigned long long value = 0;
    size_t len = sizeof(value);
    if (sysctlbyname(name, &value, &len, NULL, 0) == 0) rb_printf("%-28s %llu", label, value);
    else rb_kv(label, "unavailable");
}

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("System Information");
    char host[256] = {0};
    if (gethostname(host, sizeof(host) - 1) == 0) rb_kv("Hostname", host);
    sysctl_str("kern.osproductversion", "macOS version");
    sysctl_str("kern.osversion", "macOS build");
    sysctl_str("kern.version", "Kernel");
    sysctl_str("hw.model", "Hardware model");
    sysctl_str("hw.machine", "Architecture");
    sysctl_int("hw.physicalcpu", "Physical CPU");
    sysctl_int("hw.logicalcpu", "Logical CPU");
    sysctl_u64("hw.memsize", "Memory bytes");
    sysctl_int("hw.optional.arm64", "ARM64 supported");
    sysctl_int("hw.optional.x86_64", "x86_64 supported");

    struct utsname uts;
    if (uname(&uts) == 0) {
        rb_printf("%-28s %s %s %s %s", "uname", uts.sysname, uts.release, uts.version, uts.machine);
    }

    struct timeval boot = {0};
    size_t boot_len = sizeof(boot);
    if (sysctlbyname("kern.boottime", &boot, &boot_len, NULL, 0) == 0 && boot.tv_sec > 0) {
        long uptime = (long)(time(NULL) - boot.tv_sec);
        rb_kv_int("Uptime seconds", uptime);
    }

    char cwd[1024];
    if (getcwd(cwd, sizeof(cwd))) rb_kv("Current directory", cwd);

    RANGOON_BOF_RETURN();
}
