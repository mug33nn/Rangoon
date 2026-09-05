#define RANGOON_BOF_ENABLE_LIBC_PRINTF 1
#include "rangoon_bof.h"
#include "ranbelt_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Credentials & Secrets Inventory");
    rb_kv("mode", "metadata only; this module does not print secret values");

    rb_home_path("Keychains dir", "Library/Keychains");
    rb_home_path("Login keychain-db", "Library/Keychains/login.keychain-db");
    rb_home_path("SSH dir", ".ssh");
    rb_home_path("SSH config", ".ssh/config");
    rb_home_path("AWS config", ".aws/config");
    rb_home_path("AWS credentials", ".aws/credentials");
    rb_home_path("GCP config dir", ".config/gcloud");
    rb_home_path("Azure config dir", ".azure");
    rb_home_path("Kube config", ".kube/config");
    rb_home_path("Docker config", ".docker/config.json");
    rb_home_path("Git credentials", ".git-credentials");
    rb_home_path("Netrc", ".netrc");
    rb_home_path("npmrc", ".npmrc");
    rb_home_path("pypirc", ".pypirc");
    rb_home_path("Chrome Login Data", "Library/Application Support/Google/Chrome/Default/Login Data");
    rb_home_path("Safari data dir", "Library/Safari");

    rb_section("SSH Key Filenames");
    rb_list_home_dir("~/.ssh", ".ssh", 40, NULL);

    RANGOON_BOF_RETURN();
}
