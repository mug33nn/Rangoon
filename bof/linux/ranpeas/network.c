#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_preview_file("Interfaces", "/proc/net/dev", 80, 8191);
    rb_preview_file("Routes", "/proc/net/route", 80, 8191);
    rb_preview_file("IPv6 Routes", "/proc/net/ipv6_route", 40, 4096);
    rb_preview_file("TCP Sockets", "/proc/net/tcp", 80, 8191);
    rb_preview_file("TCP6 Sockets", "/proc/net/tcp6", 80, 8191);
    rb_preview_file("UDP Sockets", "/proc/net/udp", 80, 8191);
    rb_preview_file("DNS", "/etc/resolv.conf", 40, 4096);
    rb_preview_file("Hosts", "/etc/hosts", 80, 4096);

    rb_section("Network Config Paths");
    rb_path("NetworkManager", "/etc/NetworkManager");
    rb_path("netplan", "/etc/netplan");
    rb_path("systemd-networkd", "/etc/systemd/network");
    rb_path("ssh config", "/etc/ssh/ssh_config");

    RANGOON_BOF_RETURN();
}
