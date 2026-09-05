#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Persistence Inventory");
    rb_list_dir("systemd system", "/etc/systemd/system", 100, 0);
    rb_list_dir("systemd timers", "/etc/systemd/system/timers.target.wants", 80, 0);
    rb_list_dir("cron.d", "/etc/cron.d", 80, 0);
    rb_list_dir("cron.daily", "/etc/cron.daily", 80, 0);
    rb_list_dir("cron.hourly", "/etc/cron.hourly", 80, 0);
    rb_list_dir("cron.weekly", "/etc/cron.weekly", 80, 0);
    rb_list_dir("init.d", "/etc/init.d", 80, 0);

    rb_section("Startup Files");
    rb_path("rc.local", "/etc/rc.local");
    rb_path("crontab", "/etc/crontab");
    rb_path("profile", "/etc/profile");
    rb_path("bash.bashrc", "/etc/bash.bashrc");
    rb_path("zshrc", "/etc/zsh/zshrc");
    rb_list_dir("/home", "/home", 80, 0);
    rb_kv("note", "inventory only; does not create or modify persistence");

    RANGOON_BOF_RETURN();
}
