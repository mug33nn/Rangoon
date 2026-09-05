package operatorclient

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"rangoon/internal/operatorapi"
)

type Client struct {
	baseURL   string
	token     string
	http      *http.Client
	userAgent string
	name      string
}

func New(baseURL, token, caPath string) (*Client, error) {
	pool := x509.NewCertPool()
	if caPath != "" {
		b, err := os.ReadFile(caPath)
		if err != nil {
			return nil, err
		}
		if !pool.AppendCertsFromPEM(b) {
			return nil, fmt.Errorf("no PEM certificates in %s", caPath)
		}
	}
	return &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		token:     strings.TrimSpace(token),
		userAgent: "rangoon-client",
		http: &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					RootCAs:    pool,
					MinVersion: tls.VersionTLS13,
				},
			},
		},
	}, nil
}

func (c *Client) SetUserAgent(userAgent string) {
	if strings.TrimSpace(userAgent) != "" {
		c.userAgent = strings.TrimSpace(userAgent)
	}
}

func (c *Client) SetName(name string) {
	if strings.TrimSpace(name) != "" {
		c.name = strings.TrimSpace(name)
	}
}

func (c *Client) Login(password string) error {
	var resp struct {
		Token string `json:"token"`
	}
	if err := c.doJSON(http.MethodPost, "/api/login", map[string]string{"password": password}, &resp); err != nil {
		return err
	}
	if resp.Token == "" {
		return fmt.Errorf("login response did not include a token")
	}
	c.token = resp.Token
	return nil
}

func (c *Client) PSK() string {
	var resp struct {
		PSK string `json:"psk"`
	}
	_ = c.get("/api/psk", &resp)
	return resp.PSK
}

func (c *Client) ListenerAddr() string {
	return c.Health().ListenerAddr
}

func (c *Client) Health() operatorapi.Health {
	var health operatorapi.Health
	_ = c.get("/api/health", &health)
	return health
}

func (c *Client) Sessions() []operatorapi.Session {
	var sessions []operatorapi.Session
	_ = c.get("/api/sessions", &sessions)
	return sessions
}

func (c *Client) History() []operatorapi.Session {
	var sessions []operatorapi.Session
	_ = c.get("/api/history", &sessions)
	return sessions
}

func (c *Client) Get(idOrIndex string) *operatorapi.Session {
	if n, err := strconv.Atoi(idOrIndex); err == nil {
		all := c.Sessions()
		if n >= 1 && n <= len(all) {
			return &all[n-1]
		}
	}
	for _, sess := range c.Sessions() {
		if strings.HasPrefix(sess.ID, idOrIndex) {
			return &sess
		}
	}
	return nil
}

func (c *Client) Enqueue(sessionID string, cmd string, args []string) (string, error) {
	return c.EnqueueWithTTL(sessionID, cmd, args, 0)
}

func (c *Client) EnqueueWithTTL(sessionID string, cmd string, args []string, ttl time.Duration) (string, error) {
	var req struct {
		Cmd        string   `json:"cmd"`
		Args       []string `json:"args"`
		TTLSeconds int      `json:"ttl_seconds,omitempty"`
	}
	req.Cmd = cmd
	req.Args = args
	if ttl > 0 {
		req.TTLSeconds = int(ttl.Seconds())
	}
	var resp struct {
		ID string `json:"id"`
	}
	if err := c.post("/api/sessions/"+url.PathEscape(sessionID)+"/tasks", req, &resp); err != nil {
		return "", err
	}
	return resp.ID, nil
}

func (c *Client) TaskLog(sessionID string) []operatorapi.Task {
	var tasks []operatorapi.Task
	_ = c.get("/api/sessions/"+url.PathEscape(sessionID)+"/tasks", &tasks)
	return tasks
}

func (c *Client) Results(sessionID string) []operatorapi.ResultEvent {
	events, _ := c.ResultsWithError(sessionID)
	return events
}

func (c *Client) ResultsWithError(sessionID string) ([]operatorapi.ResultEvent, error) {
	var events []operatorapi.ResultEvent
	err := c.get("/api/sessions/"+url.PathEscape(sessionID)+"/results", &events)
	return events, err
}

func (c *Client) TerminalLog(sessionID string) []operatorapi.OperatorCommandEvent {
	events, _ := c.TerminalLogWithError(sessionID)
	return events
}

func (c *Client) TerminalLogWithError(sessionID string) ([]operatorapi.OperatorCommandEvent, error) {
	var events []operatorapi.OperatorCommandEvent
	err := c.get("/api/sessions/"+url.PathEscape(sessionID)+"/terminal", &events)
	return events, err
}

func (c *Client) CancelTask(sessionID, taskID string) error {
	return c.doJSON(http.MethodDelete, "/api/sessions/"+url.PathEscape(sessionID)+"/tasks/"+url.PathEscape(taskID), nil, nil)
}

func (c *Client) SetTaskOperator(sessionID, taskID, operator string) error {
	return nil
}

func (c *Client) Outstanding(sessionID string) int {
	n := 0
	for _, task := range c.TaskLog(sessionID) {
		if task.State == operatorapi.TaskQueued || task.State == operatorapi.TaskSent || task.State == operatorapi.TaskRunning {
			n++
		}
	}
	return n
}

func (c *Client) StartSocks(sessionID string, port int) (string, error) {
	var resp struct {
		Addr string `json:"addr"`
	}
	if err := c.post("/api/sessions/"+url.PathEscape(sessionID)+"/socks", map[string]int{"port": port}, &resp); err != nil {
		return "", err
	}
	return resp.Addr, nil
}

func (c *Client) StopSocks() bool {
	var resp struct {
		Stopped bool `json:"stopped"`
	}
	_ = c.doJSON(http.MethodDelete, "/api/socks", nil, &resp)
	return resp.Stopped
}

func (c *Client) Proxies() []operatorapi.ProxyPivot {
	out, _ := c.ProxiesWithError()
	return out
}

func (c *Client) ProxiesWithError() ([]operatorapi.ProxyPivot, error) {
	var out []operatorapi.ProxyPivot
	err := c.get("/api/proxies", &out)
	return out, err
}

func (c *Client) Autorun() []string {
	var resp struct {
		Tasks []string `json:"tasks"`
	}
	_ = c.get("/api/autorun", &resp)
	return resp.Tasks
}

func (c *Client) SetAutorun(tasks []string) {
	_ = c.post("/api/autorun", map[string][]string{"tasks": tasks}, nil)
}

func (c *Client) SetSessionNote(sessionID, note string) error {
	return c.doJSON(http.MethodPut, "/api/sessions/"+url.PathEscape(sessionID)+"/note", map[string]string{"note": note}, nil)
}

func (c *Client) SetSessionTags(sessionID string, tags []string) error {
	return c.doJSON(http.MethodPut, "/api/sessions/"+url.PathEscape(sessionID)+"/tags", map[string][]string{"tags": tags}, nil)
}

func (c *Client) RemoveSession(sessionID string) error {
	return c.doJSON(http.MethodDelete, "/api/sessions/"+url.PathEscape(sessionID), nil, nil)
}

func (c *Client) QueueDownload(sessionID, remotePath, _ string) (operatorapi.DownloadRecord, error) {
	var rec operatorapi.DownloadRecord
	if err := c.post("/api/sessions/"+url.PathEscape(sessionID)+"/downloads", map[string]string{
		"remote_path": remotePath,
	}, &rec); err != nil {
		return operatorapi.DownloadRecord{}, err
	}
	return rec, nil
}

func (c *Client) Downloads() []operatorapi.DownloadRecord {
	var records []operatorapi.DownloadRecord
	_ = c.get("/api/downloads", &records)
	return records
}

func (c *Client) DownloadsWithError() ([]operatorapi.DownloadRecord, error) {
	var records []operatorapi.DownloadRecord
	err := c.get("/api/downloads", &records)
	return records, err
}

func (c *Client) DownloadFile(downloadID string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/downloads/"+url.PathEscape(downloadID)+"/file", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("User-Agent", c.userAgent)
	if c.name != "" {
		req.Header.Set("X-Rangoon-Client-Name", c.name)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(b)))
	}
	return io.ReadAll(resp.Body)
}

func (c *Client) DeleteDownload(downloadID string) error {
	return c.doJSON(http.MethodDelete, "/api/downloads/"+url.PathEscape(downloadID), nil, nil)
}

func (c *Client) QueueUpload(sessionID, localName, remotePath string, data []byte, _ string) (operatorapi.UploadRecord, error) {
	var rec operatorapi.UploadRecord
	if err := c.post("/api/sessions/"+url.PathEscape(sessionID)+"/uploads", map[string]string{
		"local_name":  localName,
		"remote_path": remotePath,
		"data":        base64.StdEncoding.EncodeToString(data),
	}, &rec); err != nil {
		return operatorapi.UploadRecord{}, err
	}
	return rec, nil
}

func (c *Client) Uploads() []operatorapi.UploadRecord {
	var records []operatorapi.UploadRecord
	_ = c.get("/api/uploads", &records)
	return records
}

func (c *Client) UploadsWithError() ([]operatorapi.UploadRecord, error) {
	var records []operatorapi.UploadRecord
	err := c.get("/api/uploads", &records)
	return records, err
}

func (c *Client) DeleteUpload(uploadID string) error {
	return c.doJSON(http.MethodDelete, "/api/uploads/"+url.PathEscape(uploadID), nil, nil)
}

func (c *Client) AuditEvents(limit int) []operatorapi.AuditEvent {
	var events []operatorapi.AuditEvent
	_ = c.get("/api/audit?limit="+strconv.Itoa(limit), &events)
	return events
}

func (c *Client) LogOperatorCommand(ev operatorapi.OperatorCommandEvent) {
	_ = c.post("/api/operator/terminal", ev, nil)
}

func (c *Client) LogOperatorCommandWithError(ev operatorapi.OperatorCommandEvent) error {
	return c.post("/api/operator/terminal", ev, nil)
}

func (c *Client) ExportSession(sessionID string) (*operatorapi.SessionExport, error) {
	var exp operatorapi.SessionExport
	if err := c.get("/api/sessions/"+url.PathEscape(sessionID)+"/export", &exp); err != nil {
		return nil, err
	}
	return &exp, nil
}

func (c *Client) OperatorClients() []operatorapi.OperatorClient {
	var clients []operatorapi.OperatorClient
	_ = c.get("/api/clients", &clients)
	return clients
}

func (c *Client) Listeners() []operatorapi.Listener {
	var listeners []operatorapi.Listener
	_ = c.get("/api/listeners", &listeners)
	return listeners
}

func (c *Client) AddListener(name, bindAddr, publicURL string) error {
	return c.AddListenerWithType("", name, bindAddr, publicURL)
}

func (c *Client) AddListenerWithType(transportType, name, bindAddr, publicURL string) error {
	return c.post("/api/listeners", map[string]string{
		"name":       name,
		"type":       transportType,
		"bind_addr":  bindAddr,
		"public_url": publicURL,
	}, nil)
}

func (c *Client) UpdateListener(oldName, transportType, name, bindAddr, publicURL string) error {
	return c.doJSON(http.MethodPut, "/api/listeners/"+url.PathEscape(oldName), map[string]string{
		"name":       name,
		"type":       transportType,
		"bind_addr":  bindAddr,
		"public_url": publicURL,
	}, nil)
}

func (c *Client) StopListener(name string) error {
	return c.doJSON(http.MethodDelete, "/api/listeners/"+url.PathEscape(name), nil, nil)
}

func (c *Client) AgentMTLSBundle() (*operatorapi.AgentMTLSBundle, error) {
	var bundle operatorapi.AgentMTLSBundle
	if err := c.get("/api/agent-mtls-bundle", &bundle); err != nil {
		return nil, err
	}
	return &bundle, nil
}

func (c *Client) AddResultHandler(handler func(operatorapi.ResultEvent)) {
	go func() {
		req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/events", nil)
		if err != nil {
			return
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("User-Agent", c.userAgent)
		if c.name != "" {
			req.Header.Set("X-Rangoon-Client-Name", c.name)
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			var ev operatorapi.ResultEvent
			if json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev) == nil {
				handler(ev)
			}
		}
	}()
}

func (c *Client) get(path string, v any) error {
	return c.doJSON(http.MethodGet, path, nil, v)
}

func (c *Client) post(path string, body any, v any) error {
	return c.doJSON(http.MethodPost, path, body, v)
}

func (c *Client) doJSON(method, path string, body any, v any) error {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequest(method, c.baseURL+path, &buf)
	if err != nil {
		return err
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("User-Agent", c.userAgent)
	if c.name != "" {
		req.Header.Set("X-Rangoon-Client-Name", c.name)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var msg strings.Builder
		_, _ = io.Copy(&msg, resp.Body)
		return fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(msg.String()))
	}
	if v == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

var _ operatorapi.Service = (*Client)(nil)
