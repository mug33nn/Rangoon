#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Virtualization / Containers");
    rb_path("Docker.app", "/Applications/Docker.app");
    rb_home_path("Docker config", ".docker");
    rb_path("Podman binary", "/opt/homebrew/bin/podman");
    rb_home_path("Podman config", ".config/containers");
    rb_path("Colima binary", "/opt/homebrew/bin/colima");
    rb_home_path("Colima dir", ".colima");
    rb_path("Lima binary", "/opt/homebrew/bin/limactl");
    rb_home_path("Lima dir", ".lima");
    rb_path("UTM.app", "/Applications/UTM.app");
    rb_path("VMware Fusion.app", "/Applications/VMware Fusion.app");
    rb_path("Parallels Desktop.app", "/Applications/Parallels Desktop.app");
    rb_path("VirtualBox.app", "/Applications/VirtualBox.app");

    RANGOON_BOF_RETURN();
}
