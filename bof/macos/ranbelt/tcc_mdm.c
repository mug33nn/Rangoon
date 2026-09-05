#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("MDM / Profiles");
    rb_path("ConfigurationProfiles", "/Library/ConfigurationProfiles");
    rb_path("Managed Preferences", "/Library/Managed Preferences");
    rb_path("MDM profiles db", "/var/db/ConfigurationProfiles/Store/ConfigProfiles.binary");
    rb_path("profiles tool", "/usr/bin/profiles");

    rb_section("TCC / Privacy Databases");
    rb_home_path("User TCC.db", "Library/Application Support/com.apple.TCC/TCC.db");
    rb_path("System TCC.db", "/Library/Application Support/com.apple.TCC/TCC.db");
    rb_home_path("ScreenCapture TCC dir", "Library/Group Containers/group.com.apple.replayd");

    rb_section("Privacy-Controlled Paths");
    rb_home_path("Desktop", "Desktop");
    rb_home_path("Documents", "Documents");
    rb_home_path("Downloads", "Downloads");
    rb_home_path("Mail", "Library/Mail");
    rb_home_path("Messages", "Library/Messages");

    rb_section("Notes");
    rb_kv("TCC rows", "not read here; this BOF reports metadata only");

    RANGOON_BOF_RETURN();
}
