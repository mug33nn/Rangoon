package console

import (
	"time"

	"rangoon/internal/operatorapi"
)

// OperatorService is the behavior the interactive console needs from the
// server. Keeping this boundary explicit makes it possible to add another
// operator client later without moving console concerns back into the server.
type OperatorService interface {
	PSK() string
	ListenerAddr() string
	Health() operatorapi.Health
	Sessions() []operatorapi.Session
	History() []operatorapi.Session
	Get(idOrIndex string) *operatorapi.Session
	Enqueue(sessionID string, cmd string, args []string) (string, error)
	EnqueueWithTTL(sessionID string, cmd string, args []string, ttl time.Duration) (string, error)
	TaskLog(sessionID string) []operatorapi.Task
	CancelTask(sessionID, taskID string) error
	Outstanding(sessionID string) int
	StartSocks(sessionID string, port int) (string, error)
	StopSocks() bool
	Autorun() []string
	SetAutorun(tasks []string)
	SetSessionNote(sessionID, note string) error
	SetSessionTags(sessionID string, tags []string) error
	AuditEvents(limit int) []operatorapi.AuditEvent
	ExportSession(sessionID string) (*operatorapi.SessionExport, error)
	OperatorClients() []operatorapi.OperatorClient
	Listeners() []operatorapi.Listener
	AddListener(name, bindAddr, publicURL string) error
	AddListenerWithType(transportType, name, bindAddr, publicURL string) error
	StopListener(name string) error
	AgentMTLSBundle() (*operatorapi.AgentMTLSBundle, error)
	AddResultHandler(handler func(operatorapi.ResultEvent))
}
