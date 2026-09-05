#include "ranpeas_common.h"

static void print_env_names_only(void) {
    char buf[8192];
    long n = rb_read_file("/proc/self/environ", buf, sizeof(buf));
    rb_section("Environment Variable Names");
    if (n <= 0) {
        rb_kv("/proc/self/environ", "unreadable/missing/empty");
        return;
    }
    int printed = 0;
    unsigned long start = 0;
    for (unsigned long i = 0; i <= (unsigned long)n; i++) {
        if (i == (unsigned long)n || buf[i] == 0) {
            unsigned long end = start;
            while (end < i && buf[end] != '=') end++;
            if (end > start) {
                rb_print_line_safe("  - ", buf + start, end - start);
                printed++;
                if (printed >= 120) {
                    BOF_PRINT("  ... capped");
                    return;
                }
            }
            start = i + 1;
        }
    }
    if (printed == 0) BOF_PRINT("  - no names");
}

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Environment / Context");
    rb_readlink_path("cwd", "/proc/self/cwd");
    rb_readlink_path("exe", "/proc/self/exe");
    const char *keys[] = {"Name:", "Pid:", "PPid:", "Uid:", "Gid:", "Threads:", "NoNewPrivs:", "Seccomp:"};
    rb_print_matching_lines("Self Status", "/proc/self/status", keys, 8, 20);
    rb_preview_file("Timezone", "/etc/timezone", 4, 512);
    rb_path("localtime", "/etc/localtime");
    print_env_names_only();
    rb_kv("note", "environment values are intentionally not printed");

    RANGOON_BOF_RETURN();
}
