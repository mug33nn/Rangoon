#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

static int security_product_if_found(const char *label, const char *path) {
    struct stat st;
    if (rb_stat(path, &st) != 0) return 0;
    const char *kind = S_ISDIR(st.st_mode) ? "dir" : (S_ISREG(st.st_mode) ? "file" : "other");
    rb_printf("%-28s %-7s mode=%04o size=%lld path=%s",
              label, kind, st.st_mode & 07777, (long long)st.st_size, path);
    return 1;
}

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Security Controls");
    rb_path("XProtect bundle", "/Library/Apple/System/Library/CoreServices/XProtect.bundle");
    rb_path("XProtect legacy", "/System/Library/CoreServices/XProtect.bundle");
    rb_path("Gatekeeper db", "/private/var/db/gkopaque.bundle");
    rb_path("Firewall binary", "/usr/libexec/ApplicationFirewall/socketfilterfw");
    rb_path("Firewall plist", "/Library/Preferences/com.apple.alf.plist");
    rb_path("FileVault prefs", "/Library/Preferences/com.apple.fdesetup.plist");
    rb_path("SIP tool", "/usr/bin/csrutil");
    rb_path("SecureToken tool", "/usr/sbin/sysadminctl");

    rb_section("Detected EDR / AV Products");
    int found = 0;
    found += security_product_if_found("CrowdStrike Falcon", "/Applications/Falcon.app");
    found += security_product_if_found("SentinelOne", "/Applications/SentinelOne/SentinelOne Extensions.app");
    found += security_product_if_found("Microsoft Defender", "/Applications/Microsoft Defender.app");
    found += security_product_if_found("Jamf Protect", "/Applications/Jamf Protect.app");
    found += security_product_if_found("Sophos", "/Applications/Sophos/Sophos Endpoint.app");
    found += security_product_if_found("Netskope", "/Applications/Netskope Client.app");
    found += security_product_if_found("Intune MDM Agent", "/Library/Intune/Microsoft Intune Agent.app");
    if (found == 0) rb_kv("common products", "not found");

    rb_section("Notes");
    rb_kv("SIP/FileVault state", "not queried here; this BOF avoids spawning csrutil/fdesetup");

    RANGOON_BOF_RETURN();
}
