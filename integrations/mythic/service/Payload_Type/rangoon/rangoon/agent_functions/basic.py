import json

from mythic_container.MythicCommandBase import *


class NoArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = []

    async def parse_arguments(self):
        if self.command_line.strip():
            raise ValueError("This command does not take arguments")

    async def parse_dictionary(self, dictionary):
        if dictionary:
            raise ValueError("This command does not take arguments")


class PathArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="path",
                type=ParameterType.String,
                default_value=".",
                description="Path",
                parameter_group_info=[ParameterGroupInfo(required=False)],
            )
        ]

    async def parse_arguments(self):
        self.add_arg("path", self.command_line.strip() or ".")

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class RequiredPathArgs(PathArgs):
    async def parse_arguments(self):
        path = self.command_line.strip()
        if not path:
            raise ValueError("A path is required")
        self.add_arg("path", path)


class SleepArgs(TaskArguments):
    def __init__(self, command_line, **kwargs):
        super().__init__(command_line, **kwargs)
        self.args = [
            CommandParameter(
                name="seconds",
                type=ParameterType.Number,
                description="Sleep seconds",
                parameter_group_info=[ParameterGroupInfo(required=True, ui_position=1)],
            ),
            CommandParameter(
                name="jitter",
                type=ParameterType.Number,
                default_value=20,
                description="Jitter percentage",
                parameter_group_info=[ParameterGroupInfo(required=False, ui_position=2)],
            ),
        ]

    async def parse_arguments(self):
        parts = self.command_line.split()
        if len(parts) == 0 or len(parts) > 2:
            raise ValueError("sleep format: sleep <seconds> [jitter]")
        self.add_arg("seconds", int(parts[0]))
        if len(parts) == 2:
            self.add_arg("jitter", int(parts[1]))

    async def parse_dictionary(self, dictionary):
        self.load_args_from_dictionary(dictionary)


class RangoonBasicCommand(CommandBase):
    needs_admin = False
    version = 1
    author = "@rangoon"
    attackmapping = []
    script_only = False
    attributes = CommandAttributes(
        supported_os=[SupportedOS.Linux, SupportedOS.MacOS],
        builtin=False,
        load_only=False,
        suggested_command=True,
    )

    async def create_go_tasking(self, taskData: PTTaskMessageAllData) -> PTTaskCreateTaskingMessageResponse:
        response = PTTaskCreateTaskingMessageResponse(TaskID=taskData.Task.ID, Success=True)
        try:
            params = taskData.args.get_parameter_group_dictionary()
            response.DisplayParams = json.dumps(params, separators=(",", ":"))
        except Exception:
            pass
        return response

    async def process_response(self, task: PTTaskMessageAllData, response: any) -> PTTaskProcessResponseMessageResponse:
        return PTTaskProcessResponseMessageResponse(TaskID=task.Task.ID, Success=True)


class InfoCommand(RangoonBasicCommand):
    cmd = "info"
    help_cmd = "info"
    description = "Return Rangoon callback metadata."
    argument_class = NoArgs


class SysinfoCommand(RangoonBasicCommand):
    cmd = "sysinfo"
    help_cmd = "sysinfo"
    description = "Return system information."
    argument_class = NoArgs


class PwdCommand(RangoonBasicCommand):
    cmd = "pwd"
    help_cmd = "pwd"
    description = "Print working directory."
    argument_class = NoArgs


class WhoamiCommand(RangoonBasicCommand):
    cmd = "whoami"
    help_cmd = "whoami"
    description = "Print the current user, IDs, groups, and privilege label."
    argument_class = NoArgs


class PsCommand(RangoonBasicCommand):
    cmd = "ps"
    help_cmd = "ps"
    description = "List process information."
    argument_class = NoArgs


class ExitCommand(RangoonBasicCommand):
    cmd = "exit"
    help_cmd = "exit"
    description = "Stop the Rangoon callback."
    argument_class = NoArgs


class LsCommand(RangoonBasicCommand):
    cmd = "ls"
    help_cmd = "ls [path]"
    description = "List a directory."
    argument_class = PathArgs
    supported_ui_features = ["file_browser:list"]


class CdCommand(RangoonBasicCommand):
    cmd = "cd"
    help_cmd = "cd <path>"
    description = "Change working directory."
    argument_class = RequiredPathArgs


class SleepCommand(RangoonBasicCommand):
    cmd = "sleep"
    help_cmd = "sleep <seconds> [jitter]"
    description = "Change callback sleep and optional jitter."
    argument_class = SleepArgs
