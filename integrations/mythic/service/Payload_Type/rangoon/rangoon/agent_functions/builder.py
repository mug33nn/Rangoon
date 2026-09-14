import pathlib
import shutil
import subprocess

from mythic_container.MythicCommandBase import *
from mythic_container.MythicRPC import *
from mythic_container.PayloadBuilder import *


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


class Rangoon(PayloadType):
    name = "rangoon"
    file_extension = "bin"
    author = "@rangoon"
    supported_os = [SupportedOS.Linux, SupportedOS.MacOS]
    wrapper = False
    wrapped_payloads = []
    note = "Rangoon Go implant with Mythic-compatible HTTP tasking for basic commands."
    supports_dynamic_loading = False
    c2_profiles = ["http"]
    mythic_encrypts = False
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
            post_uri = _param_value(params, "post_uri", "/agent_message")
            if not post_uri.startswith("/"):
                post_uri = "/" + post_uri
            callback_url = callback_host + post_uri

            aespsk = _param_value(params, "AESPSK", "none").lower()
            if aespsk not in ("", "none"):
                resp.build_stderr = "Set the http C2 AESPSK/crypto option to none for this plaintext MVP."
                resp.set_status(BuildStatus.Error)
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
            build_cmd = [
                go_bin,
                "run",
                "./cmd/rangoon-mythic-build",
                "-goos",
                str(self.get_parameter("goos")),
                "-goarch",
                str(self.get_parameter("goarch")),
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
                "-out",
                str(output_path),
            ]

            await SendMythicRPCPayloadUpdatebuildStep(
                MythicRPCPayloadUpdateBuildStepMessage(
                    PayloadUUID=self.uuid,
                    StepName="Configuring",
                    StepStdout=f"Using callback URL: {callback_url}",
                    StepSuccess=True,
                )
            )

            proc = subprocess.run(
                build_cmd,
                cwd=source,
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
            resp.build_message = "Built Rangoon payload in mythic-http mode."
            return resp
        except Exception as exc:
            resp.set_status(BuildStatus.Error)
            resp.build_stderr = f"Rangoon build failed: {exc}"
            return resp
