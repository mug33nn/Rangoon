#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Launch Persistence");
    rb_list_dir("System LaunchDaemons", "/Library/LaunchDaemons", 80, ".plist");
    rb_list_dir("System LaunchAgents", "/Library/LaunchAgents", 80, ".plist");
    rb_list_home_dir("User LaunchAgents", "Library/LaunchAgents", 80, ".plist");
    rb_list_dir("Apple LaunchDaemons", "/System/Library/LaunchDaemons", 80, ".plist");
    rb_list_dir("Apple LaunchAgents", "/System/Library/LaunchAgents", 80, ".plist");

    rb_section("Login / Startup Locations");
    rb_home_path("Login items plist", "Library/Application Support/com.apple.backgroundtaskmanagementagent/backgrounditems.btm");
    rb_home_path("Saved app state", "Library/Saved Application State");
    rb_path("StartupItems", "/Library/StartupItems");
    rb_path("Periodic daily", "/etc/periodic/daily");
    rb_path("Periodic weekly", "/etc/periodic/weekly");
    rb_path("crontab", "/usr/bin/crontab");

    rb_section("Shell Startup Files");
    rb_home_path(".zshrc", ".zshrc");
    rb_home_path(".zprofile", ".zprofile");
    rb_home_path(".bashrc", ".bashrc");
    rb_home_path(".bash_profile", ".bash_profile");
    rb_home_path(".profile", ".profile");

    RANGOON_BOF_RETURN();
}
