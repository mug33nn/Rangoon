#ifndef RANPEAS_COMMON_H
#define RANPEAS_COMMON_H

#include "rangoon_bof.h"

#ifndef RANPEAS_MAX_ITEMS
#define RANPEAS_MAX_ITEMS 80
#endif

#define RB_AT_FDCWD (-100L)
#define RB_O_RDONLY 0L
#define RB_O_DIRECTORY 0200000L

#if defined(__x86_64__)
#define RB_SYS_read       0L
#define RB_SYS_close      3L
#define RB_SYS_getuid     102L
#define RB_SYS_getgid     104L
#define RB_SYS_geteuid    107L
#define RB_SYS_getegid    108L
#define RB_SYS_getgroups  115L
#define RB_SYS_uname      63L
#define RB_SYS_access     21L
#define RB_SYS_getdents64 217L
#define RB_SYS_openat     257L
#define RB_SYS_readlinkat 267L
static inline long rb_syscall6(long n, long a1, long a2, long a3, long a4, long a5, long a6) {
    register long rax __asm__("rax") = n;
    register long rdi __asm__("rdi") = a1;
    register long rsi __asm__("rsi") = a2;
    register long rdx __asm__("rdx") = a3;
    register long r10 __asm__("r10") = a4;
    register long r8  __asm__("r8")  = a5;
    register long r9  __asm__("r9")  = a6;
    __asm__ volatile("syscall"
                     : "+r"(rax)
                     : "r"(rdi), "r"(rsi), "r"(rdx), "r"(r10), "r"(r8), "r"(r9)
                     : "rcx", "r11", "memory");
    return rax;
}
#elif defined(__aarch64__)
#define RB_SYS_read       63L
#define RB_SYS_close      57L
#define RB_SYS_getuid     174L
#define RB_SYS_getgid     176L
#define RB_SYS_geteuid    175L
#define RB_SYS_getegid    177L
#define RB_SYS_getgroups  158L
#define RB_SYS_uname      160L
#define RB_SYS_getdents64 61L
#define RB_SYS_openat     56L
#define RB_SYS_readlinkat 78L
#define RB_SYS_access     48L
static inline long rb_syscall6(long n, long a1, long a2, long a3, long a4, long a5, long a6) {
    register long x0 __asm__("x0") = a1;
    register long x1 __asm__("x1") = a2;
    register long x2 __asm__("x2") = a3;
    register long x3 __asm__("x3") = a4;
    register long x4 __asm__("x4") = a5;
    register long x5 __asm__("x5") = a6;
    register long x8 __asm__("x8") = n;
    __asm__ volatile("svc #0"
                     : "+r"(x0)
                     : "r"(x1), "r"(x2), "r"(x3), "r"(x4), "r"(x5), "r"(x8)
                     : "memory");
    return x0;
}
#else
#error "ranpeas supports linux amd64 and arm64 only"
#endif

static inline long rb_syscall3(long n, long a1, long a2, long a3) {
    return rb_syscall6(n, a1, a2, a3, 0, 0, 0);
}

static inline long rb_read(long fd, void *buf, unsigned long count) {
    return rb_syscall3(RB_SYS_read, fd, (long)buf, (long)count);
}

static inline long rb_close(long fd) {
    return rb_syscall3(RB_SYS_close, fd, 0, 0);
}

static inline long rb_openat(const char *path, long flags) {
    return rb_syscall6(RB_SYS_openat, RB_AT_FDCWD, (long)path, flags, 0, 0, 0);
}

static inline long rb_getdents64(long fd, void *buf, unsigned long count) {
    return rb_syscall3(RB_SYS_getdents64, fd, (long)buf, (long)count);
}

static inline long rb_readlinkat(const char *path, char *buf, unsigned long count) {
    return rb_syscall6(RB_SYS_readlinkat, RB_AT_FDCWD, (long)path, (long)buf, (long)count, 0, 0);
}

static inline unsigned long rb_getuid(void) { return (unsigned long)rb_syscall3(RB_SYS_getuid, 0, 0, 0); }
static inline unsigned long rb_geteuid(void) { return (unsigned long)rb_syscall3(RB_SYS_geteuid, 0, 0, 0); }
static inline unsigned long rb_getgid(void) { return (unsigned long)rb_syscall3(RB_SYS_getgid, 0, 0, 0); }
static inline unsigned long rb_getegid(void) { return (unsigned long)rb_syscall3(RB_SYS_getegid, 0, 0, 0); }

static inline unsigned long rb_strlen(const char *s) {
    unsigned long n = 0;
    if (!s) return 0;
    while (s[n]) n++;
    return n;
}

static inline int rb_streq(const char *a, const char *b) {
    if (!a || !b) return 0;
    while (*a && *b && *a == *b) { a++; b++; }
    return *a == 0 && *b == 0;
}

static inline int rb_starts(const char *s, const char *p) {
    if (!s || !p) return 0;
    while (*p) {
        if (*s++ != *p++) return 0;
    }
    return 1;
}

static inline int rb_isdigit(char c) {
    return c >= '0' && c <= '9';
}

static inline void rb_copy(char *dst, unsigned long cap, const char *src) {
    unsigned long i = 0;
    if (!dst || cap == 0) return;
    if (!src) src = "";
    while (src[i] && i + 1 < cap) {
        dst[i] = src[i];
        i++;
    }
    dst[i] = 0;
}

static inline void rb_join(char *out, unsigned long cap, const char *a, const char *b) {
    unsigned long i = 0;
    if (!out || cap == 0) return;
    if (!a) a = "";
    if (!b) b = "";
    while (*a && i + 1 < cap) out[i++] = *a++;
    if (i > 0 && out[i - 1] != '/' && i + 1 < cap) out[i++] = '/';
    while (*b && i + 1 < cap) out[i++] = *b++;
    out[i] = 0;
}

static inline void rb_line_prefix(rangoon_bof_line *l, const char *prefix) {
    bof_line_str(l, prefix ? prefix : "");
}

static inline void rb_section(const char *name) {
    BOF_PRINT("");
    BOF_LINE(l, 256);
    bof_line_str(&l, "== ");
    bof_line_str(&l, name ? name : "");
    bof_line_str(&l, " ==");
    bof_line_emit(&l);
}

static inline void rb_kv(const char *key, const char *value) {
    BOF_LINE(l, 1024);
    bof_line_str(&l, key ? key : "");
    bof_line_str(&l, ": ");
    bof_line_str(&l, value ? value : "-");
    bof_line_emit(&l);
}

static inline void rb_kv_u64(const char *key, unsigned long value) {
    BOF_LINE(l, 256);
    bof_line_str(&l, key ? key : "");
    bof_line_str(&l, ": ");
    bof_line_u64(&l, value);
    bof_line_emit(&l);
}

static inline void rb_path(const char *label, const char *path) {
    long fd = rb_openat(path, RB_O_RDONLY);
    BOF_LINE(l, 768);
    bof_line_str(&l, label ? label : "path");
    bof_line_str(&l, ": ");
    if (fd >= 0) {
        bof_line_str(&l, "exists ");
        rb_close(fd);
    } else {
        bof_line_str(&l, "missing/unreadable ");
    }
    bof_line_str(&l, path ? path : "-");
    bof_line_emit(&l);
}

static inline long rb_read_file(const char *path, char *buf, unsigned long cap) {
    if (!buf || cap == 0) return -1;
    buf[0] = 0;
    long fd = rb_openat(path, RB_O_RDONLY);
    if (fd < 0) return fd;
    long n = rb_read(fd, buf, cap - 1);
    rb_close(fd);
    if (n < 0) return n;
    buf[n] = 0;
    return n;
}

static inline void rb_print_line_safe(const char *prefix, const char *s, unsigned long n) {
    BOF_LINE(l, 1200);
    bof_line_str(&l, prefix ? prefix : "");
    for (unsigned long i = 0; i < n && i < 1000; i++) {
        char c = s[i];
        if (c == 0) c = ' ';
        if (c == '\t') c = ' ';
        if (c == '\r') continue;
        bof_line_ch(&l, c);
    }
    if (n > 1000) bof_line_str(&l, " ...");
    bof_line_emit(&l);
}

static inline void rb_preview_file(const char *label, const char *path, int max_lines, unsigned long max_bytes) {
    char buf[8192];
    if (max_bytes > sizeof(buf) - 1) max_bytes = sizeof(buf) - 1;
    long n = rb_read_file(path, buf, max_bytes + 1);
    rb_section(label);
    if (n <= 0) {
        rb_kv(path, "unreadable/missing/empty");
        return;
    }
    int lines = 0;
    unsigned long start = 0;
    for (unsigned long i = 0; i <= (unsigned long)n; i++) {
        if (i == (unsigned long)n || buf[i] == '\n') {
            rb_print_line_safe("  ", buf + start, i - start);
            lines++;
            start = i + 1;
            if (lines >= max_lines) {
                BOF_PRINT("  ... capped");
                break;
            }
        }
    }
}

static inline int rb_line_matches_any(const char *line, const char **keys, int key_count) {
    for (int i = 0; i < key_count; i++) {
        if (rb_starts(line, keys[i])) return 1;
    }
    return 0;
}

static inline void rb_print_matching_lines(const char *label, const char *path, const char **keys, int key_count, int max_lines) {
    char buf[8192];
    long n = rb_read_file(path, buf, sizeof(buf));
    rb_section(label);
    if (n <= 0) {
        rb_kv(path, "unreadable/missing/empty");
        return;
    }
    int printed = 0;
    unsigned long start = 0;
    for (unsigned long i = 0; i <= (unsigned long)n; i++) {
        if (i == (unsigned long)n || buf[i] == '\n') {
            char save = buf[i];
            buf[i] = 0;
            if (rb_line_matches_any(buf + start, keys, key_count)) {
                rb_print_line_safe("  ", buf + start, i - start);
                printed++;
                if (printed >= max_lines) {
                    BOF_PRINT("  ... capped");
                    buf[i] = save;
                    break;
                }
            }
            buf[i] = save;
            start = i + 1;
        }
    }
    if (printed == 0) BOF_PRINT("  - no matching lines");
}

static inline int rb_name_is_number(const char *s) {
    if (!s || !*s) return 0;
    while (*s) {
        if (!rb_isdigit(*s)) return 0;
        s++;
    }
    return 1;
}

static inline void rb_list_dir(const char *label, const char *path, int max_items, int numeric_only) {
    char buf[8192];
    long fd = rb_openat(path, RB_O_RDONLY | RB_O_DIRECTORY);
    rb_section(label);
    if (fd < 0) {
        rb_kv(path, "unreadable/missing");
        return;
    }
    int printed = 0;
    for (;;) {
        long n = rb_getdents64(fd, buf, sizeof(buf));
        if (n <= 0) break;
        long pos = 0;
        while (pos < n) {
            unsigned short reclen = *(unsigned short *)(buf + pos + 16);
            char *name = buf + pos + 19;
            if (reclen == 0) break;
            if (!rb_streq(name, ".") && !rb_streq(name, "..") && (!numeric_only || rb_name_is_number(name))) {
                rb_print_line_safe("  - ", name, rb_strlen(name));
                printed++;
                if (printed >= max_items) {
                    BOF_PRINT("  ... capped");
                    rb_close(fd);
                    return;
                }
            }
            pos += reclen;
        }
    }
    rb_close(fd);
    if (printed == 0) BOF_PRINT("  - no entries");
}

static inline void rb_readlink_path(const char *label, const char *path) {
    char buf[1024];
    long n = rb_readlinkat(path, buf, sizeof(buf) - 1);
    if (n < 0) {
        rb_kv(label, "unavailable");
        return;
    }
    buf[n] = 0;
    rb_kv(label, buf);
}

static inline int rb_current_home(char *out, unsigned long cap) {
    char passwd[8192];
    long n = rb_read_file("/etc/passwd", passwd, sizeof(passwd));
    if (n <= 0) return 0;
    unsigned long uid = rb_getuid();

    unsigned long start = 0;
    for (unsigned long i = 0; i <= (unsigned long)n; i++) {
        if (i == (unsigned long)n || passwd[i] == '\n') {
            unsigned long line_end = i;
            unsigned long colons[8];
            int c = 0;
            for (unsigned long j = start; j < line_end && c < 8; j++) {
                if (passwd[j] == ':') colons[c++] = j;
            }
            if (c >= 6) {
                unsigned long val = 0;
                for (unsigned long j = colons[1] + 1; j < colons[2]; j++) {
                    if (!rb_isdigit(passwd[j])) { val = (unsigned long)-1; break; }
                    val = val * 10 + (unsigned long)(passwd[j] - '0');
                }
                if (val == uid) {
                    unsigned long hstart = colons[4] + 1;
                    unsigned long hend = colons[5];
                    unsigned long k = 0;
                    while (hstart + k < hend && k + 1 < cap) {
                        out[k] = passwd[hstart + k];
                        k++;
                    }
                    out[k] = 0;
                    return k > 0;
                }
            }
            start = i + 1;
        }
    }
    return 0;
}

static inline void rb_home_path(const char *label, const char *rel) {
    char home[512];
    char path[1024];
    if (!rb_current_home(home, sizeof(home))) {
        rb_kv(label, "home unavailable");
        return;
    }
    rb_join(path, sizeof(path), home, rel);
    rb_path(label, path);
}

#endif
