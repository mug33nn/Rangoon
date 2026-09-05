#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Linux Security Controls");
    rb_path("SELinux config", "/etc/selinux/config");
    rb_path("SELinux enforce", "/sys/fs/selinux/enforce");
    rb_path("AppArmor enabled", "/sys/module/apparmor/parameters/enabled");
    rb_path("Yama ptrace_scope", "/proc/sys/kernel/yama/ptrace_scope");
    rb_path("LSM list", "/sys/kernel/security/lsm");
    rb_preview_file("Self LSM Label", "/proc/self/attr/current", 4, 512);
    rb_preview_file("Kernel Hardening", "/proc/sys/kernel/yama/ptrace_scope", 4, 512);

    rb_section("Firewall / Audit Paths");
    rb_path("iptables", "/usr/sbin/iptables");
    rb_path("nft", "/usr/sbin/nft");
    rb_path("ufw", "/usr/sbin/ufw");
    rb_path("auditd config", "/etc/audit/auditd.conf");

    rb_section("Common EDR / AV Paths");
    rb_path("falcon-sensor", "/opt/CrowdStrike/falcon-sensor");
    rb_path("Defender", "/opt/microsoft/mdatp");
    rb_path("SentinelOne", "/opt/sentinelone");
    rb_path("Sophos", "/opt/sophos-spl");
    rb_path("Wazuh", "/var/ossec");

    RANGOON_BOF_RETURN();
}
