#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranup_common.h"

#include <errno.h>
#include <fcntl.h>
#include <libproc.h>
#include <stdint.h>
#include <stdlib.h>
#include <sys/sysctl.h>
#include <sys/time.h>
#include <sys/types.h>
#include <time.h>
#include <unistd.h>

#define RU_MH_MAGIC_64 0xfeedfacfU
#define RU_MH_CIGAM_64 0xcffaedfeU
#define RU_FAT_MAGIC 0xcafebabeU
#define RU_FAT_MAGIC_64 0xcafebabfU
#define RU_LC_CODE_SIGNATURE 0x1dU
#define RU_CSMAGIC_EMBEDDED_SIGNATURE 0xfade0cc0U
#define RU_CSMAGIC_CODEDIRECTORY 0xfade0c02U
#define RU_CSSLOT_CODEDIRECTORY 0U
#define RU_CSSLOT_ENTITLEMENTS 5U
#define RU_CS_ADHOC 0x00000002U
#define RU_CS_HARD 0x00000100U
#define RU_CS_KILL 0x00000200U
#define RU_CS_RESTRICT 0x00000800U
#define RU_CS_ENFORCEMENT 0x00001000U
#define RU_CS_REQUIRE_LV 0x00002000U
#define RU_CS_RUNTIME 0x00010000U
#define RU_CS_LINKER_SIGNED 0x00020000U

typedef struct {
    int saw_signature_load_command;
    int saw_code_directory;
    int saw_entitlements;
    uint32_t flags;
    char identifier[256];
} ru_codesign_info;

static void print_process_path(const char *label, pid_t pid) {
    char path[PROC_PIDPATHINFO_MAXSIZE];
    path[0] = 0;
    if (proc_pidpath(pid, path, sizeof(path)) > 0) {
        ru_kv(label, path);
    } else {
        ru_kv(label, "unavailable");
    }
}

static uint32_t read_u32_le(const unsigned char *p) {
    return ((uint32_t)p[0]) |
           ((uint32_t)p[1] << 8) |
           ((uint32_t)p[2] << 16) |
           ((uint32_t)p[3] << 24);
}

static uint32_t read_u32_be(const unsigned char *p) {
    return ((uint32_t)p[0] << 24) |
           ((uint32_t)p[1] << 16) |
           ((uint32_t)p[2] << 8) |
           ((uint32_t)p[3]);
}

static uint64_t read_u64_be(const unsigned char *p) {
    return ((uint64_t)read_u32_be(p) << 32) | (uint64_t)read_u32_be(p + 4);
}

static int read_at(int fd, uint64_t off, void *buf, size_t len) {
    ssize_t n = pread(fd, buf, len, (off_t)off);
    return n == (ssize_t)len;
}

static const char *cpu_type_name(uint32_t cpu) {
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

static int get_process_path(pid_t pid, char *path, size_t path_len) {
    if (!path || path_len == 0) return 0;
    path[0] = 0;
    return proc_pidpath(pid, path, (uint32_t)path_len) > 0;
}

static void print_executable_architectures(const char *path) {
    unsigned char hdr[4096];
    ru_section("Executable File Architecture");
    if (!path || !path[0] || path[0] == '-') {
        ru_kv("architecture", "unavailable");
        return;
    }

    int fd = open(path, O_RDONLY);
    if (fd < 0) {
        ru_kv("architecture", "unavailable: open failed");
        return;
    }
    ssize_t n = read(fd, hdr, sizeof(hdr));
    close(fd);
    if (n < 8) {
        ru_kv("architecture", "unavailable: short read");
        return;
    }

    if (hdr[0] == 0xcf && hdr[1] == 0xfa && hdr[2] == 0xed && hdr[3] == 0xfe) {
        uint32_t cpu = read_u32_le(hdr + 4);
        ru_printf("  - %s cpu=0x%x", cpu_type_name(cpu), cpu);
        return;
    }
    if (hdr[0] == 0xfe && hdr[1] == 0xed && hdr[2] == 0xfa && hdr[3] == 0xcf) {
        uint32_t cpu = read_u32_be(hdr + 4);
        ru_printf("  - %s cpu=0x%x", cpu_type_name(cpu), cpu);
        return;
    }
    if ((hdr[0] == 0xca && hdr[1] == 0xfe && hdr[2] == 0xba && hdr[3] == 0xbe) ||
        (hdr[0] == 0xca && hdr[1] == 0xfe && hdr[2] == 0xba && hdr[3] == 0xbf)) {
        int is_fat64 = hdr[3] == 0xbf;
        uint32_t count = read_u32_be(hdr + 4);
        uint32_t stride = is_fat64 ? 32 : 20;
        if (count > 16) count = 16;
        for (uint32_t i = 0; i < count; i++) {
            uint32_t off = 8 + i * stride;
            if (off + 8 > (uint32_t)n) break;
            uint32_t cpu = read_u32_be(hdr + off);
            uint32_t subtype = read_u32_be(hdr + off + 4);
            ru_printf("  - %s cpu=0x%x subtype=0x%x", cpu_type_name(cpu), cpu, subtype);
        }
        return;
    }

    ru_kv("architecture", "unavailable: not a Mach-O executable");
}

static int find_code_signature_command(int fd, uint64_t slice_off, uint64_t *sig_off, uint32_t *sig_size) {
    unsigned char hdr[32];
    if (!read_at(fd, slice_off, hdr, sizeof(hdr))) return 0;

    uint32_t magic_le = read_u32_le(hdr);
    uint32_t magic_be = read_u32_be(hdr);
    int swap = 0;
    if (magic_le == RU_MH_MAGIC_64) {
        swap = 0;
    } else if (magic_be == RU_MH_MAGIC_64 || magic_le == RU_MH_CIGAM_64) {
        swap = 1;
    } else {
        return 0;
    }

    uint32_t ncmds = swap ? read_u32_be(hdr + 16) : read_u32_le(hdr + 16);
    uint32_t sizeofcmds = swap ? read_u32_be(hdr + 20) : read_u32_le(hdr + 20);
    if (ncmds > 512 || sizeofcmds == 0 || sizeofcmds > 1024 * 1024) return 0;

    unsigned char *cmds = (unsigned char *)malloc(sizeofcmds);
    if (!cmds) return 0;
    if (!read_at(fd, slice_off + 32, cmds, sizeofcmds)) {
        free(cmds);
        return 0;
    }

    uint32_t pos = 0;
    int found = 0;
    for (uint32_t i = 0; i < ncmds && pos + 8 <= sizeofcmds; i++) {
        uint32_t cmd = swap ? read_u32_be(cmds + pos) : read_u32_le(cmds + pos);
        uint32_t cmdsize = swap ? read_u32_be(cmds + pos + 4) : read_u32_le(cmds + pos + 4);
        if (cmdsize < 8 || pos + cmdsize > sizeofcmds) break;
        if (cmd == RU_LC_CODE_SIGNATURE && cmdsize >= 16) {
            uint32_t dataoff = swap ? read_u32_be(cmds + pos + 8) : read_u32_le(cmds + pos + 8);
            uint32_t datasize = swap ? read_u32_be(cmds + pos + 12) : read_u32_le(cmds + pos + 12);
            *sig_off = slice_off + dataoff;
            *sig_size = datasize;
            found = 1;
            break;
        }
        pos += cmdsize;
    }
    free(cmds);
    return found;
}

static void parse_code_signature_blob(int fd, uint64_t sig_off, uint32_t sig_size, ru_codesign_info *out) {
    if (!out || sig_size < 12 || sig_size > 8 * 1024 * 1024) return;
    unsigned char head[12];
    if (!read_at(fd, sig_off, head, sizeof(head))) return;
    uint32_t magic = read_u32_be(head);
    uint32_t length = read_u32_be(head + 4);
    uint32_t count = read_u32_be(head + 8);
    if (magic != RU_CSMAGIC_EMBEDDED_SIGNATURE || length < 12 || length > sig_size || count > 64) return;

    unsigned char indexes[64 * 8];
    if (!read_at(fd, sig_off + 12, indexes, count * 8)) return;

    uint32_t code_dir_off = 0;
    for (uint32_t i = 0; i < count; i++) {
        uint32_t typ = read_u32_be(indexes + i * 8);
        uint32_t off = read_u32_be(indexes + i * 8 + 4);
        if (typ == RU_CSSLOT_ENTITLEMENTS && off < length) out->saw_entitlements = 1;
        if (typ == RU_CSSLOT_CODEDIRECTORY && off < length) code_dir_off = off;
    }
    if (!code_dir_off) return;

    unsigned char cd[256];
    uint32_t cd_read = sizeof(cd);
    if (code_dir_off + cd_read > length) cd_read = length - code_dir_off;
    if (cd_read < 44) return;
    if (!read_at(fd, sig_off + code_dir_off, cd, cd_read)) return;
    if (read_u32_be(cd) != RU_CSMAGIC_CODEDIRECTORY) return;

    uint32_t cd_len = read_u32_be(cd + 4);
    uint32_t flags = read_u32_be(cd + 12);
    uint32_t ident_off = read_u32_be(cd + 20);
    out->saw_code_directory = 1;
    out->flags = flags;

    if (ident_off > 0 && ident_off < cd_len && ident_off < cd_read) {
        size_t max = cd_read - ident_off;
        if (max > sizeof(out->identifier) - 1) max = sizeof(out->identifier) - 1;
        strncpy(out->identifier, (const char *)(cd + ident_off), max);
        out->identifier[sizeof(out->identifier) - 1] = 0;
    }
}

static void print_codesign_flags(uint32_t flags) {
    ru_kv_hex("CodeDirectory flags", flags);
    ru_kv("ad-hoc", (flags & RU_CS_ADHOC) ? "yes" : "no");
    ru_kv("hardened runtime", (flags & RU_CS_RUNTIME) ? "yes" : "no");
    ru_kv("library validation", (flags & RU_CS_REQUIRE_LV) ? "yes" : "no");
    ru_kv("restrict", (flags & RU_CS_RESTRICT) ? "yes" : "no");
    ru_kv("kill on invalid", (flags & RU_CS_KILL) ? "yes" : "no");
    ru_kv("enforcement", (flags & RU_CS_ENFORCEMENT) ? "yes" : "no");
    ru_kv("hard", (flags & RU_CS_HARD) ? "yes" : "no");
    ru_kv("linker signed", (flags & RU_CS_LINKER_SIGNED) ? "yes" : "no");
}

static void print_code_signing(const char *path, ru_codesign_info *out) {
    unsigned char hdr[4096];
    if (out) memset(out, 0, sizeof(*out));
    ru_section("Code Signing Metadata");
    if (!path || !path[0] || path[0] == '-') {
        ru_kv("code signing", "unavailable: no executable path");
        return;
    }

    int fd = open(path, O_RDONLY);
    if (fd < 0) {
        ru_kv("code signing", "unavailable: open failed");
        return;
    }
    ssize_t n = read(fd, hdr, sizeof(hdr));
    if (n < 8) {
        close(fd);
        ru_kv("code signing", "unavailable: short read");
        return;
    }

    uint32_t slice_count = 1;
    uint64_t slice_offsets[16];
    uint32_t slice_cpus[16];
    uint32_t slice_subtypes[16];
    slice_offsets[0] = 0;
    slice_cpus[0] = 0;
    slice_subtypes[0] = 0;

    if ((hdr[0] == 0xca && hdr[1] == 0xfe && hdr[2] == 0xba && hdr[3] == 0xbe) ||
        (hdr[0] == 0xca && hdr[1] == 0xfe && hdr[2] == 0xba && hdr[3] == 0xbf)) {
        int is_fat64 = hdr[3] == 0xbf;
        uint32_t count = read_u32_be(hdr + 4);
        uint32_t stride = is_fat64 ? 32 : 20;
        if (count > 16) count = 16;
        slice_count = count;
        for (uint32_t i = 0; i < count; i++) {
            uint32_t off = 8 + i * stride;
            if (off + stride > (uint32_t)n) {
                slice_count = i;
                break;
            }
            slice_cpus[i] = read_u32_be(hdr + off);
            slice_subtypes[i] = read_u32_be(hdr + off + 4);
            slice_offsets[i] = is_fat64 ? read_u64_be(hdr + off + 8) : read_u32_be(hdr + off + 8);
        }
    } else {
        uint32_t magic_le = read_u32_le(hdr);
        uint32_t magic_be = read_u32_be(hdr);
        if (magic_le == RU_MH_MAGIC_64) slice_cpus[0] = read_u32_le(hdr + 4);
        else if (magic_be == RU_MH_MAGIC_64 || magic_le == RU_MH_CIGAM_64) slice_cpus[0] = read_u32_be(hdr + 4);
    }

    int any_sig = 0;
    for (uint32_t i = 0; i < slice_count; i++) {
        uint64_t sig_off = 0;
        uint32_t sig_size = 0;
        ru_codesign_info info;
        memset(&info, 0, sizeof(info));
        if (find_code_signature_command(fd, slice_offsets[i], &sig_off, &sig_size)) {
            info.saw_signature_load_command = 1;
            any_sig = 1;
            parse_code_signature_blob(fd, sig_off, sig_size, &info);
            if (out && !out->saw_code_directory) *out = info;
            ru_printf("  - slice=%s subtype=0x%x signature=yes offset=%llu size=%u",
                      cpu_type_name(slice_cpus[i]), slice_subtypes[i], (unsigned long long)sig_off, sig_size);
            if (info.saw_code_directory) {
                if (info.identifier[0]) ru_printf("    identifier: %s", info.identifier);
                ru_printf("    flags: 0x%x runtime=%s library_validation=%s adhoc=%s entitlements=%s",
                          info.flags,
                          (info.flags & RU_CS_RUNTIME) ? "yes" : "no",
                          (info.flags & RU_CS_REQUIRE_LV) ? "yes" : "no",
                          (info.flags & RU_CS_ADHOC) ? "yes" : "no",
                          info.saw_entitlements ? "yes" : "no");
            } else {
                ru_printf("    CodeDirectory: not parsed");
            }
        } else {
            ru_printf("  - slice=%s subtype=0x%x signature=no",
                      cpu_type_name(slice_cpus[i]), slice_subtypes[i]);
        }
    }

    if (!any_sig) {
        ru_kv("signature", "not found");
    }
    if (out && out->saw_code_directory) {
        print_codesign_flags(out->flags);
        if (out->identifier[0]) ru_kv("Identifier", out->identifier);
        ru_kv("Entitlements blob", out->saw_entitlements ? "present" : "not found");
    }
    close(fd);
}

static void print_proc_args(pid_t pid) {
    int mib[3] = {CTL_KERN, KERN_PROCARGS2, pid};
    char buf[8192];
    size_t size = sizeof(buf);
    memset(buf, 0, sizeof(buf));

    ru_section("Arguments");
    if (sysctl(mib, 3, buf, &size, NULL, 0) != 0 || size < sizeof(int)) {
        ru_printf("  - unavailable: sysctl KERN_PROCARGS2 failed");
        return;
    }

    int argc = 0;
    memcpy(&argc, buf, sizeof(argc));
    if (argc < 0 || argc > 512) argc = 0;

    size_t pos = sizeof(argc);
    while (pos < size && buf[pos] != 0) pos++;
    while (pos < size && buf[pos] == 0) pos++;

    if (argc == 0 || pos >= size) {
        ru_printf("  - unavailable");
        return;
    }
    ru_printf("  argc: %d", argc);
    ru_print_nul_args(buf + pos, size - pos, argc > 32 ? 32 : argc);
}

static int path_seen(char seen[][PROC_PIDPATHINFO_MAXSIZE], int count, const char *path) {
    for (int i = 0; i < count; i++) {
        if (strcmp(seen[i], path) == 0) return 1;
    }
    return 0;
}

static int interesting_mapped_path(const char *path) {
    if (!path || !path[0]) return 0;
    return strstr(path, ".dylib") ||
           strstr(path, ".framework/") ||
           strstr(path, ".bundle/") ||
           strstr(path, ".xpc/") ||
           strstr(path, "/usr/lib/") ||
           strstr(path, "/System/Library/");
}

static void print_mapped_libraries(pid_t pid) {
    ru_section("Mapped Libraries / Files");

    char (*seen)[PROC_PIDPATHINFO_MAXSIZE] = calloc(64, PROC_PIDPATHINFO_MAXSIZE);
    if (!seen) {
        ru_kv("mapped libraries", "allocation failed");
        return;
    }

    uint64_t addr = 0;
    int printed = 0;
    for (int iter = 0; iter < 4096 && printed < 64; iter++) {
        struct proc_regionwithpathinfo r;
        memset(&r, 0, sizeof(r));
        int got = proc_pidinfo(pid, PROC_PIDREGIONPATHINFO, addr, &r, sizeof(r));
        if (got != sizeof(r)) break;

        const char *path = r.prp_vip.vip_path;
        if (interesting_mapped_path(path) && !path_seen(seen, printed, path)) {
            strncpy(seen[printed], path, PROC_PIDPATHINFO_MAXSIZE - 1);
            ru_printf("  - %s", path);
            printed++;
        }

        uint64_t next = r.prp_prinfo.pri_address + r.prp_prinfo.pri_size;
        if (next <= addr || r.prp_prinfo.pri_size == 0) break;
        addr = next;
    }

    if (printed == 0) {
        ru_kv("mapped libraries", "unavailable or none visible");
    } else if (printed >= 64) {
        ru_printf("  ... capped at 64 paths");
    }
    free(seen);
}

static int path_has_prefix(const char *s, const char *prefix) {
    if (!s || !prefix) return 0;
    while (*prefix) {
        if (*s++ != *prefix++) return 0;
    }
    return 1;
}

static void print_injection_likelihood(pid_t pid, const struct proc_bsdinfo *info, const char *exe_path, const ru_codesign_info *cs) {
    (void)pid;
    ru_section("Injection Likelihood");
    ru_kv("mode", "inspection only; no task_for_pid or injection attempted");

    uid_t self_uid = getuid();
    uid_t self_euid = geteuid();
    int same_uid = info && (uid_t)info->pbi_uid == self_uid;
    int root_operator = self_euid == 0;
    int system_path = path_has_prefix(exe_path, "/System/") ||
                      path_has_prefix(exe_path, "/usr/libexec/") ||
                      path_has_prefix(exe_path, "/bin/") ||
                      path_has_prefix(exe_path, "/sbin/") ||
                      path_has_prefix(exe_path, "/usr/bin/") ||
                      path_has_prefix(exe_path, "/usr/sbin/");
    int hardened = cs && cs->saw_code_directory && (cs->flags & RU_CS_RUNTIME);
    int libval = cs && cs->saw_code_directory && (cs->flags & RU_CS_REQUIRE_LV);
    int restricted = cs && cs->saw_code_directory && (cs->flags & RU_CS_RESTRICT);

    ru_kv("same uid", same_uid ? "yes" : "no");
    ru_kv("operator euid root", root_operator ? "yes" : "no");
    ru_kv("system protected path", system_path ? "likely" : "no");
    ru_kv("hardened runtime", hardened ? "yes" : (cs && cs->saw_code_directory ? "no" : "unknown"));
    ru_kv("library validation", libval ? "yes" : (cs && cs->saw_code_directory ? "no" : "unknown"));
    ru_kv("restricted signature", restricted ? "yes" : (cs && cs->saw_code_directory ? "no" : "unknown"));

    if (!same_uid && !root_operator) {
        ru_kv("assessment", "low: different uid and not root");
    } else if (system_path || hardened || libval || restricted) {
        ru_kv("assessment", "low: modern macOS controls likely apply");
    } else if (same_uid || root_operator) {
        ru_kv("assessment", "possible in older/weakly protected cases, not verified");
    } else {
        ru_kv("assessment", "unknown");
    }
}

RANGOON_BOF_ENTRY {
    (void)args_len;

    int ok = 0;
    long pid_long = ru_parse_long((const char *)args, &ok);
    if (!ok || pid_long <= 0 || pid_long > 999999) {
        BOF_PRINT("usage: ranup-process-inspect <pid>");
        RANGOON_BOF_RETURN();
    }

    pid_t pid = (pid_t)pid_long;
    struct proc_bsdinfo info;
    memset(&info, 0, sizeof(info));
    int got = proc_pidinfo(pid, PROC_PIDTBSDINFO, 0, &info, sizeof(info));
    if (got != sizeof(info)) {
        ru_section("Process Inspect");
        ru_kv_long("PID", pid);
        ru_printf("%-28s unavailable: proc_pidinfo failed", "status");
        RANGOON_BOF_RETURN();
    }

    ru_section("Process Inspect");
    ru_kv_long("PID", pid);
    ru_kv_long("PPID", info.pbi_ppid);
    ru_kv_long("UID", info.pbi_uid);
    ru_kv_long("GID", info.pbi_gid);
    ru_kv("Command", info.pbi_comm);
    ru_kv("Name", info.pbi_name);
    ru_kv_hex("Flags", info.pbi_flags);
    ru_kv_long("Status", info.pbi_status);

    if (info.pbi_start_tvsec > 0) {
        char tbuf[64];
        time_t start = (time_t)info.pbi_start_tvsec;
        struct tm tmv;
        if (localtime_r(&start, &tmv)) {
            strftime(tbuf, sizeof(tbuf), "%Y-%m-%d %H:%M:%S %z", &tmv);
            ru_kv("Start time", tbuf);
        } else {
            ru_kv_long("Start epoch", info.pbi_start_tvsec);
        }
    }

    char exe_path[PROC_PIDPATHINFO_MAXSIZE];
    if (get_process_path(pid, exe_path, sizeof(exe_path))) {
        ru_kv("Executable path", exe_path);
    } else {
        ru_kv("Executable path", "unavailable");
    }
    if (info.pbi_ppid > 0) {
        print_process_path("Parent path", (pid_t)info.pbi_ppid);
    }

    ru_codesign_info cs;
    memset(&cs, 0, sizeof(cs));
    print_executable_architectures(exe_path);
    print_code_signing(exe_path, &cs);
    print_mapped_libraries(pid);
    print_proc_args(pid);

    print_injection_likelihood(pid, &info, exe_path, &cs);

    ru_section("Next Steps");
    ru_kv("Experimental inject_*", "not implemented");

    RANGOON_BOF_RETURN();
}
