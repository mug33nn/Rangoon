import base64 as _b64
import os
import pathlib
import shutil
import subprocess
import urllib.parse

from mythic_container.MythicCommandBase import *
from mythic_container.MythicRPC import *
from mythic_container.PayloadBuilder import *


def _aespsk_settings(params: dict):
    """Map the http profile's AESPSK parameter to (crypto_type, enc_key).

    The AESPSK parameter is flagged IsCryptoType by the http profile, so
    Mythic delivers it to build() as a dict carrying the operator's choice
    in "value" plus the generated base64 keys in "enc_key"/"dec_key"
    (equal for aes256_hmac). Plain-string values cover older paths:
    "none" or an already-substituted base64 key.
    """
    raw = params.get("AESPSK", "none")
    if isinstance(raw, dict):
        choice = str(raw.get("value", "none")).strip().lower()
        enc = str(raw.get("enc_key") or raw.get("dec_key") or "").strip()
        if choice in ("", "none"):
            return "none", ""
        try:
            key = _b64.b64decode(enc, validate=True)
            if len(key) != 32:
                raise ValueError(f"{len(key)} bytes, want 32")
        except Exception as exc:
            raise ValueError(f"AESPSK {choice}: generated key is not base64 AES-256 ({exc})") from exc
        return "aes256_hmac", enc
    raw = str(raw).strip()
    if raw in ("", "none"):
        return "none", ""
    try:
        key = _b64.b64decode(raw, validate=True)
        if len(key) != 32:
            raise ValueError(f"{len(key)} bytes, want 32")
    except Exception as exc:
        raise ValueError(f"AESPSK value is neither none nor a base64 AES-256 key ({exc})") from exc
    return "aes256_hmac", raw


def _profile_name(c2) -> str:
    try:
        profile = c2.get_c2profile()
    except Exception:
        profile = {}
    if isinstance(profile, dict):
        return str(profile.get("name", "")).strip().lower()
    return str(getattr(profile, "name", "")).strip().lower()


def _parameters(c2) -> dict:
    try:
        params = c2.get_parameters_dict()
        return params if isinstance(params, dict) else {}
    except Exception:
        return {}


def _param_value(params: dict, name: str, default: str = "") -> str:
    value = params.get(name, default)
    if isinstance(value, dict):
        value = value.get("value", default)
    if value is None:
        return default
    return str(value)


def _callback_url(params: dict) -> str:
    callback_host = _param_value(params, "callback_host").rstrip("/")
    callback_port = _param_value(params, "callback_port").strip()
    post_uri = _param_value(params, "post_uri", "/agent_message")
    if not post_uri.startswith("/"):
        post_uri = "/" + post_uri

    if callback_host and callback_port:
        parsed = urllib.parse.urlsplit(callback_host)
        if parsed.scheme and parsed.netloc:
            try:
                has_port = parsed.port is not None
            except ValueError:
                has_port = ":" in parsed.netloc
            if not has_port:
                userinfo = ""
                host = parsed.netloc
                if "@" in host:
                    userinfo, host = host.rsplit("@", 1)
                    userinfo += "@"
                if ":" in host and not host.startswith("["):
                    host = f"[{host}]"
                parsed = parsed._replace(netloc=f"{userinfo}{host}:{callback_port}")
                callback_host = urllib.parse.urlunsplit(parsed).rstrip("/")

    return callback_host + post_uri


class Rangoon(PayloadType):
    name = "rangoon"
    file_extension = "bin"
    author = "@rangoon"
    supported_os = [SupportedOS.Linux, SupportedOS.MacOS]
    wrapper = False
    wrapped_payloads = []
    note = "Rangoon cross-platform Go agent for Mythic HTTP/AESPSK callbacks, tasking, host inventory, and BOF testing."
    supports_dynamic_loading = False
    c2_profiles = ["http"]
    mythic_encrypts = True
    translation_container = None
    build_parameters = [
        BuildParameter(
            name="goos",
            parameter_type=BuildParameterType.ChooseOne,
            choices=["linux", "darwin"],
            default_value="linux",
            description="Target operating system.",
        ),
        BuildParameter(
            name="goarch",
            parameter_type=BuildParameterType.ChooseOne,
            choices=["amd64", "arm64"],
            default_value="amd64",
            description="Target CPU architecture.",
        ),
        BuildParameter(
            name="sleep",
            parameter_type=BuildParameterType.String,
            default_value="10",
            description="Beacon sleep interval in seconds.",
        ),
        BuildParameter(
            name="jitter",
            parameter_type=BuildParameterType.String,
            default_value="20",
            description="Beacon jitter percentage.",
        ),
        BuildParameter(
            name="macos_build",
            parameter_type=BuildParameterType.ChooseOne,
            choices=["basic", "native"],
            default_value="basic",
            description=(
                "macOS build mode. basic can be built by the Linux Mythic service "
                "but excludes BOF/Mach-O/dylib/wasm/rinject runners. native enables "
                "those runners and requires a macOS builder or a bundled Darwin "
                "cross-toolchain such as osxcross."
            ),
        ),
    ]
    semver = "0.1.0"
    agent_path = pathlib.Path(".") / "rangoon"
    agent_icon_path = agent_path / "agent_functions" / "rangoon.svg"
    agent_code_path = pathlib.Path(".") / "rangoon_source"
    fallback_agent_code_path = agent_path / "rangoon_source"
    build_steps = [
        BuildStep(step_name="Configuring", step_description="Collecting Mythic HTTP callback settings"),
        BuildStep(step_name="Compiling", step_description="Building Rangoon in mythic-http mode"),
    ]

    async def build(self) -> BuildResponse:
        resp = BuildResponse(status=BuildStatus.Success)
        try:
            http_c2 = []
            fallback_c2 = []
            for c2 in self.c2info:
                params = _parameters(c2)
                name = _profile_name(c2)
                if name == "http":
                    http_c2.append((c2, params))
                elif params.get("callback_host") or params.get("post_uri"):
                    fallback_c2.append((c2, params))

            if len(http_c2) == 0 and len(fallback_c2) == 1:
                http_c2 = fallback_c2

            if len(http_c2) != 1:
                resp.set_status(BuildStatus.Error)
                selected = ", ".join(_profile_name(c2) or "<unknown>" for c2 in self.c2info) or "<none>"
                resp.build_stderr = (
                    "Rangoon MVP needs exactly one selected http C2 profile. "
                    f"Mythic provided: {selected}"
                )
                return resp

            _, params = http_c2[0]
            callback_host = _param_value(params, "callback_host").rstrip("/")
            callback_url = _callback_url(params)

            try:
                crypto_type, enc_key = _aespsk_settings(params)
            except ValueError as exc:
                resp.set_status(BuildStatus.Error)
                resp.build_stderr = str(exc)
                return resp

            if callback_host == "" or callback_url == "":
                resp.build_stderr = "Could not resolve callback_host/post_uri from the http C2 profile."
                resp.set_status(BuildStatus.Error)
                return resp

            source = self.agent_code_path
            if not (source / "go.mod").exists():
                source = self.fallback_agent_code_path
            output_path = pathlib.Path("/tmp") / f"rangoon-{self.uuid}"
            go_bin = shutil.which("go") or "/usr/local/go/bin/go"
            goos = str(self.get_parameter("goos"))
            goarch = str(self.get_parameter("goarch"))
            macos_build = str(self.get_parameter("macos_build") or "basic").strip().lower()
            build_cmd = [
                go_bin,
                "run",
                "./cmd/rangoon-mythic-build",
                "-goos",
                goos,
                "-goarch",
                goarch,
                "-url",
                callback_url,
                "-sleep",
                str(self.get_parameter("sleep")),
                "-jitter",
                str(self.get_parameter("jitter")),
                "-transport",
                "mythic-http",
                "-payload-uuid",
                self.uuid,
                "-crypto-type",
                crypto_type,
                "-out",
                str(output_path),
            ]
            if crypto_type != "none":
                build_cmd += ["-enc-key", enc_key]

            build_env = os.environ.copy()
            if goos == "darwin" and macos_build == "basic":
                build_env["RANGOON_ALLOW_DARWIN_NO_CGO"] = "1"

            mode_note = ""
            if goos == "darwin":
                if macos_build == "basic":
                    mode_note = (
                        "\nmacOS build mode: basic. BOF/Mach-O/dylib/wasm/rinject "
                        "are not available in this Linux-built payload."
                    )
                else:
                    mode_note = (
                        "\nmacOS build mode: native. Requires a macOS/darwin+cgo "
                        "builder or bundled Darwin cross-toolchain for "
                        "BOF/Mach-O/dylib/wasm/rinject support."
                    )

            await SendMythicRPCPayloadUpdatebuildStep(
                MythicRPCPayloadUpdateBuildStepMessage(
                    PayloadUUID=self.uuid,
                    StepName="Configuring",
                    StepStdout=f"Using callback URL: {callback_url} (crypto: {crypto_type}){mode_note}",
                    StepSuccess=True,
                )
            )

            proc = subprocess.run(
                build_cmd,
                cwd=source,
                env=build_env,
                capture_output=True,
                text=True,
                timeout=240,
            )
            if proc.returncode != 0:
                resp.set_status(BuildStatus.Error)
                resp.build_stdout = proc.stdout
                resp.build_stderr = proc.stderr
                return resp

            await SendMythicRPCPayloadUpdatebuildStep(
                MythicRPCPayloadUpdateBuildStepMessage(
                    PayloadUUID=self.uuid,
                    StepName="Compiling",
                    StepStdout=proc.stdout,
                    StepStderr=proc.stderr,
                    StepSuccess=True,
                )
            )

            resp.payload = output_path.read_bytes()
            resp.build_stdout = proc.stdout
            resp.build_stderr = proc.stderr
            resp.build_message = f"Built Rangoon payload in mythic-http mode.{mode_note}"
            return resp
        except Exception as exc:
            resp.set_status(BuildStatus.Error)
            resp.build_stderr = f"Rangoon build failed: {exc}"
            return resp
