#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_preview_file("OS Release", "/etc/os-release", 20, 4096);

    rb_section("Package Managers / Dev Tools");
    rb_path("apt", "/usr/bin/apt");
    rb_path("dpkg", "/usr/bin/dpkg");
    rb_path("yum", "/usr/bin/yum");
    rb_path("dnf", "/usr/bin/dnf");
    rb_path("rpm", "/usr/bin/rpm");
    rb_path("pacman", "/usr/bin/pacman");
    rb_path("apk", "/sbin/apk");
    rb_path("gcc", "/usr/bin/gcc");
    rb_path("clang", "/usr/bin/clang");
    rb_path("go", "/usr/local/go/bin/go");
    rb_path("python3", "/usr/bin/python3");
    rb_path("node", "/usr/bin/node");

    rb_section("Applications / Desktop Files");
    rb_list_dir("/usr/share/applications", "/usr/share/applications", 80, 0);
    rb_list_dir("/opt", "/opt", 80, 0);

    RANGOON_BOF_RETURN();
}
