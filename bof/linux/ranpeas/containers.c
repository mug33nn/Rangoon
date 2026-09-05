#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Container Context");
    rb_path(".dockerenv", "/.dockerenv");
    rb_path(".containerenv", "/run/.containerenv");
    rb_preview_file("self cgroup", "/proc/self/cgroup", 80, 4096);
    rb_preview_file("init cgroup", "/proc/1/cgroup", 80, 4096);

    rb_section("Container / Orchestration Paths");
    rb_path("docker socket", "/var/run/docker.sock");
    rb_path("containerd socket", "/run/containerd/containerd.sock");
    rb_path("podman socket", "/run/podman/podman.sock");
    rb_path("k8s service account", "/var/run/secrets/kubernetes.io/serviceaccount");
    rb_path("docker binary", "/usr/bin/docker");
    rb_path("podman binary", "/usr/bin/podman");
    rb_path("kubectl", "/usr/bin/kubectl");
    rb_path("crictl", "/usr/bin/crictl");

    RANGOON_BOF_RETURN();
}
