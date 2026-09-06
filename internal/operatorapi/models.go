package operatorapi

import "time"

const (
	TaskQueued    = "queued"
	TaskSent      = "sent"
	TaskRunning   = "running"
	TaskCompleted = "completed"
	TaskFailed    = "failed"
	TaskExpired   = "expired"
	TaskCancelled = "cancelled"
)

type Meta struct {
	ID        string `json:"id,omitempty"`
	Version   string `json:"version,omitempty"`
	Hostname  string `json:"hostname,omitempty"`
	Username  string `json:"username,omitempty"`
	UID       string `json:"uid,omitempty"`
	GID       string `json:"gid,omitempty"`
	OS        string `json:"os,omitempty"`
	Arch      string `json:"arch,omitempty"`
	PID       string `json:"pid,omitempty"`
	CWD       string `json:"cwd,omitempty"`
	GoVersion string `json:"go_version,omitempty"`
	Addrs     string `json:"addrs,omitempty"`
	SleepSec  int    `json:"sleep_seconds,omitempty"`
	Jitter    string `json:"jitter,omitempty"`
}

type Session struct {
	ID           string    `json:"id"`
	Meta         *Meta     `json:"meta,omitempty"`
	LastSeen     time.Time `json:"last_seen"`
	Live         bool      `json:"live"`
	ListenerName string    `json:"listener_name,omitempty"`
	ListenerType string    `json:"listener_type,omitempty"`
	Note         string    `json:"note,omitempty"`
	Tags         []string  `json:"tags,omitempty"`
}

type Task struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id,omitempty"`
	Cmd       string    `json:"cmd"`
	Args      []string  `json:"args,omitempty"`
	Operator  string    `json:"operator,omitempty"`
	State     string    `json:"state"`
	QueuedAt  time.Time `json:"queued_at"`
	SentAt    time.Time `json:"sent_at,omitempty"`
	DoneAt    time.Time `json:"done_at,omitempty"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}

type ResultEvent struct {
	SessionID string    `json:"session_id"`
	TaskID    string    `json:"task_id"`
	Data      string    `json:"data,omitempty"`
	Error     string    `json:"error,omitempty"`
	At        time.Time `json:"at"`
	EventType string    `json:"event_type,omitempty"`
	Operator  string    `json:"operator,omitempty"`
	Line      string    `json:"line,omitempty"`
	LineType  string    `json:"line_type,omitempty"`
}

type AuditEvent struct {
	At        time.Time      `json:"at"`
	Type      string         `json:"type"`
	SessionID string         `json:"session_id,omitempty"`
	TaskID    string         `json:"task_id,omitempty"`
	Message   string         `json:"message,omitempty"`
	Fields    map[string]any `json:"fields,omitempty"`
}

type OperatorCommandEvent struct {
	At        time.Time `json:"at"`
	Operator  string    `json:"operator,omitempty"`
	SessionID string    `json:"session_id,omitempty"`
	Line      string    `json:"line"`
	LineType  string    `json:"line_type,omitempty"`
	Source    string    `json:"source,omitempty"`
}

type DownloadRecord struct {
	ID            string    `json:"id"`
	SessionID     string    `json:"session_id"`
	TaskID        string    `json:"task_id"`
	CurrentTaskID string    `json:"current_task_id,omitempty"`
	TaskIDs       []string  `json:"task_ids,omitempty"`
	Operator      string    `json:"operator,omitempty"`
	RemotePath    string    `json:"remote_path"`
	Name          string    `json:"name"`
	Size          int64     `json:"size,omitempty"`
	TotalSize     int64     `json:"total_size,omitempty"`
	ReceivedSize  int64     `json:"received_size,omitempty"`
	ChunkSize     int       `json:"chunk_size,omitempty"`
	Chunks        int       `json:"chunks,omitempty"`
	NextOffset    int64     `json:"next_offset,omitempty"`
	Status        string    `json:"status"`
	Error         string    `json:"error,omitempty"`
	ServerPath    string    `json:"server_path,omitempty"`
	RequestedAt   time.Time `json:"requested_at"`
	CompletedAt   time.Time `json:"completed_at,omitempty"`
}

type UploadRecord struct {
	ID            string    `json:"id"`
	SessionID     string    `json:"session_id"`
	TaskID        string    `json:"task_id"`
	CurrentTaskID string    `json:"current_task_id,omitempty"`
	TaskIDs       []string  `json:"task_ids,omitempty"`
	Operator      string    `json:"operator,omitempty"`
	LocalName     string    `json:"local_name"`
	RemotePath    string    `json:"remote_path"`
	Size          int64     `json:"size,omitempty"`
	SentSize      int64     `json:"sent_size,omitempty"`
	ChunkSize     int       `json:"chunk_size,omitempty"`
	Chunks        int       `json:"chunks,omitempty"`
	NextOffset    int64     `json:"next_offset,omitempty"`
	Status        string    `json:"status"`
	Error         string    `json:"error,omitempty"`
	ServerPath    string    `json:"server_path,omitempty"`
	SHA256        string    `json:"sha256,omitempty"`
	RequestedAt   time.Time `json:"requested_at"`
	CompletedAt   time.Time `json:"completed_at,omitempty"`
}

type Health struct {
	Status       string    `json:"status"`
	ListenerAddr string    `json:"listener_addr"`
	Sessions     int       `json:"sessions"`
	StartedAt    time.Time `json:"started_at"`
}

type OperatorClient struct {
	ID           string    `json:"id"`
	Name         string    `json:"name,omitempty"`
	RemoteAddr   string    `json:"remote_addr"`
	UserAgent    string    `json:"user_agent,omitempty"`
	FirstSeen    time.Time `json:"first_seen"`
	LastSeen     time.Time `json:"last_seen"`
	Requests     int       `json:"requests"`
	EventStream  bool      `json:"event_stream"`
	Active       bool      `json:"active"`
	LastEndpoint string    `json:"last_endpoint,omitempty"`
}

type Listener struct {
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	BindAddr  string    `json:"bind_addr"`
	PublicURL string    `json:"public_url"`
	Status    string    `json:"status"`
	Error     string    `json:"error,omitempty"`
	StartedAt time.Time `json:"started_at,omitempty"`
}

type ProxyPivot struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	SessionID   string    `json:"session_id,omitempty"`
	BindAddr    string    `json:"bind_addr,omitempty"`
	Destination string    `json:"destination,omitempty"`
	Status      string    `json:"status"`
	StartedAt   time.Time `json:"started_at,omitempty"`
}

type AgentMTLSBundle struct {
	ServerCertPEM string `json:"server_cert_pem"`
	CACertPEM     string `json:"ca_cert_pem"`
	ClientCertPEM string `json:"client_cert_pem"`
	ClientKeyPEM  string `json:"client_key_pem"`
}

type Service interface {
	PSK() string
	ListenerAddr() string
	Health() Health
	Sessions() []Session
	History() []Session
	Get(idOrIndex string) *Session
	Enqueue(sessionID string, cmd string, args []string) (string, error)
	EnqueueWithTTL(sessionID string, cmd string, args []string, ttl time.Duration) (string, error)
	TaskLog(sessionID string) []Task
	Results(sessionID string) []ResultEvent
	TerminalLog(sessionID string) []OperatorCommandEvent
	CancelTask(sessionID, taskID string) error
	SetTaskOperator(sessionID, taskID, operator string) error
	Outstanding(sessionID string) int
	StartSocks(sessionID string, port int) (string, error)
	StopSocks() bool
	Proxies() []ProxyPivot
	Autorun() []string
	SetAutorun(tasks []string)
	SetSessionNote(sessionID, note string) error
	SetSessionTags(sessionID string, tags []string) error
	RemoveSession(sessionID string) error
	LogOperatorCommand(ev OperatorCommandEvent)
	QueueDownload(sessionID, remotePath, operator string) (DownloadRecord, error)
	Downloads() []DownloadRecord
	DownloadFile(downloadID string) ([]byte, error)
	DeleteDownload(downloadID string) error
	QueueUpload(sessionID, localName, remotePath string, data []byte, operator string) (UploadRecord, error)
	Uploads() []UploadRecord
	DeleteUpload(uploadID string) error
	AuditEvents(limit int) []AuditEvent
	ExportSession(sessionID string) (*SessionExport, error)
	OperatorClients() []OperatorClient
	Listeners() []Listener
	AddListener(name, bindAddr, publicURL string) error
	AddListenerWithType(transportType, name, bindAddr, publicURL string) error
	UpdateListener(oldName, transportType, name, bindAddr, publicURL string) error
	StopListener(name string) error
	AgentMTLSBundle() (*AgentMTLSBundle, error)
	AddResultHandler(handler func(ResultEvent))
}

type SessionExport struct {
	Session Session       `json:"session"`
	Tasks   []Task        `json:"tasks"`
	Results []ResultEvent `json:"results,omitempty"`
	Audit   []AuditEvent  `json:"audit"`
}
