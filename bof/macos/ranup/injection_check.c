#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranup_common.h"

#include <fcntl.h>
#include <libproc.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <sys/types.h>
#include <unistd.h>

#define RU_MH_MAGIC_64 0xfeedfacfU
#define RU_MH_CIGAM_64 0xcffaedfeU

#define RU_CS_OPS_STATUS 0U
#define RU_CS_VALID 0x00000001U
#define RU_CS_ADHOC 0x00000002U
#define RU_CS_GET_TASK_ALLOW 0x00000004U
#define RU_CS_HARD 0x00000100U
#define RU_CS_KILL 0x00000200U
#define RU_CS_RESTRICT 0x00000800U
#define RU_CS_ENFORCEMENT 0x00001000U
#define RU_CS_REQUIRE_LV 0x00002000U
#define RU_CS_ENTITLEMENTS_VALIDATED 0x00004000U
#define RU_CS_RUNTIME 0x00010000U
#define RU_CS_LINKER_SIGNED 0x00020000U
#define RU_CS_PLATFORM_BINARY 0x04000000U
#define RU_CS_PLATFORM_PATH 0x08000000U
#define RU_CS_DEBUGGED 0x10000000U
#define RU_CS_SIGNED 0x20000000U

extern int csops(pid_t pid, unsigned int ops, void *useraddr, size_t usersize);

static uint32_t ru_read_u32_le(const unsigned char *p) {
    return ((uint32_t)p[0]) |
           ((uint32_t)p[1] << 8) |
           ((uint32_t)p[2] << 16) |
           ((uint32_t)p[3] << 24);
}

static uint32_t ru_read_u32_be(const unsigned char *p) {
    return ((uint32_t)p[0] << 24) |
           ((uint32_t)p[1] << 16) |
           ((uint32_t)p[2] << 8) |
           ((uint32_t)p[3]);
}

static const char *ru_cpu_name(uint32_t cpu) {
    switch (cpu) {
    case 0x01000007:
        return "x86_64";
    case 0x00000007:
        return "i386";
    case 0x0100000c:
        return "arm64";
    case 0x0200000c:
        return "arm64e";
    case 0x0000000c:
        return "arm";
    default:
        return "unknown";
    }
}

static int ru_has_prefix(const char *s, const char *prefix) {
    if (!s || !prefix) return 0;
    while (*prefix) {
        if (*s++ != *prefix++) return 0;
    }
    return 1;
}

static int ru_get_process_path(pid_t pid, char *path, size_t path_len) {
    if (!path || path_len == 0) return 0;
    path[0] = 0;
    return proc_pidpath(pid, path, (uint32_t)path_len) > 0;
}

static void ru_print_executable_arch(const char *path) {
    unsigned char hdr[512];
    ru_section("Architecture");

#if defined(__arm64__) || defined(__aarch64__)
    ru_kv("agent architecture", "arm64");
#elif defined(__x86_64__)
    ru_kv("agent architecture", "x86_64");
#else
    ru_kv("agent architecture", "unknown");
#endif

    if (!path || !path[0]) {
        ru_kv("target executable slices", "unavailable");
        return;
    }

    int fd = open(path, O_RDONLY);
    if (fd < 0) {
        ru_kv("target executable slices", "unavailable: open failed");
        return;
    }
    ssize_t n = read(fd, hdr, sizeof(hdr));
    close(fd);
    if (n < 8) {
        ru_kv("target executable slices", "unavailable: short read");
        return;
    }

    if (hdr[0] == 0xcf && hdr[1] == 0xfa && hdr[2] == 0xed && hdr[3] == 0xfe) {
        uint32_t cpu = ru_read_u32_le(hdr + 4);
        ru_printf("target executable slices   %s", ru_cpu_name(cpu));
        return;
    }
    if (hdr[0] == 0xfe && hdr[1] == 0xed && hdr[2] == 0xfa && hdr[3] == 0xcf) {
        uint32_t cpu = ru_read_u32_be(hdr + 4);
        ru_printf("target executable slices   %s", ru_cpu_name(cpu));
        return;
    }
    if ((hdr[0] == 0xca && hdr[1] == 0xfe && hdr[2] == 0xba && hdr[3] == 0xbe) ||
        (hdr[0] == 0xca && hdr[1] == 0xfe && hdr[2] == 0xba && hdr[3] == 0xbf)) {
        int is_fat64 = hdr[3] == 0xbf;
        uint32_t count = ru_read_u32_be(hdr + 4);
        uint32_t stride = is_fat64 ? 32 : 20;
        if (count > 8) count = 8;
        for (uint32_t i = 0; i < count; i++) {
            uint32_t off = 8 + i * stride;
            if (off + 8 > (uint32_t)n) break;
            uint32_t cpu = ru_read_u32_be(hdr + off);
            uint32_t subtype = ru_read_u32_be(hdr + off + 4);
            ru_printf("  - %s subtype=0x%x", ru_cpu_name(cpu), subtype);
        }
        return;
    }

    ru_kv("target executable slices", "unavailable: not Mach-O");
}

static void ru_print_cs_flag(const char *label, uint32_t flags, uint32_t bit) {
    ru_kv(label, (flags & bit) ? "yes" : "no");
}

static int ru_get_cs_status(pid_t pid, uint32_t *flags) {
    if (!flags) return 0;
    *flags = 0;
    return csops(pid, RU_CS_OPS_STATUS, flags, sizeof(*flags)) == 0;
}

static void ru_print_code_signing(pid_t pid, uint32_t *flags_out, int *known_out) {
    uint32_t flags = 0;
    int known = ru_get_cs_status(pid, &flags);
    if (flags_out) *flags_out = flags;
    if (known_out) *known_out = known;

    ru_section("Live Code-Signing Status");
    if (!known) {
        ru_kv("csops status", "unavailable");
        return;
    }
    ru_kv_hex("cs flags", flags);
    ru_print_cs_flag("valid", flags, RU_CS_VALID);
    ru_print_cs_flag("signed", flags, RU_CS_SIGNED);
    ru_print_cs_flag("ad-hoc", flags, RU_CS_ADHOC);
    ru_print_cs_flag("get-task-allow", flags, RU_CS_GET_TASK_ALLOW);
    ru_print_cs_flag("hardened runtime", flags, RU_CS_RUNTIME);
    ru_print_cs_flag("library validation", flags, RU_CS_REQUIRE_LV);
    ru_print_cs_flag("restrict", flags, RU_CS_RESTRICT);
    ru_print_cs_flag("enforcement", flags, RU_CS_ENFORCEMENT);
    ru_print_cs_flag("hard", flags, RU_CS_HARD);
    ru_print_cs_flag("kill on invalid", flags, RU_CS_KILL);
    ru_print_cs_flag("platform binary", flags, RU_CS_PLATFORM_BINARY);
    ru_print_cs_flag("platform path", flags, RU_CS_PLATFORM_PATH);
    ru_print_cs_flag("entitlements validated", flags, RU_CS_ENTITLEMENTS_VALIDATED);
    ru_print_cs_flag("debugged", flags, RU_CS_DEBUGGED);
    ru_print_cs_flag("linker signed", flags, RU_CS_LINKER_SIGNED);
}

static void ru_print_assessment(const struct proc_bsdinfo *info, const char *path, uint32_t cs_flags, int cs_known) {
    uid_t self_uid = getuid();
    uid_t self_euid = geteuid();
    int same_uid = info && (uid_t)info->pbi_uid == self_uid;
    int root_operator = self_euid == 0;
    int protected_path = ru_has_prefix(path, "/System/") ||
                         ru_has_prefix(path, "/usr/libexec/") ||
                         ru_has_prefix(path, "/bin/") ||
                         ru_has_prefix(path, "/sbin/") ||
                         ru_has_prefix(path, "/usr/bin/") ||
                         ru_has_prefix(path, "/usr/sbin/");
    int hardened = cs_known && (cs_flags & RU_CS_RUNTIME);
    int lv = cs_known && (cs_flags & RU_CS_REQUIRE_LV);
    int restricted = cs_known && (cs_flags & RU_CS_RESTRICT);
    int platform = cs_known && ((cs_flags & RU_CS_PLATFORM_BINARY) || (cs_flags & RU_CS_PLATFORM_PATH));
    int get_task_allow = cs_known && (cs_flags & RU_CS_GET_TASK_ALLOW);

    ru_section("Injection Likelihood Assessment");
    ru_kv("action", "no injection attempted");
    ru_kv("same uid", same_uid ? "yes" : "no");
    ru_kv("operator euid root", root_operator ? "yes" : "no");
    ru_kv("protected/system path", protected_path ? "likely" : "no");
    ru_kv("platform binary", platform ? "yes" : (cs_known ? "no" : "unknown"));
    ru_kv("hardened runtime", hardened ? "yes" : (cs_known ? "no" : "unknown"));
    ru_kv("library validation", lv ? "yes" : (cs_known ? "no" : "unknown"));
    ru_kv("restricted dyld policy", restricted ? "yes" : (cs_known ? "no" : "unknown"));
    ru_kv("get-task-allow", get_task_allow ? "yes" : (cs_known ? "no" : "unknown"));

    if (!same_uid && !root_operator) {
        ru_kv("assessment", "low: different uid and operator is not root");
    } else if (platform || protected_path) {
        ru_kv("assessment", "low: Apple/system protection likely applies");
    } else if (hardened || lv || restricted) {
        ru_kv("assessment", "low: hardened runtime/library validation/restricted policy likely applies");
    } else if (get_task_allow && (same_uid || root_operator)) {
        ru_kv("assessment", "less restricted: debug entitlement visible, still not verified");
    } else if (same_uid || root_operator) {
        ru_kv("assessment", "possible only in weakly protected cases, not verified");
    } else {
        ru_kv("assessment", "unknown");
    }
}

RANGOON_BOF_ENTRY {
    (void)args_len;

    int ok = 0;
    long pid_long = ru_parse_long((const char *)args, &ok);
    if (!ok || pid_long <= 0 || pid_long > 999999) {
        BOF_PRINT("usage: ranup-injection-check <pid>");
        RANGOON_BOF_RETURN();
    }

    pid_t pid = (pid_t)pid_long;
    struct proc_bsdinfo info;
    memset(&info, 0, sizeof(info));
    int got = proc_pidinfo(pid, PROC_PIDTBSDINFO, 0, &info, sizeof(info));

    ru_section("Injection Check");
    ru_kv_long("PID", pid);
    if (got != sizeof(info)) {
        ru_kv("status", "unavailable: proc_pidinfo failed");
        ru_kv("action", "no injection attempted");
        RANGOON_BOF_RETURN();
    }

    char path[PROC_PIDPATHINFO_MAXSIZE];
    if (!ru_get_process_path(pid, path, sizeof(path))) {
        path[0] = 0;
    }

    ru_kv_long("PPID", info.pbi_ppid);
    ru_kv_long("UID", info.pbi_uid);
    ru_kv_long("GID", info.pbi_gid);
    ru_kv("Command", info.pbi_comm);
    ru_kv("Executable path", path[0] ? path : "unavailable");

    ru_print_executable_arch(path);

    uint32_t cs_flags = 0;
    int cs_known = 0;
    ru_print_code_signing(pid, &cs_flags, &cs_known);
    ru_print_assessment(&info, path, cs_flags, cs_known);

    RANGOON_BOF_RETURN();
}
