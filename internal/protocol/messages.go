package protocol

// AgentVersion identifies the implant task set. Bump when implant tasks
// change; the server warns about sessions running a different version.
const AgentVersion = "0.15"

// TransportProtocolVersion identifies the carrier-level request format used by
// HTTP and WebSocket transports. It is intentionally separate from AgentVersion:
// AgentVersion describes task capability, while this describes the transport
// request contract.
const TransportProtocolVersion = "1"

// Envelope is the outer plaintext frame carried over HTTPS.
type Envelope struct {
	// SessionID routes messages after the handshake (empty on init).
	SessionID string `json:"sid,omitempty"`
	// Type: "init" | "init_ack" | "msg" | "error".
	Type string `json:"type"`
	// X25519 public keys, set on init / init_ack only.
	Pub  []byte `json:"pub,omitempty"`
	Salt []byte `json:"salt,omitempty"`
	// AES-GCM payload, set on msg.
	Nonce []byte `json:"nonce,omitempty"`
	Ct    []byte `json:"ct,omitempty"`
	Err   string `json:"err,omitempty"`
}

// StreamMsg carries multiplexed TCP stream traffic over the beacon
// channel (SOCKS / port forwarding).
type StreamMsg struct {
	ID   string `json:"id"`
	Op   string `json:"op"` // dial (server->agent) | open | fail | data | close
	Addr string `json:"addr,omitempty"`
	Data []byte `json:"data,omitempty"`
	Err  string `json:"err,omitempty"`
}

// LinkEnvelope carries a child agent envelope through a parent agent. The
// parent receives the child envelope over a peer transport such as link_tcp,
// wraps it in its own encrypted beacon, and returns the server response to the
// child.
type LinkEnvelope struct {
	ID       string    `json:"id"`
	Envelope *Envelope `json:"envelope,omitempty"`
	Err      string    `json:"err,omitempty"`
}

// Inner is the encrypted payload inside an Envelope.
type Inner struct {
	// Type: "hello" (first msg, carries Meta) | "ping" | "results" |
	// "tasks" | "ok" | "link_tcp".
	Type    string         `json:"type"`
	Meta    *Meta          `json:"meta,omitempty"`
	Results []Result       `json:"results,omitempty"`
	Tasks   []Task         `json:"tasks,omitempty"`
	Streams []StreamMsg    `json:"streams,omitempty"`
	Links   []LinkEnvelope `json:"links,omitempty"`
}

// Meta is the agent registration sent (encrypted) in the hello message.
type Meta struct {
	ID        string `json:"id"`
	Version   string `json:"version"`
	Hostname  string `json:"hostname"`
	Username  string `json:"username"`
	UID       string `json:"uid"`
	GID       string `json:"gid"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	PID       string `json:"pid"`
	CWD       string `json:"cwd"`
	GoVersion string `json:"goversion"`
	Addrs     string `json:"addrs"`
	SleepSec  int    `json:"sleep_seconds,omitempty"`
	Jitter    string `json:"jitter,omitempty"`
}

// Task is a queued command for an implant.
type Task struct {
	ID   string   `json:"id"`
	Cmd  string   `json:"cmd"`
	Args []string `json:"args,omitempty"`
}

// Result is a completed task returned by an implant.
type Result struct {
	TaskID string `json:"task_id"`
	Data   string `json:"data,omitempty"`
	Error  string `json:"error,omitempty"`
}
