package console

import (
	"fmt"
	"strings"
)

// moduleInfo describes one platform-specific implant module. Universal
// commands that work on every platform are NOT modules - they live in the
// general help text. This registry drives `modules`, `help <module>`,
// and `help macos`. Linux currently uses common commands only.
type moduleInfo struct {
	Name     string
	Usage    string
	Desc     string
	Category string // post-ex pillar
	OS       string // "darwin" | "linux"
}

var builtinModules = []moduleInfo{
	// macOS - core execution (darwin-native scripting bridge)
	{"jxa", "<script>", "JavaScript for Automation, in-memory (Cocoa bridge)", "core", "darwin"},
	{"osa", "<script>", "AppleScript, in-memory", "core", "darwin"},
	{"askpass", "[text]", "native password dialog (diskless)", "core", "darwin"},

	// macOS - pillar: host enumeration
	{"tcc", "", "TCC permission enumeration (user + system DB)", "enumeration", "darwin"},
	{"spotlight", "<query>", "whole-disk content search via mdfind", "enumeration", "darwin"},
	{"ps_net", "", "socket-to-process mapping (lsof)", "enumeration", "darwin"},
	{"screenshot", "", "screen capture", "enumeration", "darwin"},
	{"browser_history", "[base-dir]", "browser history (chrome/edge/brave/safari)", "enumeration", "darwin"},
	{"wifi", "[passwords]", "network services + SSIDs; opt-in password recovery", "enumeration", "darwin"},

	// macOS - pillar: privilege escalation
	{"privesc", "", "escalation checklist: SUID, launch items, PATH, sudo, SIP", "privesc", "darwin"},

	// macOS - pillar: credential dumping
	{"keychain", "", "keychain + item inventory (metadata)", "credentials", "darwin"},
	{"keychain_find", "<service>", "read one keychain item (may prompt)", "credentials", "darwin"},
	{"clipboard", "", "current pasteboard contents", "credentials", "darwin"},
	{"clipboard_watch", "[secs]", "watch pasteboard for changes (max 300)", "credentials", "darwin"},

	// macOS - pillar: lateral movement
	{"hostsweep", "<base-prefix|cidr>", "subnet host discovery (ping + arp)", "lateral", "darwin"},

	// macOS - pillar: persistence
	{"persist_shellrc", "<cmd>", "append stager to shell profiles", "persistence", "darwin"},
	{"persist_list", "", "inventory all persistence locations", "persistence", "darwin"},
}

// moduleHelp renders per-module help for `help <module>`.
func moduleHelp(name string) (string, bool) {
	var matches []moduleInfo
	for _, m := range builtinModules {
		if m.Name == name {
			matches = append(matches, m)
		}
	}
	if len(matches) == 0 {
		return "", false
	}
	var b strings.Builder
	for i, m := range matches {
		if i > 0 {
			fmt.Fprintln(&b)
		}
		usage := m.Name
		if m.Usage != "" {
			usage += " " + m.Usage
		}
		fmt.Fprintf(&b, "module: %s (platform: %s)\nusage:  %s\nwhat:   %s\npillar: %s",
			m.Name, m.OS, usage, m.Desc, m.Category)
	}
	fmt.Fprint(&b, "\nsee also: 'modules' for the platform module list")
	return b.String(), true
}

// renderModules lists platform modules. With a session OS filter only
// that platform's modules show (grouped by pillar); without a filter all
// platform modules show with their OS tag. Universal commands are not
// modules; renderModuleInventory includes those separately for operator help.
func renderModules(osFilter string) string {
	var b strings.Builder
	if osFilter != "" {
		if osFilter == "linux" {
			fmt.Fprintln(&b, "Linux")
			fmt.Fprintln(&b)
			fmt.Fprintln(&b, "There are no separate Linux-only commands right now. Use the common Help table.")
			return b.String()
		}
		fmt.Fprintf(&b, "%s\n\n", platformLabel(osFilter))
		fmt.Fprintln(&b, "Command              Description                                  Usage")
	} else {
		fmt.Fprintln(&b, "Platform modules")
		fmt.Fprintln(&b)
		fmt.Fprintln(&b, "Command              Description                                  Usage")
	}

	count := 0
	for _, m := range builtinModules {
		if osFilter != "" && m.OS != osFilter {
			continue
		}
		count++
		usage := m.Name
		if m.Usage != "" {
			usage += " " + m.Usage
		}
		if osFilter == "" {
			fmt.Fprintf(&b, "%-20s %-44s %s (%s)\n", m.Name, m.Desc, usage, platformLabel(m.OS))
		} else {
			fmt.Fprintf(&b, "%-20s %-44s %s\n", m.Name, m.Desc, usage)
		}
	}
	if count == 0 {
		fmt.Fprintf(&b, "No platform-specific commands for %s.\n", platformLabel(osFilter))
	}
	return b.String()
}

func renderModuleInventory() string {
	var b strings.Builder
	fmt.Fprintln(&b, "Help")
	fmt.Fprintln(&b)
	fmt.Fprintln(&b, "Command              Description                                  Usage")
	fmt.Fprint(&b, universalSessionCommandsText)
	fmt.Fprintln(&b)
	fmt.Fprintln(&b)
	fmt.Fprint(&b, renderModules("darwin"))
	fmt.Fprintln(&b)
	return b.String()
}

func platformLabel(os string) string {
	switch os {
	case "darwin":
		return "macOS (darwin)"
	case "linux":
		return "Linux (linux)"
	default:
		if os == "" {
			return "all platforms"
		}
		return os
	}
}

const universalSessionCommandsText = `cd                   change remote working directory               cd <path>
pwd                  show remote working directory                 pwd
ls                   list remote directory                         ls [path]
find                 search remote filenames                       find <path> [glob]
read                 read remote file as base64                    read <path>
write                write base64 data to remote file              write <remote> <b64data>
rm                   remove remote file or directory               rm <path>
download             download remote file to operator              download <remote> [local]
upload               upload local file to remote host              upload <local> <remote>
get                  remote host downloads URL to file             get <url> <remote-path>
info / sysinfo       host, user, OS, process metadata              info
whoami               show current user and privilege              whoami
ps / processes       process list                                  ps
env                  environment variables                         env
disk_usage           filesystem usage                              disk_usage
service_status       service status using system tools             service_status <name>
defenses             visible security tooling inventory            defenses
exec                 run existing program on Beacon host           exec <prog> [args...]
shell                run command through /bin/sh -c                shell <cmdline>
wasm                 run local WASM file in sandbox                wasm <file.wasm> [args...]
bof                  run local BOF .o file                         bof <file.o> [args...]
sleep                change beacon interval                        sleep <sec> [jitter 0-100%]
rspawnto             show or set the spawn target                    rspawnto [/bin/sleep 9000]
rspawn               spawn target + inject agent into it            rspawn
rinject              inject shellcode into an existing process      rinject <pid> <file | hex:>
kill                 task the agent to exit                        kill
netstat              network connections                           netstat
interfaces           network interface inventory                   interfaces
routes               route table                                   routes
portscan             TCP connect scan                              portscan <host> <ports...>
socks                SOCKS5 tunnel through current session         socks [port] / socks stop
rportfwd             reverse port forward                          rportfwd <port> <host> <dport>
sshexec              run command over SSH with private key         sshexec <host[:port]> <user> <key-path> <cmd...>
creds                credential inventory                          creds`
