#ifndef RANBELT_COMMON_H
#define RANBELT_COMMON_H

#include <dirent.h>
#include <errno.h>
#include <grp.h>
#include <pwd.h>
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <sys/types.h>
#include <time.h>
#include <unistd.h>

#ifndef RANBELT_MAX_ITEMS
#define RANBELT_MAX_ITEMS 64
#endif

static void rb_printf(const char *fmt, ...) {
    char buf[1536];
    va_list ap;
    va_start(ap, fmt);
    vsnprintf(buf, sizeof(buf), fmt, ap);
    va_end(ap);
    bof_output(buf);
}

static void rb_section(const char *name) {
    rb_printf("");
    rb_printf("== %s ==", name);
}

static void rb_kv(const char *key, const char *value) {
    rb_printf("%-28s %s", key, value ? value : "-");
}

static void rb_kv_int(const char *key, long value) {
    rb_printf("%-28s %ld", key, value);
}

static const char *rb_yesno(int ok) {
    return ok ? "yes" : "no";
}

static const char *rb_home(void) {
    const char *home = getenv("HOME");
    if (home && home[0]) return home;
    struct passwd *pw = getpwuid(getuid());
    if (pw && pw->pw_dir) return pw->pw_dir;
    return "";
}

static void rb_join(char *out, size_t out_len, const char *a, const char *b) {
    if (!out || out_len == 0) return;
    if (!a) a = "";
    if (!b) b = "";
    size_t alen = strlen(a);
    if (alen > 0 && a[alen - 1] == '/') {
        snprintf(out, out_len, "%s%s", a, b);
    } else {
        snprintf(out, out_len, "%s/%s", a, b);
    }
}

static int rb_stat(const char *path, struct stat *st) {
    if (!path || !path[0]) return -1;
    return stat(path, st);
}

static void rb_path(const char *label, const char *path) {
    struct stat st;
    if (rb_stat(path, &st) != 0) {
        rb_printf("%-28s not found  %s", label, path ? path : "-");
        return;
    }
    const char *kind = S_ISDIR(st.st_mode) ? "dir" : (S_ISREG(st.st_mode) ? "file" : "other");
    rb_printf("%-28s %-7s mode=%04o size=%lld path=%s",
              label, kind, st.st_mode & 07777, (long long)st.st_size, path);
}

static void rb_home_path(const char *label, const char *rel) {
    char path[1024];
    rb_join(path, sizeof(path), rb_home(), rel);
    rb_path(label, path);
}

static int rb_has_suffix(const char *s, const char *suffix) {
    if (!suffix || !suffix[0]) return 1;
    if (!s) return 0;
    size_t sl = strlen(s);
    size_t tl = strlen(suffix);
    if (tl > sl) return 0;
    return strcmp(s + sl - tl, suffix) == 0;
}

static void rb_list_dir(const char *label, const char *path, int max_items, const char *suffix) {
    DIR *d = opendir(path);
    if (!d) {
        rb_printf("%-28s unreadable/not found  %s", label, path);
        return;
    }

    rb_printf("%s: %s", label, path);
    int count = 0;
    struct dirent *de;
    while ((de = readdir(d)) != NULL) {
        if (strcmp(de->d_name, ".") == 0 || strcmp(de->d_name, "..") == 0) continue;
        if (!rb_has_suffix(de->d_name, suffix)) continue;
        rb_printf("  - %s", de->d_name);
        count++;
        if (count >= max_items) {
            rb_printf("  ... capped at %d entries", max_items);
            break;
        }
    }
    if (count == 0) rb_printf("  - no matching entries");
    closedir(d);
}

static void rb_list_home_dir(const char *label, const char *rel, int max_items, const char *suffix) {
    char path[1024];
    rb_join(path, sizeof(path), rb_home(), rel);
    rb_list_dir(label, path, max_items, suffix);
}

static void rb_read_text_preview(const char *label, const char *path, size_t max_bytes) {
    FILE *f = fopen(path, "r");
    if (!f) {
        rb_printf("%-28s unreadable/not found  %s", label, path);
        return;
    }
    char buf[1025];
    if (max_bytes > sizeof(buf) - 1) max_bytes = sizeof(buf) - 1;
    size_t n = fread(buf, 1, max_bytes, f);
    fclose(f);
    buf[n] = 0;
    rb_printf("%s: %s", label, path);
    rb_printf("%s", buf);
    if (n == max_bytes) rb_printf("... preview capped at %zu bytes", max_bytes);
}

#endif
