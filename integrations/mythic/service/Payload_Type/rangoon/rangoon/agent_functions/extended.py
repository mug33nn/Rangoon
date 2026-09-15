"""Extended Mythic command wrappers for Rangoon.

Plain-output commands only. File-transfer commands (upload, download,
bof, wasm, macho, dylib, screenshot, rinject-with-file) require the
Mythic file API and are added in a later phase.

Argument classes are self-contained duplicates of the small set in
basic.py to avoid cross-module import issues in the container loader.
"""

from mythic_container.MythicCommandBase import *
from mythic_container.MythicRPC import *

from .basic import RangoonBasicCommand, NoArgs, PathArgs, RequiredPathArgs


class CommandLineArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="command_line",
                type=ParameterType.String,
                description="Command line to run through /bin/sh -c",
                parameter_group_info=[ParameterGroupInfo(required=True)],
            )
        ]

    async def parse_arguments(self):
        self.add_arg("command_line", self.command_line.strip())

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class ProgramArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="program",
                type=ParameterType.String,
                description="Program path",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=1)],
            ),
            CommandParameter(
                name="arguments",
                type=ParameterType.String,
                default_value="",
                description="Arguments (space separated)",
                parameter_group_info=[ParameterGroupInfo(required=False, ui_position=2)],
            ),
        ]

    async def parse_arguments(self):
        parts = self.command_line.strip().split()
        if not parts:
            raise ValueError("exec requires a program")
        self.add_arg("program", parts[0])
        self.add_arg("arguments", " ".join(parts[1:]))

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class NameArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="name",
                type=ParameterType.String,
                description="Name",
                parameter_group_info=[ParameterGroupInfo(required=True)],
            )
        ]

    async def parse_arguments(self):
        if not self.command_line.strip():
            raise ValueError("a name is required")
        self.add_arg("name", self.command_line.strip())

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class FindArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="path",
                type=ParameterType.String,
                default_value=".",
                description="Root path",
                parameter_group_info=[ParameterGroupInfo(required=False, ui_position=1)],
            ),
            CommandParameter(
                name="pattern",
                type=ParameterType.String,
                default_value="",
                description="Glob pattern",
                parameter_group_info=[ParameterGroupInfo(required=False, ui_position=2)],
            ),
        ]

    async def parse_arguments(self):
        parts = self.command_line.split()
        self.add_arg("path", parts[0] if parts else ".")
        self.add_arg("pattern", " ".join(parts[1:]))

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class PortscanArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="host",
                type=ParameterType.String,
                description="Host to scan",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=1)],
            ),
            CommandParameter(
                name="ports",
                type=ParameterType.String,
                description="Ports, comma or space separated (22,80,443)",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=2)],
            ),
        ]

    async def parse_arguments(self):
        parts = self.command_line.split()
        if len(parts) < 2:
            raise ValueError("portscan <host> <ports...>")
        self.add_arg("host", parts[0])
        self.add_arg("ports", " ".join(parts[1:]))

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class RportfwdArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="port",
                type=ParameterType.Number,
                description="Bind port on the target",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=1)],
            ),
            CommandParameter(
                name="host",
                type=ParameterType.String,
                description="Forward destination host",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=2)],
            ),
            CommandParameter(
                name="dport",
                type=ParameterType.Number,
                description="Forward destination port",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=3)],
            ),
        ]

    async def parse_arguments(self):
        parts = self.command_line.split()
        if len(parts) != 3:
            raise ValueError("rportfwd <port> <host> <dport>")
        self.add_arg("port", parts[0])
        self.add_arg("host", parts[1])
        self.add_arg("dport", parts[2])

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class PortArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="port",
                type=ParameterType.Number,
                description="Port",
                parameter_group_info=[ParameterGroupInfo(required=True)],
            )
        ]

    async def parse_arguments(self):
        if not self.command_line.strip().isdigit():
            raise ValueError("a numeric port is required")
        self.add_arg("port", self.command_line.strip())

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class RinjectArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="pid",
                type=ParameterType.Number,
                description="Target process ID",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=1)],
            ),
            CommandParameter(
                name="hexshell",
                type=ParameterType.String,
                description="Shellcode as hex (e.g. c0035fd6)",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=2)],
            ),
        ]

    async def parse_arguments(self):
        parts = self.command_line.split()
        if len(parts) != 2:
            raise ValueError("rinject <pid> <hexshell> (file-based shellcode not yet supported)")
        self.add_arg("pid", int(parts[0]))
        self.add_arg("hexshell", parts[1])

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class SshexecArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="host",
                type=ParameterType.String,
                description="Host (host or host:port)",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=1)],
            ),
            CommandParameter(
                name="username",
                type=ParameterType.String,
                description="SSH user",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=2)],
            ),
            CommandParameter(
                name="key_path",
                type=ParameterType.String,
                description="Private key path on the target",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=3)],
            ),
            CommandParameter(
                name="command",
                type=ParameterType.String,
                description="Command to run",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=4)],
            ),
        ]

    async def parse_arguments(self):
        parts = self.command_line.split()
        if len(parts) < 4:
            raise ValueError("sshexec <host[:port]> <user> <key-path> <cmd...>")
        self.add_arg("host", parts[0])
        self.add_arg("username", parts[1])
        self.add_arg("key_path", parts[2])
        self.add_arg("command", " ".join(parts[3:]))

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class ScriptArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="script",
                type=ParameterType.String,
                description="Script source",
                parameter_group_info=[ParameterGroupInfo(required=True)],
            )
        ]

    async def parse_arguments(self):
        if not self.command_line.strip():
            raise ValueError("a script is required")
        self.add_arg("script", self.command_line)

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class QueryArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="query",
                type=ParameterType.String,
                description="Query",
                parameter_group_info=[ParameterGroupInfo(required=True)],
            )
        ]

    async def parse_arguments(self):
        if not self.command_line.strip():
            raise ValueError("a query is required")
        self.add_arg("query", self.command_line.strip())

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class RangoonMacCommand(RangoonBasicCommand):
    attributes = CommandAttributes(
        supported_os=[SupportedOS.MacOS],
        builtin=False,
        load_only=False,
        suggested_command=True,
    )


# ---- cross-platform -----------------------------------------------------

class EnvCommand(RangoonBasicCommand):
    cmd = "env"
    help_cmd = "env"
    description = "Show environment variables."
    argument_class = NoArgs


class NetstatCommand(RangoonBasicCommand):
    cmd = "netstat"
    help_cmd = "netstat"
    description = "List network connections."
    argument_class = NoArgs


class InterfacesCommand(RangoonBasicCommand):
    cmd = "interfaces"
    help_cmd = "interfaces"
    description = "List network interfaces."
    argument_class = NoArgs


class RoutesCommand(RangoonBasicCommand):
    cmd = "routes"
    help_cmd = "routes"
    description = "Show the route table."
    argument_class = NoArgs


class DiskUsageCommand(RangoonBasicCommand):
    cmd = "disk_usage"
    help_cmd = "disk_usage"
    description = "Show filesystem usage."
    argument_class = NoArgs


class DefensesCommand(RangoonBasicCommand):
    cmd = "defenses"
    help_cmd = "defenses"
    description = "Inventory visible security tooling."
    argument_class = NoArgs


class CredsCommand(RangoonBasicCommand):
    cmd = "creds"
    help_cmd = "creds"
    description = "Show the Rangoon credential inventory."
    argument_class = NoArgs


class ShellCommand(RangoonBasicCommand):
    cmd = "shell"
    help_cmd = "shell <command line>"
    description = "Run a command line through /bin/sh -c."
    argument_class = CommandLineArgs


class ExecCommand(RangoonBasicCommand):
    cmd = "exec"
    help_cmd = "exec <program> [args...]"
    description = "Run an existing program directly."
    argument_class = ProgramArgs


class CatCommand(RangoonBasicCommand):
    cmd = "cat"
    help_cmd = "cat <path>"
    description = "Print a file's contents."
    argument_class = RequiredPathArgs


class RmCommand(RangoonBasicCommand):
    cmd = "rm"
    help_cmd = "rm <path>"
    description = "Remove a file or directory."
    argument_class = RequiredPathArgs


class FindCommand(RangoonBasicCommand):
    cmd = "find"
    help_cmd = "find [path] [pattern]"
    description = "Search filenames."
    argument_class = FindArgs


class ServiceStatusCommand(RangoonBasicCommand):
    cmd = "service_status"
    help_cmd = "service_status <name>"
    description = "Show a service's status."
    argument_class = NameArgs


class PortscanCommand(RangoonBasicCommand):
    cmd = "portscan"
    help_cmd = "portscan <host> <ports...>"
    description = "TCP connect scan."
    argument_class = PortscanArgs


class RportfwdCommand(RangoonBasicCommand):
    cmd = "rportfwd"
    help_cmd = "rportfwd <port> <host> <dport>"
    description = "Reverse port forward."
    argument_class = RportfwdArgs


class LinkTcpCommand(RangoonBasicCommand):
    cmd = "link_tcp"
    help_cmd = "link_tcp <port>"
    description = "Start a parent TCP link listener for child payloads."
    argument_class = PortArgs


class RespawntoCommand(RangoonBasicCommand):
    cmd = "rspawnto"
    help_cmd = "rspawnto <path> [args...]"
    description = "Set the sacrificial process for rspawn."
    argument_class = ProgramArgs


class RspawnCommand(RangoonBasicCommand):
    cmd = "rspawn"
    help_cmd = "rspawn"
    description = "Spawn the configured sacrificial process and inject the agent."
    argument_class = NoArgs


class SshexecCommand(RangoonBasicCommand):
    cmd = "sshexec"
    help_cmd = "sshexec <host[:port]> <user> <key-path> <cmd...>"
    description = "Run a command over SSH with a private key on the target."
    argument_class = SshexecArgs


# ---- macOS only ---------------------------------------------------------

class TccCommand(RangoonMacCommand):
    cmd = "tcc"
    help_cmd = "tcc"
    description = "Enumerate TCC permissions."
    argument_class = NoArgs


class KeychainCommand(RangoonMacCommand):
    cmd = "keychain"
    help_cmd = "keychain"
    description = "Inventory the keychain."
    argument_class = NoArgs


class KeychainFindCommand(RangoonMacCommand):
    cmd = "keychain_find"
    help_cmd = "keychain_find <service>"
    description = "Find keychain entries for a service."
    argument_class = NameArgs


class PsNetCommand(RangoonMacCommand):
    cmd = "ps_net"
    help_cmd = "ps_net"
    description = "List per-process network usage."
    argument_class = NoArgs


class PrivescCommand(RangoonMacCommand):
    cmd = "privesc"
    help_cmd = "privesc"
    description = "Run local privilege-escalation checks."
    argument_class = NoArgs


class PersistListCommand(RangoonMacCommand):
    cmd = "persist_list"
    help_cmd = "persist_list"
    description = "List installed Rangoon persistence."
    argument_class = NoArgs


class WifiCommand(RangoonMacCommand):
    cmd = "wifi"
    help_cmd = "wifi"
    description = "Show wireless interface information."
    argument_class = NoArgs


class BrowserHistoryCommand(RangoonMacCommand):
    cmd = "browser_history"
    help_cmd = "browser_history"
    description = "Show browser history artifacts."
    argument_class = NoArgs


class IdRsaCommand(RangoonMacCommand):
    cmd = "id_rsa"
    help_cmd = "id_rsa"
    description = "Look for SSH private keys."
    argument_class = NoArgs


class ClipboardCommand(RangoonMacCommand):
    cmd = "clipboard"
    help_cmd = "clipboard"
    description = "Read the pasteboard."
    argument_class = NoArgs


class SpotlightCommand(RangoonMacCommand):
    cmd = "spotlight"
    help_cmd = "spotlight <query>"
    description = "Query Spotlight."
    argument_class = QueryArgs


class JxaCommand(RangoonMacCommand):
    cmd = "jxa"
    help_cmd = "jxa <script>"
    description = "Run JavaScript for Automation."
    argument_class = ScriptArgs


class OsaCommand(RangoonMacCommand):
    cmd = "osa"
    help_cmd = "osa <script>"
    description = "Run AppleScript."
    argument_class = ScriptArgs


class AskpassCommand(RangoonMacCommand):
    cmd = "askpass"
    help_cmd = "askpass [text]"
    description = "Show a native password dialog."
    argument_class = ScriptArgs


# ---- file API commands --------------------------------------------------
# These commands transfer files through Mythic's file API: the operator
# attaches a file (File parameter) and the agent fetches it chunk by
# chunk, or the agent pushes files back as chunked downloads.


class FileAndPathArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="file",
                type=ParameterType.File,
                description="File to transfer",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=1)],
            ),
            CommandParameter(
                name="path",
                type=ParameterType.String,
                description="Remote destination path",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=2)],
            ),
        ]

    async def parse_arguments(self):
        raise ValueError("use the modal dialog to select a file and path")

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class DownloadArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="path",
                type=ParameterType.String,
                description="Remote file path",
                parameter_group_info=[ParameterGroupInfo(required=True)],
            )
        ]

    async def parse_arguments(self):
        if not self.command_line.strip():
            raise ValueError("a path is required")
        self.add_arg("path", self.command_line.strip())

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class FileAndArgsArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="file",
                type=ParameterType.File,
                description="Module file (.o / .wasm / binary / dylib)",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=1)],
            ),
            CommandParameter(
                name="arguments",
                type=ParameterType.String,
                default_value="",
                description="Arguments passed to the module",
                parameter_group_info=[ParameterGroupInfo(required=False, ui_position=2)],
            ),
        ]

    async def parse_arguments(self):
        raise ValueError("use the modal dialog to select a module file")

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class FileOnlyArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="file",
                type=ParameterType.File,
                description="File",
                parameter_group_info=[ParameterGroupInfo(required=True)],
            )
        ]

    async def parse_arguments(self):
        raise ValueError("use the modal dialog to select a file")

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class RinjectFileArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="pid",
                type=ParameterType.Number,
                description="Target process ID",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=1)],
            ),
            CommandParameter(
                name="file",
                type=ParameterType.File,
                description="Shellcode file",
                parameter_group_info=[ParameterGroupInfo(ui_position=2)],
            ),
            CommandParameter(
                name="hexshell",
                type=ParameterType.String,
                default_value="",
                description="Shellcode as hex (alternative to the file)",
                parameter_group_info=[ParameterGroupInfo(required=False, ui_position=3)],
            ),
        ]

    async def parse_arguments(self):
        parts = self.command_line.split()
        if len(parts) != 2:
            raise ValueError("rinject <pid> <hexshell>")
        self.add_arg("pid", int(parts[0]))
        self.add_arg("hexshell", parts[1])

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class UploadCommand(RangoonBasicCommand):
    cmd = "upload"
    help_cmd = "upload (modal: file + remote path)"
    description = "Upload an operator file to the target through the Mythic file API."
    argument_class = FileAndPathArgs


class DownloadCommand(RangoonBasicCommand):
    cmd = "download"
    help_cmd = "download <path>"
    description = "Download a remote file back to Mythic."
    argument_class = DownloadArgs


class BofCommand(RangoonBasicCommand):
    cmd = "bof"
    help_cmd = "bof (modal: .o file + args)"
    description = "Run a Rangoon BOF object in memory."
    argument_class = FileAndArgsArgs


class WasmCommand(RangoonBasicCommand):
    cmd = "wasm"
    help_cmd = "wasm (modal: .wasm file + args)"
    description = "Run a WASM module in the sandbox."
    argument_class = FileAndArgsArgs


class MachoCommand(RangoonBasicCommand):
    cmd = "macho"
    help_cmd = "macho (modal: binary + args)"
    description = "Load and run a Mach-O executable in memory."
    argument_class = FileAndArgsArgs


class DylibCommand(RangoonMacCommand):
    cmd = "dylib"
    help_cmd = "dylib (modal: .dylib file)"
    description = "Load a dynamic library in memory."
    argument_class = FileOnlyArgs


class ScreenshotCommand(RangoonMacCommand):
    cmd = "screenshot"
    help_cmd = "screenshot"
    description = "Capture the screen and return it to Mythic as a screenshot file."
    argument_class = NoArgs


class RinjectCommand(RangoonBasicCommand):
    cmd = "rinject"
    help_cmd = "rinject (modal: pid + shellcode file or hex)"
    description = "Inject shellcode into a process via file or hex literal."
    argument_class = RinjectFileArgs
