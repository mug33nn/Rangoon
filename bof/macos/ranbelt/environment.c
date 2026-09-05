#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

static void env_kv(const char *name) {
    const char *v = getenv(name);
    rb_printf("%-28s %s", name, v ? v : "-");
}

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Environment / Context");
    env_kv("USER");
    env_kv("LOGNAME");
    env_kv("HOME");
    env_kv("SHELL");
    env_kv("PATH");
    env_kv("LANG");
    env_kv("LC_ALL");
    env_kv("TERM");
    env_kv("TMPDIR");
    env_kv("SSH_AUTH_SOCK");

    char cwd[1024];
    if (getcwd(cwd, sizeof(cwd))) rb_kv("Current directory", cwd);

    time_t now = time(NULL);
    rb_kv_int("Current epoch", (long)now);

    RANGOON_BOF_RETURN();
}
