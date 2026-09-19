package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"rangoon/internal/generator"
	"rangoon/internal/operatorapi"
	"rangoon/internal/operatorclient"
)

const maxUIWASMBytes = 8 << 20
const maxUIMachOBytes = 32 << 20 // 32 MiB for Mach-O payloads

type UIApp struct {
	ctx          context.Context
	mu           sync.Mutex
	buildMu      sync.Mutex
	client       *operatorclient.Client
	apiURL       string
	clientName   string
	listenerAddr string
	stateDir     string
	repoRoot     string
}

type ConnectRequest struct {
	URL          string `json:"url"`
	StateDir     string `json:"state_dir"`
	TokenFile    string `json:"token_file"`
	Token        string `json:"token"`
	Password     string `json:"password"`
	PasswordFile string `json:"password_file"`
	CAFile       string `json:"ca_file"`
	ClientName   string `json:"client_name"`
	ListenerAddr string `json:"listener_addr"`
}

type Snapshot struct {
	Connected bool                         `json:"connected"`
	APIURL    string                       `json:"api_url"`
	Health    operatorapi.Health           `json:"health"`
	Sessions  []operatorapi.Session        `json:"sessions"`
	Listeners []operatorapi.Listener       `json:"listeners"`
	Clients   []operatorapi.OperatorClient `json:"clients"`
	Audit     []operatorapi.AuditEvent     `json:"audit"`
	At        time.Time                    `json:"at"`
}

type QueueResponse struct {
	TaskID string `json:"task_id,omitempty"`
	Local  bool   `json:"local,omitempty"`
	Output string `json:"output,omitempty"`
}

type ProxyCommandResponse struct {
	Output   string `json:"output"`
	Proxy    string `json:"proxy"`
	Runner   string `json:"runner"`
	ExitCode int    `json:"exit_code"`
	TimedOut bool   `json:"timed_out,omitempty"`
}

type DownloadRecord = operatorapi.DownloadRecord
type UploadRecord = operatorapi.UploadRecord
type ProxyPivot = operatorapi.ProxyPivot

// ScriptManifest supports both WASM and Mach-O payloads
type ScriptManifest struct {
	Path        string                  `json:"path"`
	Name        string                  `json:"name"`
	Version     string                  `json:"version,omitempty"`
	Description string                  `json:"description,omitempty"`
	Commands    []ScriptManifestCommand `json:"commands"`
}

type ScriptManifestCommand struct {
	Name        string `json:"name"`
	Usage       string `json:"usage,omitempty"`
	Description string `json:"description,omitempty"`
	WASM        string `json:"wasm,omitempty"`
	// Object is kept only to migrate older manifests to BOF at load time.
	Object string   `json:"object,omitempty"`
	BOF    string   `json:"bof,omitempty"`
	Dylib  string   `json:"dylib,omitempty"`
	Macho  string   `json:"macho,omitempty"`
	Args   []string `json:"args,omitempty"`
}

// Backward compatibility aliases
type WASMManifest = ScriptManifest
type WASMManifestCommand = ScriptManifestCommand

type GenerateRequest struct {
	ListenerName string `json:"listener_name"`
	Type         string `json:"type"`
	GOOS         string `json:"goos"`
	GOARCH       string `json:"goarch"`
	Sleep        string `json:"sleep"`
	Jitter       string `json:"jitter"`
	URL          string `json:"url"`
	OutDir       string `json:"out_dir"`
	OutputName   string `json:"output_name"`
}

type GenerateResponse struct {
	Path     string   `json:"path"`
	GOOS     string   `json:"goos"`
	GOARCH   string   `json:"goarch"`
	Sleep    string   `json:"sleep"`
	Jitter   string   `json:"jitter"`
	URL      string   `json:"url"`
	Warnings []string `json:"warnings,omitempty"`
}

func NewUIApp() *UIApp {
	return &UIApp{repoRoot: findRepoRoot()}
}

func (a *UIApp) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *UIApp) Connect(req ConnectRequest) (Snapshot, error) {
	apiURL := strings.TrimSpace(req.URL)
	if apiURL == "" {
		apiURL = "https://127.0.0.1:9443"
	}
	stateDir := strings.TrimSpace(req.StateDir)
	if stateDir == "" {
		stateDir = "server-state"
	}
	caFile := strings.TrimSpace(req.CAFile)
	if caFile == "" {
		caFile = filepath.Join(stateDir, "server.crt")
	}

	token, err := readSecret(req.Token, req.TokenFile, filepath.Join(stateDir, "operator-token"))
	if err != nil {
		return Snapshot{}, err
	}
	password, err := readSecret(req.Password, req.PasswordFile, "")
	if err != nil {
		return Snapshot{}, err
	}
	if password != "" {
		token = ""
	}

	client, err := operatorclient.New(apiURL, token, caFile)
	if err != nil {
		return Snapshot{}, err
	}
	client.SetUserAgent("rangoon-ui")
	client.SetName(req.ClientName)
	if token == "" {
		if password == "" {
			return Snapshot{}, fmt.Errorf("password or token is required")
		}
		if err := client.Login(password); err != nil {
			return Snapshot{}, err
		}
	}

	a.mu.Lock()
	a.client = client
	a.apiURL = apiURL
	a.clientName = strings.TrimSpace(req.ClientName)
	a.stateDir = stateDir
	a.listenerAddr = strings.TrimSpace(req.ListenerAddr)
	if a.listenerAddr == "" {
		a.listenerAddr = client.ListenerAddr()
	}
	if a.listenerAddr == "" {
		a.listenerAddr = "127.0.0.1:8443"
	}
	a.mu.Unlock()

	client.AddResultHandler(func(ev operatorapi.ResultEvent) {
		a.mu.Lock()
		active := a.client == client
		a.mu.Unlock()
		if active && a.ctx != nil {
			wailsruntime.EventsEmit(a.ctx, "rangoon:result", ev)
		}
	})

	return a.Snapshot()
}

func (a *UIApp) Disconnect() Snapshot {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.client = nil
	return Snapshot{Connected: false, At: time.Now()}
}

func (a *UIApp) Snapshot() (Snapshot, error) {
	client, apiURL := a.currentClient()
	if client == nil {
		return Snapshot{Connected: false, At: time.Now()}, nil
	}
	return Snapshot{
		Connected: true,
		APIURL:    apiURL,
		Health:    client.Health(),
		Sessions:  mergedSessions(client.Sessions(), client.History()),
		Listeners: client.Listeners(),
		Clients:   client.OperatorClients(),
		Audit:     client.AuditEvents(100),
		At:        time.Now(),
	}, nil
}

func mergedSessions(live, history []operatorapi.Session) []operatorapi.Session {
	seen := make(map[string]operatorapi.Session, len(live)+len(history))
	for _, sess := range history {
		if sess.ID == "" {
			continue
		}
		sess.Live = false
		seen[sess.ID] = sess
	}
	for _, sess := range live {
		if sess.ID == "" {
			continue
		}
		seen[sess.ID] = sess
	}
	out := make([]operatorapi.Session, 0, len(seen))
	for _, sess := range seen {
		out = append(out, sess)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Live != out[j].Live {
			return out[i].Live
		}
		return out[i].LastSeen.After(out[j].LastSeen)
	})
	return out
}

func (a *UIApp) TaskLog(sessionID string) ([]operatorapi.Task, error) {
	client, _ := a.currentClient()
	if client == nil {
		return nil, fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil, fmt.Errorf("session is required")
	}
	return client.TaskLog(sessionID), nil
}

func (a *UIApp) Results(sessionID string) ([]operatorapi.ResultEvent, error) {
	client, _ := a.currentClient()
	if client == nil {
		return nil, fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil, fmt.Errorf("session is required")
	}
	events, err := client.ResultsWithError(sessionID)
	if err == nil {
		return events, nil
	}
	if fallback := a.localResults(sessionID); len(fallback) > 0 {
		return fallback, nil
	}
	return nil, err
}

func (a *UIApp) TerminalLog(sessionID string) ([]operatorapi.OperatorCommandEvent, error) {
	client, _ := a.currentClient()
	if client == nil {
		return nil, fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil, fmt.Errorf("session is required")
	}
	events, err := client.TerminalLogWithError(sessionID)
	if err == nil {
		return events, nil
	}
	if fallback := a.localTerminalLog(sessionID); len(fallback) > 0 {
		return fallback, nil
	}
	return nil, err
}

func (a *UIApp) CancelTask(sessionID, taskID string) error {
	client, _ := a.currentClient()
	if client == nil {
		return fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	taskID = strings.TrimSpace(taskID)
	if sessionID == "" || taskID == "" {
		return fmt.Errorf("session and task are required")
	}
	return client.CancelTask(sessionID, taskID)
}

func (a *UIApp) StartSocks(sessionID string, port int) (string, error) {
	client, _ := a.currentClient()
	if client == nil {
		return "", fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return "", fmt.Errorf("select a session first")
	}
	if port == 0 {
		port = 1080
	}
	return client.StartSocks(sessionID, port)
}

func (a *UIApp) StopSocks() bool {
	client, _ := a.currentClient()
	if client == nil {
		return false
	}
	return client.StopSocks()
}

func (a *UIApp) Proxies() ([]ProxyPivot, error) {
	client, _ := a.currentClient()
	if client == nil {
		return nil, fmt.Errorf("not connected")
	}
	return client.ProxiesWithError()
}

func (a *UIApp) RunProxyCommand(line string) (ProxyCommandResponse, error) {
	client, _ := a.currentClient()
	if client == nil {
		return ProxyCommandResponse{}, fmt.Errorf("not connected")
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return ProxyCommandResponse{}, fmt.Errorf("command is empty")
	}
	proxychains, ok := findProxychains()
	if !ok {
		return ProxyCommandResponse{}, fmt.Errorf("proxychains4/proxychains not found in PATH")
	}
	proxyAddr, _ := activeSocksProxyAddr(client)

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	shell, args := proxyCommandShell(line, proxychains)
	if shell == "" {
		return ProxyCommandResponse{}, fmt.Errorf("proxy terminal is not supported on %s", runtime.GOOS)
	}
	cmd := exec.CommandContext(ctx, shell, args...)
	cmd.Env = proxychainsCommandEnv(os.Environ())
	out, runErr := cmd.CombinedOutput()
	resp := ProxyCommandResponse{
		Output: strings.TrimRight(string(out), "\n"),
		Proxy:  proxyAddr,
		Runner: "proxychains",
	}
	if ctx.Err() == context.DeadlineExceeded {
		resp.ExitCode = -1
		resp.TimedOut = true
		return resp, nil
	}
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			resp.ExitCode = exitErr.ExitCode()
			return resp, nil
		}
		return resp, runErr
	}
	return resp, nil
}

func (a *UIApp) QueueCommand(sessionID, line string) (QueueResponse, error) {
	client, _ := a.currentClient()
	if client == nil {
		return QueueResponse{}, fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	line = strings.TrimSpace(line)
	if sessionID == "" {
		return QueueResponse{}, fmt.Errorf("select a session first")
	}
	if line == "" {
		return QueueResponse{}, fmt.Errorf("command is empty")
	}
	if out, ok := localCommandHelp(line); ok {
		return QueueResponse{Local: true, Output: out}, nil
	}
	cmd, args := splitCommandLine(line)
	if cmd == "" {
		return QueueResponse{}, fmt.Errorf("command is empty")
	}
	if cmd == "kill" || cmd == "die" || cmd == "exit" || cmd == "quit" {
		cmd = "die"
		args = nil
	}
	if cmd == "rspawnto" && len(args) == 1 && args[0] == "show" {
		args = nil
	}
	if cmd == "wasm" {
		if len(args) == 0 {
			return QueueResponse{}, fmt.Errorf("usage: wasm <local-file.wasm> [args...]")
		}
		module, err := os.ReadFile(args[0])
		if err != nil {
			return QueueResponse{}, fmt.Errorf("wasm: local read failed: %w", err)
		}
		if len(module) > maxUIWASMBytes {
			return QueueResponse{}, fmt.Errorf("wasm: local file too large: %d bytes > %d bytes", len(module), maxUIWASMBytes)
		}
		args = append([]string{base64.StdEncoding.EncodeToString(module)}, args[1:]...)
	}
	if cmd == "macho" {
		if len(args) == 0 {
			return QueueResponse{}, fmt.Errorf("usage: macho <local-file> [args...]")
		}
		payload, err := os.ReadFile(args[0])
		if err != nil {
			return QueueResponse{}, fmt.Errorf("macho: local read failed: %w", err)
		}
		if len(payload) > maxUIMachOBytes {
			return QueueResponse{}, fmt.Errorf("macho: local file too large: %d bytes > %d bytes", len(payload), maxUIMachOBytes)
		}
		args = append([]string{base64.StdEncoding.EncodeToString(payload)}, args[1:]...)
	}
	if cmd == "object" {
		return QueueResponse{}, fmt.Errorf("object command was removed; use: bof <local-file.o> [args...]")
	}
	if cmd == "bof" {
		if len(args) == 0 {
			return QueueResponse{}, fmt.Errorf("usage: bof <local-file.o> [args...]")
		}
		payload, err := os.ReadFile(args[0])
		if err != nil {
			return QueueResponse{}, fmt.Errorf("bof: local read failed: %w", err)
		}
		if len(payload) > maxUIMachOBytes {
			return QueueResponse{}, fmt.Errorf("bof: local file too large: %d bytes > %d bytes", len(payload), maxUIMachOBytes)
		}
		argB64 := ""
		if len(args) > 1 {
			argB64 = base64.StdEncoding.EncodeToString([]byte(strings.Join(args[1:], " ")))
		}
		args = []string{base64.StdEncoding.EncodeToString(payload), argB64}
	}
	if cmd == "dylib" {
		if len(args) == 0 {
			return QueueResponse{}, fmt.Errorf("usage: dylib <local-file.dylib>")
		}
		payload, err := os.ReadFile(args[0])
		if err != nil {
			return QueueResponse{}, fmt.Errorf("dylib: local read failed: %w", err)
		}
		if len(payload) > maxUIMachOBytes {
			return QueueResponse{}, fmt.Errorf("dylib: local file too large: %d bytes > %d bytes", len(payload), maxUIMachOBytes)
		}
		args = []string{base64.StdEncoding.EncodeToString(payload)}
	}
	if cmd == "screenshot" {
		return QueueResponse{}, fmt.Errorf("%s needs UI file handling; use read/write or the CLI for now", cmd)
	}
	taskID, err := client.Enqueue(sessionID, cmd, args)
	if err != nil {
		return QueueResponse{}, err
	}
	return QueueResponse{TaskID: taskID}, nil
}

func activeSocksProxyAddr(client *operatorclient.Client) (string, error) {
	proxies, err := client.ProxiesWithError()
	if err != nil {
		return "", err
	}
	for _, proxy := range proxies {
		if strings.EqualFold(proxy.Type, "socks5") && strings.EqualFold(proxy.Status, "running") && strings.TrimSpace(proxy.BindAddr) != "" {
			return strings.TrimSpace(proxy.BindAddr), nil
		}
	}
	return "", fmt.Errorf("no active SOCKS pivot")
}

func proxyCommandShell(line, proxychains string) (string, []string) {
	if runtime.GOOS == "windows" {
		return "", nil
	}
	return proxychains, []string{"/bin/sh", "-lc", line}
}

func proxychainsCommandEnv(env []string) []string {
	blocked := map[string]bool{
		"all_proxy":     true,
		"http_proxy":    true,
		"https_proxy":   true,
		"ftp_proxy":     true,
		"no_proxy":      true,
		"rangoon_socks": true,
	}
	out := make([]string, 0, len(env))
	for _, item := range env {
		key, _, ok := strings.Cut(item, "=")
		if !ok {
			out = append(out, item)
			continue
		}
		if blocked[strings.ToLower(key)] {
			continue
		}
		out = append(out, item)
	}
	return out
}

func findProxychains() (string, bool) {
	for _, name := range []string{"proxychains4", "proxychains"} {
		path, err := exec.LookPath(name)
		if err == nil {
			return path, true
		}
	}
	return "", false
}

func (a *UIApp) QueueDownload(sessionID, remotePath, _ string) (DownloadRecord, error) {
	client, _ := a.currentClient()
	if client == nil {
		return DownloadRecord{}, fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	remotePath = strings.TrimSpace(remotePath)
	if sessionID == "" {
		return DownloadRecord{}, fmt.Errorf("select a session first")
	}
	if remotePath == "" {
		return DownloadRecord{}, fmt.Errorf("usage: download <remote-path>")
	}
	return client.QueueDownload(sessionID, remotePath, "")
}

func (a *UIApp) QueueUpload(sessionID, localPath, remotePath string) (UploadRecord, error) {
	client, _ := a.currentClient()
	if client == nil {
		return UploadRecord{}, fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	localPath = strings.TrimSpace(localPath)
	remotePath = strings.TrimSpace(remotePath)
	if sessionID == "" {
		return UploadRecord{}, fmt.Errorf("select a session first")
	}
	if localPath == "" {
		return UploadRecord{}, fmt.Errorf("usage: upload <local-path> [remote-path]")
	}
	if remotePath == "" {
		remotePath = filepath.Base(localPath)
	}
	data, err := os.ReadFile(localPath)
	if err != nil {
		return UploadRecord{}, err
	}
	return client.QueueUpload(sessionID, filepath.Base(localPath), remotePath, data, "")
}

func (a *UIApp) Downloads() []DownloadRecord {
	client, _ := a.currentClient()
	if client == nil {
		return nil
	}
	return client.Downloads()
}

func (a *UIApp) Uploads() []UploadRecord {
	client, _ := a.currentClient()
	if client == nil {
		return nil
	}
	return client.Uploads()
}

func (a *UIApp) DeleteDownload(key string) error {
	client, _ := a.currentClient()
	if client == nil {
		return fmt.Errorf("not connected")
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return fmt.Errorf("download ID is required")
	}
	return client.DeleteDownload(key)
}

func (a *UIApp) DeleteUpload(key string) error {
	client, _ := a.currentClient()
	if client == nil {
		return fmt.Errorf("not connected")
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return fmt.Errorf("upload ID is required")
	}
	return client.DeleteUpload(key)
}

func (a *UIApp) SyncDownload(downloadID string) (string, error) {
	client, _ := a.currentClient()
	if client == nil {
		return "", fmt.Errorf("not connected")
	}
	downloadID = strings.TrimSpace(downloadID)
	if downloadID == "" {
		return "", fmt.Errorf("download ID is required")
	}
	var rec DownloadRecord
	for _, item := range client.Downloads() {
		if item.ID == downloadID {
			rec = item
			break
		}
	}
	if rec.ID == "" {
		return "", fmt.Errorf("download %s not found", downloadID)
	}
	defaultDir := filepath.Join(a.repoRoot, "downloads", shortForPath(rec.SessionID))
	_ = os.MkdirAll(defaultDir, 0o755)
	path := filepath.Join(defaultDir, safeLocalFilename(rec.Name))
	if a.ctx != nil {
		selected, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
			Title:            "Sync Download",
			DefaultDirectory: defaultDir,
			DefaultFilename:  safeLocalFilename(rec.Name),
		})
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(selected) == "" {
			return "", fmt.Errorf("sync cancelled")
		}
		path = selected
	}
	data, err := client.DownloadFile(downloadID)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}
	return filepath.Clean(path), nil
}

func (a *UIApp) LogTerminalCommand(sessionID, line, lineType string) error {
	client, _ := a.currentClient()
	if client == nil {
		return fmt.Errorf("not connected")
	}
	if strings.TrimSpace(line) == "" {
		return nil
	}
	a.mu.Lock()
	operator := a.clientName
	a.mu.Unlock()
	ev := operatorapi.OperatorCommandEvent{
		At:        time.Now(),
		Operator:  operator,
		SessionID: strings.TrimSpace(sessionID),
		Line:      line,
		LineType:  strings.TrimSpace(lineType),
		Source:    "rangoon-ui",
	}
	if err := client.LogOperatorCommandWithError(ev); err != nil {
		a.appendLocalTerminalLog(ev)
		return nil
	}
	return nil
}

func (a *UIApp) QueueWASMModule(sessionID, modulePath string, args []string) (QueueResponse, error) {
	client, _ := a.currentClient()
	if client == nil {
		return QueueResponse{}, fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	modulePath = strings.TrimSpace(modulePath)
	if sessionID == "" {
		return QueueResponse{}, fmt.Errorf("select a session first")
	}
	if modulePath == "" {
		return QueueResponse{}, fmt.Errorf("wasm module path is required")
	}
	module, err := os.ReadFile(modulePath)
	if err != nil {
		return QueueResponse{}, fmt.Errorf("wasm: local read failed: %w", err)
	}
	if len(module) > maxUIWASMBytes {
		return QueueResponse{}, fmt.Errorf("wasm: local file too large: %d bytes > %d bytes", len(module), maxUIWASMBytes)
	}
	taskArgs := append([]string{base64.StdEncoding.EncodeToString(module)}, args...)
	taskID, err := client.Enqueue(sessionID, "wasm", taskArgs)
	if err != nil {
		return QueueResponse{}, err
	}
	return QueueResponse{TaskID: taskID}, nil
}

func (a *UIApp) QueueMachOModule(sessionID, modulePath string, args []string) (QueueResponse, error) {
	client, _ := a.currentClient()
	if client == nil {
		return QueueResponse{}, fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	modulePath = strings.TrimSpace(modulePath)
	if sessionID == "" {
		return QueueResponse{}, fmt.Errorf("select a session first")
	}
	if modulePath == "" {
		return QueueResponse{}, fmt.Errorf("macho path is required")
	}
	module, err := os.ReadFile(modulePath)
	if err != nil {
		return QueueResponse{}, fmt.Errorf("macho: local read failed: %w", err)
	}
	if len(module) > maxUIMachOBytes {
		return QueueResponse{}, fmt.Errorf("macho: local file too large: %d bytes > %d bytes", len(module), maxUIMachOBytes)
	}
	taskArgs := append([]string{base64.StdEncoding.EncodeToString(module)}, args...)
	taskID, err := client.Enqueue(sessionID, "macho", taskArgs)
	if err != nil {
		return QueueResponse{}, err
	}
	return QueueResponse{TaskID: taskID}, nil
}

func (a *UIApp) QueueDylibModule(sessionID, modulePath string) (QueueResponse, error) {
	client, _ := a.currentClient()
	if client == nil {
		return QueueResponse{}, fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	modulePath = strings.TrimSpace(modulePath)
	if sessionID == "" {
		return QueueResponse{}, fmt.Errorf("select a session first")
	}
	if modulePath == "" {
		return QueueResponse{}, fmt.Errorf("dylib path is required")
	}
	module, err := os.ReadFile(modulePath)
	if err != nil {
		return QueueResponse{}, fmt.Errorf("dylib: local read failed: %w", err)
	}
	if len(module) > maxUIMachOBytes {
		return QueueResponse{}, fmt.Errorf("dylib: local file too large: %d bytes > %d bytes", len(module), maxUIMachOBytes)
	}
	taskArgs := []string{base64.StdEncoding.EncodeToString(module)}
	taskID, err := client.Enqueue(sessionID, "dylib", taskArgs)
	if err != nil {
		return QueueResponse{}, err
	}
	return QueueResponse{TaskID: taskID}, nil
}

func (a *UIApp) QueueBOFModule(sessionID, modulePath string, args []string) (QueueResponse, error) {
	client, _ := a.currentClient()
	if client == nil {
		return QueueResponse{}, fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	modulePath = strings.TrimSpace(modulePath)
	if sessionID == "" {
		return QueueResponse{}, fmt.Errorf("select a session first")
	}
	if modulePath == "" {
		return QueueResponse{}, fmt.Errorf("bof object path is required")
	}
	module, err := os.ReadFile(modulePath)
	if err != nil {
		return QueueResponse{}, fmt.Errorf("bof: local read failed: %w", err)
	}
	if len(module) > maxUIMachOBytes {
		return QueueResponse{}, fmt.Errorf("bof: local file too large: %d bytes > %d bytes", len(module), maxUIMachOBytes)
	}
	argB64 := ""
	if len(args) > 0 {
		argB64 = base64.StdEncoding.EncodeToString([]byte(strings.Join(args, " ")))
	}
	taskArgs := []string{base64.StdEncoding.EncodeToString(module), argB64}
	taskID, err := client.Enqueue(sessionID, "bof", taskArgs)
	if err != nil {
		return QueueResponse{}, err
	}
	return QueueResponse{TaskID: taskID}, nil
}

func (a *UIApp) SelectScriptFile() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("ui context not ready")
	}
	defaultDir := filepath.Join(a.repoRoot, "wasm_script")
	if _, err := os.Stat(defaultDir); err != nil {
		defaultDir = a.repoRoot
	}
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title:            "Load Script Manifest or Module",
		DefaultDirectory: defaultDir,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Rangoon scripts (*.json, *.wasm, *.o, *.dylib)", Pattern: "*.json;*.wasm;*.o;*.dylib"},
			{DisplayName: "JSON manifests (*.json)", Pattern: "*.json"},
			{DisplayName: "WASM modules (*.wasm)", Pattern: "*.wasm"},
			{DisplayName: "BOF object files (*.o)", Pattern: "*.o"},
			{DisplayName: "Dylibs (*.dylib)", Pattern: "*.dylib"},
			{DisplayName: "All files (*.*)", Pattern: "*.*"},
		},
	})
}

func (a *UIApp) LoadWASMManifest(path string) (ScriptManifest, error) {
	return a.LoadScriptManifest(path)
}

func (a *UIApp) LoadScriptManifest(path string) (ScriptManifest, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return ScriptManifest{}, fmt.Errorf("manifest or module path is required")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return ScriptManifest{}, err
	}
	abs = filepath.Clean(abs)
	ext := strings.ToLower(filepath.Ext(abs))

	switch ext {
	case ".wasm":
		name := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
		return ScriptManifest{
			Path:        abs,
			Name:        name,
			Description: "Single sandboxed WASI module",
			Commands: []ScriptManifestCommand{{
				Name:        sanitizeWASMCommandName(name),
				Usage:       sanitizeWASMCommandName(name) + " [args...]",
				Description: "Run " + filepath.Base(abs) + " in the WASM sandbox",
				WASM:        abs,
			}},
		}, nil

	case ".o":
		name := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
		return ScriptManifest{
			Path:        abs,
			Name:        name,
			Description: "Single native BOF object file",
			Commands: []ScriptManifestCommand{{
				Name:        sanitizeWASMCommandName(name),
				Usage:       sanitizeWASMCommandName(name) + " [args...]",
				Description: "Execute " + filepath.Base(abs) + " as a BOF object",
				BOF:         abs,
			}},
		}, nil

	case ".dylib":
		name := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
		return ScriptManifest{
			Path:        abs,
			Name:        name,
			Description: "Single dynamic library",
			Commands: []ScriptManifestCommand{{
				Name:        sanitizeWASMCommandName(name),
				Usage:       sanitizeWASMCommandName(name),
				Description: "Load " + filepath.Base(abs) + " as dylib",
				Dylib:       abs,
			}},
		}, nil
	}

	raw, err := os.ReadFile(abs)
	if err != nil {
		return ScriptManifest{}, err
	}
	var manifest ScriptManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return ScriptManifest{}, err
	}
	manifest.Path = abs
	if strings.TrimSpace(manifest.Name) == "" {
		manifest.Name = strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
	}
	baseDir := filepath.Dir(abs)
	for i := range manifest.Commands {
		cmd := &manifest.Commands[i]
		cmd.Name = sanitizeWASMCommandName(cmd.Name)
		if cmd.Name == "" {
			return ScriptManifest{}, fmt.Errorf("manifest command %d has no name", i+1)
		}

		if cmd.WASM != "" {
			if !filepath.IsAbs(cmd.WASM) {
				cmd.WASM = filepath.Join(baseDir, cmd.WASM)
			}
			cmd.WASM = filepath.Clean(cmd.WASM)
		}

		if cmd.Object != "" {
			if !filepath.IsAbs(cmd.Object) {
				cmd.Object = filepath.Join(baseDir, cmd.Object)
			}
			cmd.Object = filepath.Clean(cmd.Object)
			if cmd.BOF == "" {
				cmd.BOF = cmd.Object
			}
			cmd.Object = ""
		}

		if cmd.BOF != "" {
			if !filepath.IsAbs(cmd.BOF) {
				cmd.BOF = filepath.Join(baseDir, cmd.BOF)
			}
			cmd.BOF = filepath.Clean(cmd.BOF)
		}

		if cmd.Dylib != "" {
			if !filepath.IsAbs(cmd.Dylib) {
				cmd.Dylib = filepath.Join(baseDir, cmd.Dylib)
			}
			cmd.Dylib = filepath.Clean(cmd.Dylib)
		}

		if cmd.Macho != "" {
			if !filepath.IsAbs(cmd.Macho) {
				cmd.Macho = filepath.Join(baseDir, cmd.Macho)
			}
			cmd.Macho = filepath.Clean(cmd.Macho)
		}

		if cmd.WASM == "" && cmd.BOF == "" && cmd.Dylib == "" && cmd.Macho == "" {
			return ScriptManifest{}, fmt.Errorf("manifest command %q has no payload", cmd.Name)
		}

		if cmd.Usage == "" {
			cmd.Usage = cmd.Name + " [args...]"
		}
	}
	if len(manifest.Commands) == 0 {
		return ScriptManifest{}, fmt.Errorf("manifest has no commands")
	}
	return manifest, nil
}

func (a *UIApp) AddListener(name, transportType, bindAddr, publicURL string) error {
	client, _ := a.currentClient()
	if client == nil {
		return fmt.Errorf("not connected")
	}
	return client.AddListenerWithType(strings.TrimSpace(transportType), strings.TrimSpace(name), strings.TrimSpace(bindAddr), strings.TrimSpace(publicURL))
}

func (a *UIApp) UpdateListener(oldName, name, transportType, bindAddr, publicURL string) error {
	client, _ := a.currentClient()
	if client == nil {
		return fmt.Errorf("not connected")
	}
	return client.UpdateListener(
		strings.TrimSpace(oldName),
		strings.TrimSpace(transportType),
		strings.TrimSpace(name),
		strings.TrimSpace(bindAddr),
		strings.TrimSpace(publicURL),
	)
}

func (a *UIApp) StopListener(name string) error {
	client, _ := a.currentClient()
	if client == nil {
		return fmt.Errorf("not connected")
	}
	return client.StopListener(strings.TrimSpace(name))
}

func (a *UIApp) SetSessionNote(sessionID, note string) error {
	client, _ := a.currentClient()
	if client == nil {
		return fmt.Errorf("not connected")
	}
	return client.SetSessionNote(strings.TrimSpace(sessionID), note)
}

func (a *UIApp) SetSessionTags(sessionID, rawTags string) error {
	client, _ := a.currentClient()
	if client == nil {
		return fmt.Errorf("not connected")
	}
	var tags []string
	for _, tag := range strings.Split(rawTags, ",") {
		tag = strings.TrimSpace(tag)
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	return client.SetSessionTags(strings.TrimSpace(sessionID), tags)
}

func (a *UIApp) RemoveSession(sessionID string) error {
	client, _ := a.currentClient()
	if client == nil {
		return fmt.Errorf("not connected")
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return fmt.Errorf("session is required")
	}
	return client.RemoveSession(sessionID)
}

func (a *UIApp) GeneratePayload(req GenerateRequest) (GenerateResponse, error) {
	client, _ := a.currentClient()
	if client == nil {
		return GenerateResponse{}, fmt.Errorf("not connected")
	}
	opts := generator.Defaults(a.currentListenerAddr(), client.PSK())
	opts.GOOS = strings.TrimSpace(req.GOOS)
	opts.GOARCH = strings.TrimSpace(req.GOARCH)
	opts.Sleep = strings.TrimSpace(req.Sleep)
	opts.Jitter = strings.TrimSpace(req.Jitter)
	opts.OutDir = strings.TrimSpace(req.OutDir)
	opts.OutputName = strings.TrimSpace(req.OutputName)
	if strings.TrimSpace(req.Type) != "" {
		opts.TransportType = strings.TrimSpace(req.Type)
	}
	if strings.TrimSpace(req.URL) != "" {
		opts.URL = strings.TrimSpace(req.URL)
	}

	if name := strings.TrimSpace(req.ListenerName); name != "" {
		listener, ok := findListenerByName(client.Listeners(), name)
		if !ok {
			return GenerateResponse{}, fmt.Errorf("no such listener %q", name)
		}
		opts.ListenAddr = listener.BindAddr
		opts.URL = listener.PublicURL
		opts.TransportType = listener.Type
		if listener.Type == "https-mtls-beacon" {
			bundle, err := client.AgentMTLSBundle()
			if err != nil {
				return GenerateResponse{}, err
			}
			opts.ServerCertPEM = bundle.ServerCertPEM
			opts.ClientCertPEM = bundle.ClientCertPEM
			opts.ClientKeyPEM = bundle.ClientKeyPEM
		}
	}

	res, err := a.buildPayload(opts)
	if err != nil {
		return GenerateResponse{}, err
	}
	return GenerateResponse{
		Path:     res.Path,
		GOOS:     res.GOOS,
		GOARCH:   res.GOARCH,
		Sleep:    res.Sleep,
		Jitter:   res.Jitter,
		URL:      res.URL,
		Warnings: res.Warnings,
	}, nil
}

func (a *UIApp) currentClient() (*operatorclient.Client, string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.client, a.apiURL
}

func (a *UIApp) currentListenerAddr() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.listenerAddr != "" {
		return a.listenerAddr
	}
	return "127.0.0.1:8443"
}

func (a *UIApp) buildPayload(opts generator.Options) (generator.Result, error) {
	a.buildMu.Lock()
	defer a.buildMu.Unlock()

	wd, err := os.Getwd()
	if err != nil {
		return generator.Result{}, err
	}
	if a.repoRoot == "" {
		a.repoRoot = findRepoRoot()
	}
	if a.repoRoot == "" {
		return generator.Result{}, fmt.Errorf("could not find Rangoon repo root")
	}
	if err := os.Chdir(a.repoRoot); err != nil {
		return generator.Result{}, err
	}
	defer func() {
		_ = os.Chdir(wd)
	}()
	return generator.Build(opts)
}

func shortForPath(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 12 {
		if value == "" {
			return "unknown"
		}
		return value
	}
	return value[:12]
}

func safeLocalFilename(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "." || name == "/" || name == "" {
		return "download"
	}
	return name
}

func (a *UIApp) localResults(sessionID string) []operatorapi.ResultEvent {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil
	}
	for _, path := range a.localLogCandidates("results.jsonl") {
		events := readResultLog(path, sessionID)
		if len(events) > 0 {
			return events
		}
	}
	return nil
}

func (a *UIApp) localTerminalLog(sessionID string) []operatorapi.OperatorCommandEvent {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil
	}
	for _, path := range a.localLogCandidates("operator_terminal.jsonl") {
		events := readTerminalLog(path, sessionID)
		if len(events) > 0 {
			return events
		}
	}
	return nil
}

func (a *UIApp) appendLocalTerminalLog(ev operatorapi.OperatorCommandEvent) {
	if strings.TrimSpace(ev.SessionID) == "" || strings.TrimSpace(ev.Line) == "" {
		return
	}
	if ev.At.IsZero() {
		ev.At = time.Now()
	}
	for _, path := range a.localLogCandidates("operator_terminal.jsonl") {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			continue
		}
		if err := appendJSONLine(path, ev); err == nil {
			return
		}
	}
}

func (a *UIApp) localLogCandidates(name string) []string {
	a.mu.Lock()
	stateDir := strings.TrimSpace(a.stateDir)
	a.mu.Unlock()
	if stateDir == "" {
		stateDir = "server-state"
	}
	var candidates []string
	if !filepath.IsAbs(stateDir) && a.repoRoot != "" {
		candidates = append(candidates, filepath.Join(a.repoRoot, stateDir, "logs", name))
	}
	if a.repoRoot != "" {
		candidates = append(candidates, filepath.Join(a.repoRoot, "server-state", "logs", name))
	}
	candidates = append(candidates, filepath.Join(stateDir, "logs", name))
	seen := make(map[string]bool)
	out := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		path, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		path = filepath.Clean(path)
		if seen[path] {
			continue
		}
		seen[path] = true
		out = append(out, path)
	}
	return out
}

func appendJSONLine(path string, v any) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(v)
}

func readResultLog(path, sessionID string) []operatorapi.ResultEvent {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	var events []operatorapi.ResultEvent
	for {
		var ev operatorapi.ResultEvent
		if err := dec.Decode(&ev); err != nil {
			break
		}
		if ev.SessionID == sessionID {
			events = append(events, ev)
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].At.Before(events[j].At)
	})
	return events
}

func readTerminalLog(path, sessionID string) []operatorapi.OperatorCommandEvent {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	var events []operatorapi.OperatorCommandEvent
	for {
		var ev operatorapi.OperatorCommandEvent
		if err := dec.Decode(&ev); err != nil {
			break
		}
		if ev.SessionID == sessionID {
			events = append(events, ev)
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].At.Before(events[j].At)
	})
	return events
}

func readSecret(raw, filePath, fallbackPath string) (string, error) {
	if strings.TrimSpace(raw) != "" {
		return strings.TrimSpace(raw), nil
	}
	path := strings.TrimSpace(filePath)
	if path == "" {
		path = fallbackPath
	}
	if path == "" {
		return "", nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if fallbackPath != "" && filePath == "" && os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func splitCommandLine(line string) (string, []string) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return "", nil
	}
	cmd := fields[0]
	rest := strings.TrimSpace(strings.TrimPrefix(line, cmd))
	switch cmd {
	case "shell", "jxa", "osa", "askpass", "spotlight", "persist_shellrc":
		if rest == "" {
			return cmd, nil
		}
		return cmd, []string{stripOuterQuotes(rest)}
	default:
		return cmd, fields[1:]
	}
}

func stripOuterQuotes(s string) string {
	if len(s) < 2 {
		return s
	}
	first, last := s[0], s[len(s)-1]
	if (first == '\'' && last == '\'') || (first == '"' && last == '"') {
		return s[1 : len(s)-1]
	}
	return s
}

func sanitizeWASMCommandName(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '_' || r == '-' || r == '.':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('_')
		}
	}
	return strings.Trim(b.String(), "-_.")
}

func localCommandHelp(line string) (string, bool) {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(line)))
	if len(fields) == 0 {
		return "", false
	}
	if fields[0] == "modules" || fields[0] == "help" && len(fields) > 1 && fields[1] == "modules" {
		return uiModulesHelp, true
	}
	if fields[0] == "help" && len(fields) > 1 {
		switch fields[1] {
		case "both", "common", "universal":
			return uiBothHelp, true
		case "macos", "darwin", "masos":
			return uiMacOSHelp, true
		case "linux":
			return uiLinuxHelp, true
		case "wasm", "wasi":
			return uiWASMHelp, true
		case "native", "macho", "mach-o", "dylib", "bof":
			return uiNativeModuleHelp, true
		case "object":
			return uiObjectRemovedHelp, true
		case "exec", "execute":
			return uiExecHelp, true
		case "agent", "control", "rspawnto", "rspawn", "rinject", "sleep", "kill":
			return uiAgentHelp, true
		}
	}
	if fields[0] == "help" {
		return uiModulesHelp, true
	}
	return "", false
}

func findListenerByName(listeners []operatorapi.Listener, name string) (operatorapi.Listener, bool) {
	for _, listener := range listeners {
		if listener.Name == name {
			return listener, true
		}
	}
	return operatorapi.Listener{}, false
}

func findRepoRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
			if _, err := os.Stat(filepath.Join(wd, "cmd", "rangoon-server")); err == nil {
				return wd
			}
		}
		next := filepath.Dir(wd)
		if next == wd {
			return ""
		}
		wd = next
	}
}

const uiHelp = uiModulesHelp

const uiBothHelp = `Help

Most commands require an active Beacon tab. Double-click a session or use
right-click -> Interact.

Command              Description                                  Usage
cd                   change remote working directory               cd <path>
pwd                  show remote working directory                 pwd
ls                   list remote directory                         ls [path]
find                 search remote filenames                       find <path> [glob]
read                 read remote file as base64                    read <path>
write                write base64 data to remote file              write <remote> <b64data>
rm                   remove remote file or directory               rm <path>
download             download remote file to operator              download <remote>
upload               upload local file to remote host              upload <local> [remote]
get                  remote host downloads URL to file             get <url> <remote-path>

info / sysinfo       host, user, OS, process metadata              info
ps / processes       process list                                  ps
env                  environment variables                         env
disk_usage           filesystem usage                              disk_usage
service_status       service status using system tools             service_status <name>
defenses             visible security tooling inventory            defenses

exec                 run existing program on Beacon host           exec <prog> [args...]
shell                run command through /bin/sh -c                shell <cmdline>
wasm                 run local WASM file in sandbox                wasm <file.wasm> [args...]
bof                  run local BOF .o file                         bof <file.o> [args...]
sleep                change beacon interval                        sleep <sec> [jitter 0-1]
rspawnto             safe spawn-target setting/check               rspawnto check <path> [args...]
rspawn               start/status/stop configured process          rspawn [status|stop]
kill                 task the agent to exit                        kill

netstat              network connections                           netstat
interfaces           network interface inventory                   interfaces
routes               route table                                   routes
portscan             TCP connect scan                              portscan <host> <ports...>
socks                SOCKS5 tunnel through current session         socks [port] / socks stop
rportfwd             reverse port forward                          rportfwd <port> <host> <dport>
link_tcp             parent TCP link listener for child payloads   link_tcp <port> / link_tcp stop <port>
sshexec              run command over SSH with private key         sshexec <host[:port]> <user> <key-path> <cmd...>

creds                credential inventory                          creds`

const uiMacOSHelp = `macOS

Command              Description                                  Usage
jxa                  JavaScript for Automation                     jxa <script>
osa                  AppleScript                                   osa <script>
askpass              native password dialog                        askpass [text]
tcc                  TCC permission enumeration                    tcc
spotlight            whole-disk content search                     spotlight <query>
ps_net               socket-to-process mapping                     ps_net
screenshot           screen capture                                screenshot
browser_history      browser history inventory                     browser_history [base-dir]
wifi                 network services and SSIDs                    wifi [passwords]
privesc              escalation checklist                          privesc
keychain             keychain item inventory                       keychain
keychain_find        read one keychain item                        keychain_find <service>
clipboard            current pasteboard contents                   clipboard
clipboard_watch      watch pasteboard changes                      clipboard_watch [secs]
hostsweep            subnet host discovery                         hostsweep <base-prefix|cidr>
persist_shellrc      append stager to shell profiles               persist_shellrc <cmd>
persist_list         inventory persistence locations               persist_list`

const uiLinuxHelp = `Linux

There are no separate Linux-only help commands right now.
Use the common Help table. BOF supports Linux with ELF .o files:

Command              Description                                  Usage
bof                  run local Linux ELF BOF object                bof <file.o> [args...]`

const uiAgentHelp = `Agent control commands

Usage:
  sleep <sec> [jitter 0-1]
      Change the selected lab agent's beacon interval.

  rspawnto [show]
      Show the configured sacrificial-process command.

  rspawnto <path> [args...]
      Set the sacrificial-process command (e.g. rspawnto /bin/sleep 9000).

  rspawn
      Spawn the configured rspawnto target and inject the agent into it.

  rinject <pid> <file | hex:<bytes>>
      Inject raw shellcode into an existing process. The file is read on
      the target (upload it first, or pass a hex: literal for tiny tests).
      Shellcode arch must match the target process. Lab use only.

  kill
      Task the selected lab agent to exit.`

const uiWASMHelp = `WASM module command

Usage:
wasm <local-file.wasm> [args...]

The UI reads the local .wasm file from the operator machine, sends it as a task,
and the agent runs it inside a sandboxed wazero WASI runtime.

Sandbox:
- no filesystem preopens
- no network host imports
- no inherited process environment
- 8 MiB module size limit
- 16 MiB WASM memory limit
- 1 MiB captured stdout/stderr limit
- 10 second timeout

Example:
GOOS=wasip1 GOARCH=wasm go build -o hello.wasm ./examples/wasm/hello
wasm ./hello.wasm one two`

const uiNativeModuleHelp = `Native module commands

Usage:
macho <local-file> [args...]     Execute Mach-O executable
bof <local-file.o> [args...]     Execute BOF-style object with args
dylib <local-file.dylib>         Load dynamic library

The UI reads the local file from the operator machine, sends it as a task,
and the agent executes it natively on the selected Beacon host.

Object files:
- macOS: Mach-O object, clang -c -fno-stack-protector -o file.o file.c
- Linux: ELF ET_REL object, gcc/clang -c -fno-pic -fno-stack-protector
- Entry point: go(args,args_len)
- Use "bof" for both macOS and Linux .o files

Dylibs:
- Compiled with: clang -dynamiclib file.c -o file.dylib
- Constructor runs on load

Executables:
- Compiled with: clang file.c -o file
- Runs as subprocess`

const uiObjectRemovedHelp = `The object command was removed.

Use this instead:
bof <local-file.o> [args...]

BOF works for both macOS and Linux. The .o file must match the selected Beacon:
- macOS Beacon: Mach-O .o
- Linux Beacon: ELF .o
- architecture must match: arm64 with arm64, amd64 with amd64`

const uiExecHelp = `Remote process execution command

Usage:
exec <program> [args...]

The agent starts an existing program on the selected Beacon host. The file path
must exist on the Beacon host, not on the operator machine.

Examples:
exec /bin/hostname
exec /usr/bin/id
exec /bin/ls /tmp

For local operator-side module files, use:
macho <local-file> [args...]     send and run a local Mach-O executable
bof <local-file.o> [args...]     send and run a local BOF object
dylib <local-file.dylib>         send and load a local dylib`

const uiModulesHelp = `Help

Command              Description                                  Usage
sessions             list sessions                                 sessions
interact             select a session                              interact <id|index>
tasks                show task history                             tasks
jobs                 show queued/running jobs                      jobs
back                 return to server prompt                       back
note                 annotate current session                      note <text>
tags                 set session tags                              tags <tag1,tag2>

listeners            list beacon listeners                         listeners
listener add         create named listener                         listener add <name> --bind=<addr> --url=<url>
listener stop        stop named listener                           listener stop <name>
generate             build/export payload                          generate --listener=<name> --os=<os> --arch=<arch>
clients              list operator API clients                     clients
history              show persisted session history                history [filter]
export               export session history                        export <session-id>
psk                  show server PSK                               psk
exit / quit          quit console/UI session                       exit

cd                   change remote working directory               cd <path>
pwd                  show remote working directory                 pwd
ls                   list remote directory                         ls [path]
find                 search remote filenames                       find <path> [glob]
read                 read remote file as base64                    read <path>
write                write base64 data to remote file              write <remote> <b64data>
rm                   remove remote file or directory               rm <path>
download             download remote file to operator              download <remote>
upload               upload local file to remote host              upload <local> [remote]
get                  remote host downloads URL to file             get <url> <remote-path>

info / sysinfo       host, user, OS, process metadata              info
ps / processes       process list                                  ps
env                  environment variables                         env
disk_usage           filesystem usage                              disk_usage
service_status       service status using system tools             service_status <name>
defenses             visible security tooling inventory            defenses

exec                 run existing program on Beacon host           exec <prog> [args...]
shell                run command through /bin/sh -c                shell <cmdline>
wasm                 run local WASM file in sandbox                wasm <file.wasm> [args...]
bof                  run local BOF .o file                         bof <file.o> [args...]
macho                run local Mach-O executable                   macho <local-file> [args...]
dylib                load local dylib                              dylib <local-file.dylib>
sleep                change beacon interval                        sleep <sec> [jitter 0-1]
rspawnto             safe spawn-target setting/check               rspawnto check <path> [args...]
rspawn               start/status/stop configured process          rspawn [status|stop]
kill                 task the agent to exit                        kill

netstat              network connections                           netstat
interfaces           network interface inventory                   interfaces
routes               route table                                   routes
portscan             TCP connect scan                              portscan <host> <ports...>
socks                SOCKS5 tunnel through current session         socks [port] / socks stop
rportfwd             reverse port forward                          rportfwd <port> <host> <dport>
link_tcp             parent TCP link listener for child payloads   link_tcp <port> / link_tcp stop <port>
sshexec              run command over SSH with private key         sshexec <host[:port]> <user> <key-path> <cmd...>

creds                credential inventory                          creds

Imported files

Command              Description                                  Usage
Script Manager       load JSON/WASM/BOF/Mach-O files              Modules -> Script Manager -> Load
help <script>        show imported script command help             help <script-command>
wasm                 run local WASM directly                       wasm <local-file.wasm> [args...]
bof                  run local .o directly                         bof <local-file.o> [args...]
macho                run local Mach-O executable directly          macho <local-file> [args...]
dylib                load local dylib directly                     dylib <local-file.dylib>

macOS

Command              Description                                  Usage
jxa                  JavaScript for Automation                     jxa <script>
osa                  AppleScript                                   osa <script>
askpass              native password dialog                        askpass [text]
tcc                  TCC permission enumeration                    tcc
spotlight            whole-disk content search                     spotlight <query>
ps_net               socket-to-process mapping                     ps_net
screenshot           screen capture                                screenshot
browser_history      browser history inventory                     browser_history [base-dir]
wifi                 network services and SSIDs                    wifi [passwords]
privesc              escalation checklist                          privesc
keychain             keychain item inventory                       keychain
keychain_find        read one keychain item                        keychain_find <service>
clipboard            current pasteboard contents                   clipboard
clipboard_watch      watch pasteboard changes                      clipboard_watch [secs]
hostsweep            subnet host discovery                         hostsweep <base-prefix|cidr>
persist_shellrc      append stager to shell profiles               persist_shellrc <cmd>
persist_list         inventory persistence locations               persist_list`
