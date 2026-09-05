#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

#include <libproc.h>

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Running Processes");
    int bytes = proc_listpids(PROC_ALL_PIDS, 0, NULL, 0);
    if (bytes <= 0) {
        rb_kv("process listing", "unavailable");
        RANGOON_BOF_RETURN();
    }

    int max_pids = bytes / (int)sizeof(pid_t);
    if (max_pids > 4096) max_pids = 4096;
    pid_t *pids = (pid_t *)calloc((size_t)max_pids, sizeof(pid_t));
    if (!pids) {
        rb_kv("process listing", "allocation failed");
        RANGOON_BOF_RETURN();
    }

    bytes = proc_listpids(PROC_ALL_PIDS, 0, pids, max_pids * (int)sizeof(pid_t));
    int count = bytes / (int)sizeof(pid_t);
    int printed = 0;
    for (int i = 0; i < count; i++) {
        if (pids[i] <= 0) continue;
        struct proc_bsdinfo info;
        memset(&info, 0, sizeof(info));
        int got = proc_pidinfo(pids[i], PROC_PIDTBSDINFO, 0, &info, sizeof(info));
        if (got == sizeof(info)) {
            char path[PROC_PIDPATHINFO_MAXSIZE];
            path[0] = 0;
            if (proc_pidpath(pids[i], path, sizeof(path)) <= 0) {
                snprintf(path, sizeof(path), "-");
            }
            rb_printf("  - pid=%-6d ppid=%-6d uid=%-6u comm=%-18s path=%s",
                      (int)pids[i], (int)info.pbi_ppid, info.pbi_uid, info.pbi_comm, path);
            if (++printed >= 160) {
                rb_printf("  ... capped at 160 processes");
                break;
            }
        }
    }
    free(pids);

    RANGOON_BOF_RETURN();
}
