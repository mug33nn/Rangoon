#ifndef RANUP_COMMON_H
#define RANUP_COMMON_H

#include <stdarg.h>
#include <stdio.h>
#include <string.h>

static void ru_printf(const char *fmt, ...) {
    char buf[2048];
    va_list ap;
    va_start(ap, fmt);
    vsnprintf(buf, sizeof(buf), fmt, ap);
    va_end(ap);
    bof_output(buf);
}

static void ru_section(const char *name) {
    ru_printf("");
    ru_printf("== %s ==", name ? name : "");
}

static void ru_kv(const char *key, const char *value) {
    ru_printf("%-28s %s", key ? key : "", value ? value : "-");
}

static void ru_kv_long(const char *key, long value) {
    ru_printf("%-28s %ld", key ? key : "", value);
}

static void ru_kv_hex(const char *key, unsigned long value) {
    ru_printf("%-28s 0x%lx", key ? key : "", value);
}

static long ru_parse_long(const char *s, int *ok) {
    long v = 0;
    int seen = 0;
    if (ok) *ok = 0;
    if (!s) return 0;
    while (*s == ' ' || *s == '\t' || *s == '\n' || *s == '\r') s++;
    if (*s == '+') s++;
    while (*s >= '0' && *s <= '9') {
        seen = 1;
        v = v * 10 + (*s - '0');
        s++;
    }
    if (seen && ok) *ok = 1;
    return v;
}

static void ru_print_nul_args(const char *buf, size_t len, int max_args) {
    size_t pos = 0;
    int printed = 0;
    while (pos < len && printed < max_args) {
        const char *s = buf + pos;
        size_t n = strnlen(s, len - pos);
        if (n == 0) {
            pos++;
            continue;
        }
        ru_printf("  argv[%d]: %s", printed, s);
        printed++;
        pos += n + 1;
    }
    if (printed == 0) {
        ru_printf("  - unavailable");
    } else if (printed >= max_args) {
        ru_printf("  ... capped at %d args", max_args);
    }
}

#endif
