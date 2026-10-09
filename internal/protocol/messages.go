package protocol



const AgentVersion = "0.15"





const TransportProtocolVersion = "1"


type Envelope struct {

	SessionID string `json:"sid,omitempty"`

	Type string `json:"type"`

	Pub  []byte `json:"pub,omitempty"`
	Salt []byte `json:"salt,omitempty"`

	Nonce []byte `json:"nonce,omitempty"`
	Ct    []byte `json:"ct,omitempty"`
	Err   string `json:"err,omitempty"`
}



type StreamMsg struct {
	ID   string `json:"id"`
	Op   string `json:"op"`
	Addr string `json:"addr,omitempty"`
	Data []byte `json:"data,omitempty"`
	Err  string `json:"err,omitempty"`
}





type LinkEnvelope struct {
	ID       string    `json:"id"`
	Envelope *Envelope `json:"envelope,omitempty"`
	Err      string    `json:"err,omitempty"`
}


type Inner struct {


	Type    string         `json:"type"`
	Meta    *Meta          `json:"meta,omitempty"`
	Results []Result       `json:"results,omitempty"`
	Tasks   []Task         `json:"tasks,omitempty"`
	Streams []StreamMsg    `json:"streams,omitempty"`
	Links   []LinkEnvelope `json:"links,omitempty"`
}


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


type Task struct {
	ID   string   `json:"id"`
	Cmd  string   `json:"cmd"`
	Args []string `json:"args,omitempty"`
}


type Result struct {
	TaskID string `json:"task_id"`
	Data   string `json:"data,omitempty"`
	Error  string `json:"error,omitempty"`
}
