package tui

import (
	"bufio"
	"fmt"
	"net"
	neturl "net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"rangoon/internal/generator"
	"rangoon/internal/operatorapi"
)

type View int

const (
	ViewSessions View = iota
	ViewTasks
	ViewJobs
	ViewClients
	ViewHistory
	ViewAudit
	ViewListener
	ViewGenerate
)

type App struct {
	svc              operatorapi.Service
	apiURL           string
	listenerAddr     string
	selectedListener string
	view             View
	selected         int
	current          string
	historyFilter    string
	status           string
	lastEvent        operatorapi.ResultEvent
	oldState         *term.State
}

func New(svc operatorapi.Service, apiURL, listenerAddr string) *App {
	app := &App{
		svc:          svc,
		apiURL:       apiURL,
		listenerAddr: listenerAddr,
	}
	svc.AddResultHandler(func(ev operatorapi.ResultEvent) {
		app.lastEvent = ev
		app.status = fmt.Sprintf("result %s/%s received", ev.SessionID, ev.TaskID)
	})
	return app
}

func (a *App) Run() error {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}
	a.oldState = oldState
	defer term.Restore(int(os.Stdin.Fd()), oldState)
	fmt.Print("\x1b[?1049h\x1b[?25l")
	defer fmt.Print("\x1b[?25h\x1b[?1049l")

	for {
		a.draw()
		key, err := readKey()
		if err != nil {
			return err
		}
		if a.handleKey(key) {
			return nil
		}
	}
}

func readKey() (string, error) {
	var b [3]byte
	n, err := os.Stdin.Read(b[:1])
	if err != nil || n == 0 {
		return "", err
	}
	switch b[0] {
	case 3:
		return "ctrl-c", nil
	case 13, 10:
		return "enter", nil
	case 27:
		if _, err := os.Stdin.Read(b[1:3]); err != nil {
			return "esc", nil
		}
		switch string(b[:3]) {
		case "\x1b[A":
			return "up", nil
		case "\x1b[B":
			return "down", nil
		}
		return "esc", nil
	default:
		return string(b[0]), nil
	}
}

func (a *App) handleKey(key string) bool {
	switch key {
	case "q", "ctrl-c":
		return true
	case "1":
		a.view, a.selected = ViewSessions, 0
	case "2":
		a.view, a.selected = ViewTasks, 0
	case "3":
		a.view, a.selected = ViewJobs, 0
	case "4":
		a.view, a.selected = ViewClients, 0
	case "5":
		a.view, a.selected = ViewHistory, 0
	case "6":
		a.view, a.selected = ViewAudit, 0
	case "7":
		a.view, a.selected = ViewListener, 0
	case "8":
		a.view, a.selected = ViewGenerate, 0
	case "r":
		a.status = "refreshed"
	case "up", "k":
		if a.selected > 0 {
			a.selected--
		}
	case "down", "j":
		a.selected++
	case "enter":
		a.selectCurrent()
	case "e":
		a.enqueuePrompt()
	case "n":
		a.notePrompt()
	case "t":
		a.tagsPrompt()
	case "/":
		a.searchPrompt()
	case "b":
		if a.view == ViewGenerate {
			a.generatePrompt()
		}
	case "l":
		if a.view == ViewListener {
			a.addListenerPrompt()
		}
	case "x":
		if a.view == ViewListener {
			a.stopListenerPrompt()
		}
	}
	return false
}

func (a *App) draw() {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 || height <= 0 {
		width, height = 100, 30
	}
	var lines []string
	lines = append(lines, "Rangoon TUI  1:sessions 2:tasks 3:jobs 4:clients 5:history 6:audit 7:listeners 8:payloads  q:quit")
	lines = append(lines, fmt.Sprintf("api=%s listener=%s selected=%s current=%s status=%s", a.apiURL, a.listenerAddr, emptyDash(a.selectedListener), emptyDash(a.current), emptyDash(a.status)))
	lines = append(lines, strings.Repeat("-", width))
	lines = append(lines, a.viewLines(width, height-5)...)
	lines = append(lines, strings.Repeat("-", width))
	lines = append(lines, "keys: up/down or j/k move, enter select, l add listener, x stop listener, e task, n note, t tags, / search, b build, r refresh")

	var out strings.Builder
	out.WriteString("\x1b[H\x1b[2J")
	for i, line := range lines {
		if i >= height {
			break
		}
		out.WriteString(clip(line, width))
		out.WriteString("\r\n")
	}
	fmt.Print(out.String())
}

func (a *App) viewLines(width, maxRows int) []string {
	switch a.view {
	case ViewTasks:
		return a.taskLines(maxRows)
	case ViewJobs:
		return a.jobLines(maxRows)
	case ViewClients:
		return a.clientLines(maxRows)
	case ViewHistory:
		return a.historyLines(maxRows)
	case ViewAudit:
		return a.auditLines(maxRows)
	case ViewListener:
		return a.listenerLines()
	case ViewGenerate:
		return a.generateLines()
	default:
		return a.sessionLines(maxRows)
	}
}

func (a *App) sessionLines(maxRows int) []string {
	sessions := a.svc.Sessions()
	a.clampSelected(len(sessions))
	lines := []string{"Sessions", fmt.Sprintf("%-2s %-18s %-16s %-12s %-12s %-8s %s", "", "SESSION", "HOST", "USER", "OS/ARCH", "PID", "LAST SEEN")}
	for i, sess := range sessions {
		if len(lines) >= maxRows {
			break
		}
		marker := " "
		if i == a.selected {
			marker = ">"
		}
		host, user, osArch, pid := "", "", "", ""
		if sess.Meta != nil {
			host = sess.Meta.Hostname
			user = sess.Meta.Username
			osArch = sess.Meta.OS + "/" + sess.Meta.Arch
			pid = sess.Meta.PID
		}
		lines = append(lines, fmt.Sprintf("%-2s %-18s %-16s %-12s %-12s %-8s %s", marker, sess.ID, host, user, osArch, pid, time.Since(sess.LastSeen).Round(time.Second)))
	}
	return lines
}

func (a *App) taskLines(maxRows int) []string {
	if a.current == "" {
		a.selectSession()
	}
	lines := []string{"Current Session Tasks", "Select a session in view 1, then press enter. Press e to enqueue a task."}
	if a.current == "" {
		return lines
	}
	lines = append(lines, fmt.Sprintf("session=%s", a.current))
	lines = append(lines, fmt.Sprintf("%-6s %-10s %-10s %s", "ID", "STATE", "AGE", "CMD"))
	for _, task := range a.svc.TaskLog(a.current) {
		if len(lines) >= maxRows {
			break
		}
		ageFrom := task.QueuedAt
		if !task.DoneAt.IsZero() {
			ageFrom = task.DoneAt
		}
		lines = append(lines, fmt.Sprintf("%-6s %-10s %-10s %s %s", task.ID, task.State, time.Since(ageFrom).Round(time.Second), task.Cmd, strings.Join(task.Args, " ")))
	}
	return lines
}

func (a *App) jobLines(maxRows int) []string {
	lines := []string{"Queued/Running Jobs", fmt.Sprintf("%-18s %-6s %-10s %-10s %s", "SESSION", "TASK", "STATE", "AGE", "CMD")}
	for _, sess := range a.svc.Sessions() {
		for _, task := range a.svc.TaskLog(sess.ID) {
			if len(lines) >= maxRows {
				return lines
			}
			if task.State != operatorapi.TaskQueued && task.State != operatorapi.TaskSent && task.State != operatorapi.TaskRunning {
				continue
			}
			ageFrom := task.QueuedAt
			if !task.SentAt.IsZero() {
				ageFrom = task.SentAt
			}
			lines = append(lines, fmt.Sprintf("%-18s %-6s %-10s %-10s %s", sess.ID, task.ID, task.State, time.Since(ageFrom).Round(time.Second), task.Cmd))
		}
	}
	return lines
}

func (a *App) clientLines(maxRows int) []string {
	clients := a.svc.OperatorClients()
	lines := []string{"Operator API Clients", fmt.Sprintf("%-16s %-6s %-22s %-7s %-7s %-10s %s", "NAME", "ACTIVE", "REMOTE", "STREAM", "REQS", "LAST", "ENDPOINT")}
	for _, client := range clients {
		if len(lines) >= maxRows {
			break
		}
		lines = append(lines, fmt.Sprintf("%-16s %-6t %-22s %-7t %-7d %-10s %s", emptyDash(client.Name), client.Active, client.RemoteAddr, client.EventStream, client.Requests, time.Since(client.LastSeen).Round(time.Second), client.LastEndpoint))
	}
	return lines
}

func (a *App) historyLines(maxRows int) []string {
	lines := []string{"Session History", "Filter: " + emptyDash(a.historyFilter)}
	for _, sess := range a.svc.History() {
		if len(lines) >= maxRows {
			break
		}
		hay := strings.ToLower(sess.ID + " " + sess.Note + " " + strings.Join(sess.Tags, " "))
		if sess.Meta != nil {
			hay += strings.ToLower(" " + sess.Meta.Hostname + " " + sess.Meta.Username + " " + sess.Meta.OS + "/" + sess.Meta.Arch)
		}
		if a.historyFilter != "" && !strings.Contains(hay, strings.ToLower(a.historyFilter)) {
			continue
		}
		host, user, osArch := "", "", ""
		if sess.Meta != nil {
			host, user, osArch = sess.Meta.Hostname, sess.Meta.Username, sess.Meta.OS+"/"+sess.Meta.Arch
		}
		lines = append(lines, fmt.Sprintf("%-18s live=%-5t %-16s %-12s %-12s tags=%s note=%s", sess.ID, sess.Live, host, user, osArch, strings.Join(sess.Tags, ","), sess.Note))
	}
	return lines
}

func (a *App) auditLines(maxRows int) []string {
	lines := []string{"Audit Timeline", fmt.Sprintf("%-8s %-18s %-6s %-18s %s", "AGE", "TYPE", "TASK", "SESSION", "MESSAGE")}
	for _, ev := range a.svc.AuditEvents(maxRows - 2) {
		lines = append(lines, fmt.Sprintf("%-8s %-18s %-6s %-18s %s", time.Since(ev.At).Round(time.Second), ev.Type, ev.TaskID, ev.SessionID, ev.Message))
	}
	return lines
}

func (a *App) listenerLines() []string {
	health := a.svc.Health()
	lines := []string{
		"Listener / Server Status",
		"status: " + health.Status,
		"configured default: " + health.ListenerAddr,
		"operator API: " + a.apiURL,
		fmt.Sprintf("live sessions: %d", health.Sessions),
		"started: " + health.StartedAt.Format(time.RFC3339),
		"",
		"Listeners",
		fmt.Sprintf("%-2s %-14s %-17s %-10s %-18s %-30s %s", "", "NAME", "TYPE", "STATUS", "BIND", "PUBLIC URL", "ERROR"),
	}
	listeners := a.svc.Listeners()
	a.clampSelected(len(listeners))
	for i, listener := range listeners {
		marker := " "
		if i == a.selected {
			marker = ">"
		}
		lines = append(lines, fmt.Sprintf("%-2s %-14s %-17s %-10s %-18s %-30s %s", marker, listener.Name, listener.Type, listener.Status, listener.BindAddr, listener.PublicURL, listener.Error))
	}
	lines = append(lines, "")
	lines = append(lines, "Recommended flow: press l to add listener, enter to select it, then 8 and b to build payload.")
	lines = append(lines, "bind can be 0.0.0.0:8443; payload URL must be real IP/DNS like https://192.168.0.204:8443.")
	return lines
}

func (a *App) generateLines() []string {
	opts := generator.Defaults(a.listenerAddr, "<server-psk>")
	if listener, ok := a.selectedListenerInfo(); ok {
		opts.ListenAddr = listener.BindAddr
		opts.URL = listener.PublicURL
	}
	return []string{
		"Payload Generator",
		"Press b to build. Select a listener in view 7 first, or choose one during build.",
		"Build runs on this client machine from the Rangoon repo root.",
		"Selected listener: " + emptyDash(a.selectedListener),
		"Current defaults:",
		"os=" + opts.GOOS,
		"arch=" + opts.GOARCH,
		"sleep=" + opts.Sleep,
		"jitter=" + opts.Jitter,
		"url=" + opts.URL,
		"out=" + opts.OutDir,
	}
}

func (a *App) selectCurrent() {
	if a.view == ViewListener {
		listeners := a.svc.Listeners()
		if len(listeners) == 0 {
			a.status = "no listeners"
			return
		}
		a.clampSelected(len(listeners))
		a.selectedListener = listeners[a.selected].Name
		a.listenerAddr = listeners[a.selected].BindAddr
		a.status = "selected listener " + a.selectedListener
		return
	}
	a.selectSession()
}

func (a *App) selectSession() {
	sessions := a.svc.Sessions()
	if len(sessions) == 0 {
		a.status = "no sessions"
		return
	}
	a.clampSelected(len(sessions))
	a.current = sessions[a.selected].ID
	a.view = ViewTasks
	a.status = "selected " + a.current
}

func (a *App) enqueuePrompt() {
	if a.current == "" {
		a.selectSession()
	}
	if a.current == "" {
		return
	}
	line, err := a.prompt("task command", "sysinfo")
	if err != nil || strings.TrimSpace(line) == "" {
		return
	}
	fields := strings.Fields(line)
	id, err := a.svc.Enqueue(a.current, fields[0], fields[1:])
	if err != nil {
		a.status = "enqueue failed: " + err.Error()
		return
	}
	a.status = fmt.Sprintf("queued %s on %s", id, a.current)
}

func (a *App) notePrompt() {
	if a.current == "" {
		a.selectSession()
	}
	if a.current == "" {
		return
	}
	note, err := a.prompt("session note", "")
	if err != nil {
		return
	}
	if err := a.svc.SetSessionNote(a.current, note); err != nil {
		a.status = "note failed: " + err.Error()
		return
	}
	a.status = "note updated"
}

func (a *App) tagsPrompt() {
	if a.current == "" {
		a.selectSession()
	}
	if a.current == "" {
		return
	}
	raw, err := a.prompt("tags, space separated", "")
	if err != nil {
		return
	}
	if err := a.svc.SetSessionTags(a.current, strings.Fields(raw)); err != nil {
		a.status = "tags failed: " + err.Error()
		return
	}
	a.status = "tags updated"
}

func (a *App) searchPrompt() {
	raw, err := a.prompt("history filter", a.historyFilter)
	if err != nil {
		return
	}
	a.historyFilter = raw
	a.view = ViewHistory
}

func (a *App) generatePrompt() {
	opts := generator.Defaults(a.listenerAddr, a.svc.PSK())
	var err error
	listenerDefault := a.selectedListener
	if listenerDefault == "" {
		listenerDefault = firstRunningListenerName(a.svc.Listeners())
	}
	listenerName, err := a.prompt("listener name", listenerDefault)
	if err != nil {
		return
	}
	if listenerName != "" {
		listener, ok := listenerByName(a.svc.Listeners(), listenerName)
		if !ok {
			a.status = "no such listener: " + listenerName
			return
		}
		a.selectedListener = listener.Name
		a.listenerAddr = listener.BindAddr
		opts.ListenAddr = listener.BindAddr
		opts.URL = listener.PublicURL
		opts.TransportType = listener.Type
		if listener.Type == "https-mtls-beacon" {
			bundle, err := a.svc.AgentMTLSBundle()
			if err != nil {
				a.status = "mTLS bundle failed: " + err.Error()
				return
			}
			opts.ServerCertPEM = bundle.ServerCertPEM
			opts.ClientCertPEM = bundle.ClientCertPEM
			opts.ClientKeyPEM = bundle.ClientKeyPEM
		}
	}
	if opts.GOOS, err = a.prompt("target os", opts.GOOS); err != nil {
		return
	}
	if opts.GOARCH, err = a.prompt("target arch", opts.GOARCH); err != nil {
		return
	}
	if opts.Sleep, err = a.prompt("sleep seconds", opts.Sleep); err != nil {
		return
	}
	if opts.Jitter, err = a.prompt("jitter 0-1", opts.Jitter); err != nil {
		return
	}
	if opts.URL, err = a.prompt("payload url", opts.URL); err != nil {
		return
	}
	if opts.OutDir, err = a.prompt("output dir", opts.OutDir); err != nil {
		return
	}
	a.status = "building payload..."
	a.draw()
	res, err := generator.Build(opts)
	if err != nil {
		a.status = err.Error()
		return
	}
	if len(res.Warnings) > 0 {
		a.status = "built " + res.Path + " warning: " + res.Warnings[0]
		return
	}
	a.status = "built " + res.Path
}

func (a *App) addListenerPrompt() {
	name, err := a.prompt("listener name", "lab")
	if err != nil || name == "" {
		return
	}
	bindAddr, err := a.prompt("bind address", "0.0.0.0:8443")
	if err != nil || bindAddr == "" {
		return
	}
	transportType, err := a.prompt("transport type", "https-beacon")
	if err != nil || transportType == "" {
		return
	}
	publicURL, err := a.prompt("payload public URL", a.defaultPublicURL(transportType, bindAddr))
	if err != nil || publicURL == "" {
		return
	}
	if err := a.svc.AddListenerWithType(transportType, name, bindAddr, publicURL); err != nil {
		a.status = "listener add failed: " + err.Error()
		return
	}
	a.selectedListener = name
	a.listenerAddr = bindAddr
	a.status = "listener started: " + name
}

func (a *App) stopListenerPrompt() {
	listeners := a.svc.Listeners()
	if len(listeners) == 0 {
		a.status = "no listeners"
		return
	}
	a.clampSelected(len(listeners))
	name := listeners[a.selected].Name
	confirm, err := a.prompt("stop listener "+name+"? type yes", "no")
	if err != nil || confirm != "yes" {
		a.status = "stop canceled"
		return
	}
	if err := a.svc.StopListener(name); err != nil {
		a.status = "listener stop failed: " + err.Error()
		return
	}
	if a.selectedListener == name {
		a.selectedListener = ""
	}
	a.status = "listener stopped: " + name
}

func (a *App) selectedListenerInfo() (operatorapi.Listener, bool) {
	if a.selectedListener == "" {
		return operatorapi.Listener{}, false
	}
	return listenerByName(a.svc.Listeners(), a.selectedListener)
}

func listenerByName(listeners []operatorapi.Listener, name string) (operatorapi.Listener, bool) {
	for _, listener := range listeners {
		if listener.Name == name {
			return listener, true
		}
	}
	return operatorapi.Listener{}, false
}

func firstRunningListenerName(listeners []operatorapi.Listener) string {
	for _, listener := range listeners {
		if listener.Status == "running" {
			return listener.Name
		}
	}
	if len(listeners) > 0 {
		return listeners[0].Name
	}
	return ""
}

func (a *App) defaultPublicURL(transportType, bindAddr string) string {
	_, port, err := net.SplitHostPort(bindAddr)
	if err != nil {
		port = "8443"
	}
	host := "127.0.0.1"
	if parsed, err := neturl.Parse(a.apiURL); err == nil && parsed.Hostname() != "" {
		host = parsed.Hostname()
	}
	if host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	switch transportType {
	case "websocket-tls":
		return "wss://" + net.JoinHostPort(host, port)
	case "quic":
		return "quic://" + net.JoinHostPort(host, port)
	case "tcp-beacon", "tcp":
		return "tcp://" + net.JoinHostPort(host, port)
	default:
		return "https://" + net.JoinHostPort(host, port)
	}
}

func (a *App) prompt(label, def string) (string, error) {
	term.Restore(int(os.Stdin.Fd()), a.oldState)
	fmt.Print("\x1b[?25h")
	fmt.Printf("\r\n%s", label)
	if def != "" {
		fmt.Printf(" [%s]", def)
	}
	fmt.Print(": ")
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	fmt.Print("\x1b[?25l")
	_, _ = term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return "", err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def, nil
	}
	return line, nil
}

func (a *App) clampSelected(n int) {
	if n <= 0 {
		a.selected = 0
		return
	}
	if a.selected >= n {
		a.selected = n - 1
	}
	if a.selected < 0 {
		a.selected = 0
	}
}

func clip(s string, width int) string {
	if width <= 0 || len(s) <= width {
		return s
	}
	if width <= 3 {
		return s[:width]
	}
	return s[:width-3] + "..."
}

func emptyDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
