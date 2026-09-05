#include "ranpeas_common.h"

static void print_proc_status(const char *pid) {
    char path[128];
    rb_join(path, sizeof(path), "/proc", pid);
    rb_join(path, sizeof(path), path, "status");
    const char *keys[] = {"Name:", "Pid:", "PPid:", "Uid:", "Gid:"};
    char buf[2048];
    long n = rb_read_file(path, buf, sizeof(buf));
    if (n <= 0) return;
    BOF_LINE(line, 1200);
    bof_line_str(&line, "  - ");
    unsigned long start = 0;
    int added = 0;
    for (unsigned long i = 0; i <= (unsigned long)n; i++) {
        if (i == (unsigned long)n || buf[i] == '\n') {
            char save = buf[i];
            buf[i] = 0;
            if (rb_line_matches_any(buf + start, keys, 5)) {
                if (added) bof_line_str(&line, " | ");
                bof_line_str(&line, buf + start);
                added++;
            }
            buf[i] = save;
            start = i + 1;
        }
    }
    if (added) bof_line_emit(&line);
}

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Processes");
    char buf[8192];
    long fd = rb_openat("/proc", RB_O_RDONLY | RB_O_DIRECTORY);
    if (fd < 0) {
        rb_kv("/proc", "unreadable");
        RANGOON_BOF_RETURN();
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
            if (rb_name_is_number(name)) {
                print_proc_status(name);
                printed++;
                if (printed >= 120) {
                    BOF_PRINT("  ... capped at 120 processes");
                    rb_close(fd);
                    RANGOON_BOF_RETURN();
                }
            }
            pos += reclen;
        }
    }
    rb_close(fd);
    if (printed == 0) BOF_PRINT("  - no process entries");

    RANGOON_BOF_RETURN();
}
