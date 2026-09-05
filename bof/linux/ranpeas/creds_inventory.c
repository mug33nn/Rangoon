#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Credential Location Inventory");
    rb_kv("mode", "metadata only; does not read or print secret values");
    rb_home_path("~/.ssh", ".ssh");
    rb_home_path("~/.ssh/config", ".ssh/config");
    rb_home_path("~/.aws/config", ".aws/config");
    rb_home_path("~/.aws/credentials", ".aws/credentials");
    rb_home_path("~/.config/gcloud", ".config/gcloud");
    rb_home_path("~/.azure", ".azure");
    rb_home_path("~/.kube/config", ".kube/config");
    rb_home_path("~/.docker/config.json", ".docker/config.json");
    rb_home_path("~/.git-credentials", ".git-credentials");
    rb_home_path("~/.netrc", ".netrc");
    rb_home_path("~/.npmrc", ".npmrc");
    rb_home_path("~/.pypirc", ".pypirc");

    rb_section("System Credential-Related Locations");
    rb_path("/etc/ssh", "/etc/ssh");
    rb_path("/etc/krb5.conf", "/etc/krb5.conf");
    rb_path("/etc/sssd/sssd.conf", "/etc/sssd/sssd.conf");
    rb_path("/etc/gss", "/etc/gss");
    rb_list_dir("home directories", "/home", 80, 0);
    rb_kv("note", "no password regex search, no brute force, no private key reading");

    RANGOON_BOF_RETURN();
}
