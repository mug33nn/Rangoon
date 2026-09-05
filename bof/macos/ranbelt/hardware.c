#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

#include <sys/sysctl.h>

static void hw_str(const char *name, const char *label) {
    char buf[512];
    size_t len = sizeof(buf);
    if (sysctlbyname(name, buf, &len, NULL, 0) == 0) {
        buf[sizeof(buf) - 1] = 0;
        rb_kv(label, buf);
    } else {
        rb_kv(label, "unavailable");
    }
}

static void hw_i64(const char *name, const char *label) {
    long long v = 0;
    size_t len = sizeof(v);
    if (sysctlbyname(name, &v, &len, NULL, 0) == 0) rb_printf("%-28s %lld", label, v);
    else rb_kv(label, "unavailable");
}

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Peripheral / Hardware");
    hw_str("hw.model", "Hardware model");
    hw_str("hw.machine", "Machine");
    hw_str("machdep.cpu.brand_string", "CPU brand");
    hw_i64("hw.memsize", "Memory bytes");

    rb_section("Device / Privacy Related Paths");
    rb_path("USB profiler tool", "/usr/sbin/system_profiler");
    rb_path("Bluetooth plist", "/Library/Preferences/com.apple.Bluetooth.plist");
    rb_home_path("User Bluetooth plist", "Library/Preferences/com.apple.Bluetooth.plist");
    rb_path("Camera plugin dir", "/Library/CoreMediaIO/Plug-Ins/DAL");
    rb_path("Display overrides", "/Library/Displays/Contents/Resources/Overrides");

    rb_section("Notes");
    rb_kv("USB/Bluetooth inventory", "not deeply queried here; BOF avoids spawning system_profiler");

    RANGOON_BOF_RETURN();
}
