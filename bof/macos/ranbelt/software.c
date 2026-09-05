#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Applications & Software");
    rb_list_dir("Applications", "/Applications", 80, ".app");
    rb_list_home_dir("User Applications", "Applications", 40, ".app");
    rb_list_dir("System Applications", "/System/Applications", 60, ".app");

    rb_section("Development Tools");
    rb_path("xcodebuild", "/usr/bin/xcodebuild");
    rb_path("CommandLineTools", "/Library/Developer/CommandLineTools");
    rb_path("Homebrew arm64", "/opt/homebrew/bin/brew");
    rb_path("Homebrew x86_64", "/usr/local/bin/brew");
    rb_path("git", "/usr/bin/git");
    rb_path("clang", "/usr/bin/clang");

    rb_section("Browser Inventory");
    rb_path("Safari", "/Applications/Safari.app");
    rb_path("Chrome", "/Applications/Google Chrome.app");
    rb_path("Firefox", "/Applications/Firefox.app");
    rb_path("Edge", "/Applications/Microsoft Edge.app");
    rb_home_path("Chrome profile dir", "Library/Application Support/Google/Chrome");
    rb_home_path("Firefox profile dir", "Library/Application Support/Firefox/Profiles");

    rb_section("Packages / Receipts");
    rb_list_dir("Package receipts", "/Library/Receipts", 50, ".pkg");
    rb_list_dir("Install receipts", "/var/db/receipts", 80, ".plist");

    RANGOON_BOF_RETURN();
}
