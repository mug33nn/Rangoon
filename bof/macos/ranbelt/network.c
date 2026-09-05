#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

#include <arpa/inet.h>
#include <ifaddrs.h>
#include <net/if.h>
#include <netdb.h>
#include <sys/socket.h>

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Network Interfaces");
    struct ifaddrs *ifaddr = NULL;
    if (getifaddrs(&ifaddr) == 0) {
        int printed = 0;
        for (struct ifaddrs *ifa = ifaddr; ifa != NULL; ifa = ifa->ifa_next) {
            if (!ifa->ifa_addr) continue;
            int fam = ifa->ifa_addr->sa_family;
            if (fam != AF_INET && fam != AF_INET6) continue;
            char host[NI_MAXHOST] = {0};
            if (getnameinfo(ifa->ifa_addr,
                            (fam == AF_INET) ? sizeof(struct sockaddr_in) : sizeof(struct sockaddr_in6),
                            host, sizeof(host), NULL, 0, NI_NUMERICHOST) == 0) {
                rb_printf("  - %-12s %-5s flags=0x%x addr=%s",
                          ifa->ifa_name, fam == AF_INET ? "IPv4" : "IPv6", ifa->ifa_flags, host);
                if (++printed >= 120) {
                    rb_printf("  ... capped at 120 addresses");
                    break;
                }
            }
        }
        freeifaddrs(ifaddr);
    } else {
        rb_kv("interfaces", "unavailable");
    }

    rb_section("DNS / Proxy / VPN Files");
    rb_read_text_preview("resolv.conf preview", "/etc/resolv.conf", 768);
    rb_path("System proxy prefs", "/Library/Preferences/SystemConfiguration/preferences.plist");
    rb_path("Network interfaces", "/Library/Preferences/SystemConfiguration/NetworkInterfaces.plist");
    rb_path("VPN plugins", "/Library/Extensions");
    rb_home_path("SSH config", ".ssh/config");

    rb_section("Listening Ports");
    rb_kv("note", "port/socket table is not implemented in BOF; use Rangoon netstat/listening command if available");

    RANGOON_BOF_RETURN();
}
