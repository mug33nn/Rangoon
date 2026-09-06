package server

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"rangoon/internal/protocol"
)

// TaskInfo tracks a task's lifecycle for the console.
type TaskInfo struct {
	ID        string
	Cmd       string
	Args      []string
	State     string // queued | sent | running | completed | failed | expired
	QueuedAt  time.Time
	SentAt    time.Time
	DoneAt    time.Time
	ExpiresAt time.Time
}

// Session is one connected implant.
type Session struct {
	mu           sync.Mutex
	ID           string
	Priv         *ecdh.PrivateKey // ephemeral X25519 for this session
	Key          []byte           // derived AES-256 session key
	Meta         *protocol.Meta
	LastSeen     time.Time
	ListenerName string
	ListenerType string
	Tasks        []protocol.Task   // queued, not yet delivered
	Results      []protocol.Result // full history
	TaskLog      []*TaskInfo       // every task, in order
	PendingOp    map[string]string // taskID -> console-side action ("download:<path>")

	streams map[string]*streamState // tunneled connections (SOCKS/rportfwd)
	down    []protocol.StreamMsg    // pending server->agent stream messages
	// agent data that arrived before an rdial completed (rportfwd),
	// flushed in order once the destination connection is registered
	upPending map[string][]protocol.StreamMsg
}

// Server is the session registry and task router. Everything the console
// (and, later, a GUI client over RPC) does goes through these methods -
// this is the API seam.
type Server struct {
	mu       sync.Mutex
	sessions map[string]*Session
	psk      string
	taskSeq  uint64
	autorun  []string // task names enqueued automatically on new sessions

	streamSeq    uint64
	socksLn      net.Listener
	socksSessID  string
	socksStarted time.Time

	// OnTaskSent, if set, is invoked when a queued task is delivered to
	// the implant on a check-in (the implant executes immediately).
	OnTaskSent func(s *Session, ti *TaskInfo)

	// OnResult, if set, is invoked (outside the HTTP handler) for every
	// result an implant returns.
	OnResult func(s *Session, r protocol.Result)

	sessionHandlers  []func(*Session)
	taskSentHandlers []func(*Session, *TaskInfo)
	resultHandlers   []func(*Session, protocol.Result)
}

func New(psk string) *Server {
	return &Server{
		sessions: make(map[string]*Session),
		psk:      psk,
	}
}

func (s *Server) PSK() string { return s.psk }

// SetResultHandler registers the operator-side callback invoked for each
// result returned by an implant.
func (s *Server) SetResultHandler(handler func(*Session, protocol.Result)) {
	s.OnResult = handler
}

func (s *Server) AddSessionHandler(handler func(*Session)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessionHandlers = append(s.sessionHandlers, handler)
}

func (s *Server) AddTaskSentHandler(handler func(*Session, *TaskInfo)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.taskSentHandlers = append(s.taskSentHandlers, handler)
}

func (s *Server) AddResultHandler(handler func(*Session, protocol.Result)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resultHandlers = append(s.resultHandlers, handler)
}

func (s *Server) Sessions() []*Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		out = append(out, sess)
	}
	return out
}

func (s *Server) Get(idOrIndex string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	// match by ID prefix, else by 1-based listing index
	for _, sess := range s.sessions {
		if len(idOrIndex) <= len(sess.ID) && sess.ID[:len(idOrIndex)] == idOrIndex {
			return sess
		}
	}
	return nil
}

// Remove deletes a session from the active in-memory registry.
func (s *Server) Remove(idOrIndex string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.sessions {
		if len(idOrIndex) <= len(id) && id[:len(idOrIndex)] == idOrIndex {
			delete(s.sessions, id)
			if s.socksSessID == id {
				if s.socksLn != nil {
					_ = s.socksLn.Close()
				}
				s.socksLn = nil
				s.socksSessID = ""
				s.socksStarted = time.Time{}
			}
			return true
		}
	}
	return false
}

// SetSessionListener annotates a session with the listener that received it.
func (s *Server) SetSessionListener(sessionID, listenerName, listenerType string) {
	if sessionID == "" || listenerName == "" {
		return
	}
	sess := s.Get(sessionID)
	if sess == nil {
		return
	}
	sess.mu.Lock()
	sess.ListenerName = listenerName
	sess.ListenerType = listenerType
	sess.mu.Unlock()
}

// HandleInit processes a handshake init envelope and returns init_ack.
func (s *Server) HandleInit(env *protocol.Envelope) (*protocol.Envelope, error) {
	implantPub, err := ecdh.X25519().NewPublicKey(env.Pub)
	if err != nil {
		return nil, fmt.Errorf("bad implant public key: %w", err)
	}

	priv, err := protocol.GenerateKeyPair()
	if err != nil {
		return nil, err
	}
	shared, err := priv.ECDH(implantPub)
	if err != nil {
		return nil, err
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	key, err := protocol.NewSessionKey(shared, s.psk, salt, env.Pub, priv.PublicKey().Bytes())
	if err != nil {
		return nil, err
	}

	sid := make([]byte, 8)
	if _, err := rand.Read(sid); err != nil {
		return nil, err
	}

	sess := &Session{
		ID:        hex.EncodeToString(sid),
		Priv:      priv,
		Key:       key,
		LastSeen:  time.Now(),
		PendingOp: make(map[string]string),
		upPending: make(map[string][]protocol.StreamMsg),
	}

	s.mu.Lock()
	s.sessions[sess.ID] = sess
	s.mu.Unlock()

	return &protocol.Envelope{
		SessionID: sess.ID,
		Type:      "init_ack",
		Pub:       priv.PublicKey().Bytes(),
		Salt:      salt,
	}, nil
}

// HandleMsg decrypts a post-handshake envelope, ingests results/hello,
// and returns the next batch of tasks (encrypted).
func (s *Server) HandleMsg(env *protocol.Envelope) (*protocol.Envelope, error) {
	sess := s.Get(env.SessionID)
	if sess == nil {
		return &protocol.Envelope{Type: "error", Err: "unknown session"}, nil
	}

	plaintext, err := protocol.Open(sess.Key, env.Nonce, env.Ct)
	if err != nil {
		return nil, fmt.Errorf("decrypt failed for %s: %w", sess.ID, err)
	}

	var inner protocol.Inner
	if err := unmarshalStrict(plaintext, &inner); err != nil {
		return nil, fmt.Errorf("bad inner message: %w", err)
	}

	sess.mu.Lock()
	sess.LastSeen = time.Now()
	if inner.Meta != nil {
		sess.Meta = inner.Meta
	}
	if inner.Type == "link_tcp" {
		sess.mu.Unlock()
		return s.handleLinkedEnvelopes(sess, inner.Links)
	}

	isHello := inner.Type == "hello"
	var reply protocol.Inner
	switch inner.Type {
	case "hello":
		reply.Type = "ok"
	case "ping":
		reply.Type = "ok"
	case "results":
		sess.Results = append(sess.Results, inner.Results...)
		for _, r := range inner.Results {
			markTaskDone(sess, &r)
		}
		reply.Type = "ok"
	}
	var sent []*TaskInfo
	expireQueuedTasks(sess, time.Now())
	if len(sess.Tasks) > 0 {
		reply.Type = "tasks"
		reply.Tasks = sess.Tasks
		sess.Tasks = nil
		for _, t := range reply.Tasks {
			for _, ti := range sess.TaskLog {
				if ti.ID == t.ID {
					ti.State = "running"
					ti.SentAt = time.Now()
					sent = append(sent, ti)
					break
				}
			}
		}
	}
	// drain downstream stream queue inline: sess.mu is already held and
	// sync.Mutex is not reentrant
	reply.Streams = sess.down
	sess.down = nil
	sess.mu.Unlock()

	// route agent-originated stream traffic (dial results, data, closes);
	// async so a slow operator connection never delays the beacon reply
	if len(inner.Streams) > 0 {
		go s.handleAgentStreams(sess, inner.Streams)
	}

	// fire autorun tasks for newly registered sessions
	if isHello {
		s.mu.Lock()
		autorun := append([]string(nil), s.autorun...)
		s.mu.Unlock()
		for _, line := range autorun {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				_, _ = s.Enqueue(sess, fields[0], fields[1:])
			}
		}
	}

	var sessionHandlers []func(*Session)
	var taskSentHandlers []func(*Session, *TaskInfo)
	var resultHandlers []func(*Session, protocol.Result)
	s.mu.Lock()
	sessionHandlers = append(sessionHandlers, s.sessionHandlers...)
	taskSentHandlers = append(taskSentHandlers, s.taskSentHandlers...)
	resultHandlers = append(resultHandlers, s.resultHandlers...)
	s.mu.Unlock()

	if isHello {
		for _, handler := range sessionHandlers {
			handler(sess)
		}
	}

	if s.OnTaskSent != nil {
		for _, ti := range sent {
			s.OnTaskSent(sess, ti)
		}
	}
	for _, handler := range taskSentHandlers {
		for _, ti := range sent {
			handler(sess, ti)
		}
	}

	if inner.Type == "results" && s.OnResult != nil {
		for _, r := range inner.Results {
			s.OnResult(sess, r)
		}
	}
	if inner.Type == "results" {
		for _, handler := range resultHandlers {
			for _, r := range inner.Results {
				handler(sess, r)
			}
		}
	}

	nonce, ct, err := protocol.Seal(sess.Key, marshal(&reply))
	if err != nil {
		return nil, err
	}
	return &protocol.Envelope{
		SessionID: sess.ID,
		Type:      "msg",
		Nonce:     nonce,
		Ct:        ct,
	}, nil
}

// markTaskDone transitions a task to completed/failed. Caller holds sess.mu.
func markTaskDone(sess *Session, r *protocol.Result) {
	for _, ti := range sess.TaskLog {
		if ti.ID == r.TaskID {
			ti.DoneAt = time.Now()
			if r.Error != "" {
				ti.State = "failed"
			} else {
				ti.State = "completed"
			}
			return
		}
	}
}

func (s *Server) handleLinkedEnvelopes(parent *Session, links []protocol.LinkEnvelope) (*protocol.Envelope, error) {
	reply := protocol.Inner{
		Type:  "link_tcp",
		Links: make([]protocol.LinkEnvelope, 0, len(links)),
	}
	for _, link := range links {
		out := protocol.LinkEnvelope{ID: link.ID}
		if link.Envelope == nil {
			out.Err = "empty linked envelope"
			reply.Links = append(reply.Links, out)
			continue
		}
		out.Envelope = s.HandleLinkedEnvelope(parent, link.Envelope)
		reply.Links = append(reply.Links, out)
	}
	nonce, ct, err := protocol.Seal(parent.Key, marshal(&reply))
	if err != nil {
		return nil, err
	}
	return &protocol.Envelope{
		SessionID: parent.ID,
		Type:      "msg",
		Nonce:     nonce,
		Ct:        ct,
	}, nil
}

func (s *Server) HandleLinkedEnvelope(parent *Session, env *protocol.Envelope) *protocol.Envelope {
	resp := s.HandleEnvelope(env)
	sessionID := env.SessionID
	if sessionID == "" && resp != nil {
		sessionID = resp.SessionID
	}
	if sessionID != "" {
		parentID := ""
		if parent != nil {
			parentID = parent.ID
		}
		listenerName := "link_tcp"
		if parentID != "" {
			listenerName = "link_tcp:" + shortSessionID(parentID)
		}
		s.SetSessionListener(sessionID, listenerName, "link_tcp")
	}
	return resp
}

func shortSessionID(id string) string {
	if len(id) <= 8 {
		return id
	}
	return id[:8]
}

// Enqueue appends a task to a session's queue.
func (s *Server) Enqueue(sess *Session, cmd string, args []string) (string, error) {
	return s.EnqueueWithTTL(sess, cmd, args, 0)
}

// EnqueueWithTTL appends a task to a session's queue and marks it expired if
// it is not delivered before ttl elapses. A zero ttl disables expiry.
func (s *Server) EnqueueWithTTL(sess *Session, cmd string, args []string, ttl time.Duration) (string, error) {
	s.mu.Lock()
	s.taskSeq++
	id := fmt.Sprintf("t%d", s.taskSeq)
	s.mu.Unlock()

	now := time.Now()
	expiresAt := time.Time{}
	if ttl > 0 {
		expiresAt = now.Add(ttl)
	}
	sess.mu.Lock()
	sess.Tasks = append(sess.Tasks, protocol.Task{ID: id, Cmd: cmd, Args: append([]string(nil), args...)})
	sess.TaskLog = append(sess.TaskLog, &TaskInfo{
		ID:        id,
		Cmd:       cmd,
		Args:      append([]string(nil), args...),
		State:     "queued",
		QueuedAt:  now,
		ExpiresAt: expiresAt,
	})
	sess.mu.Unlock()

	return id, nil
}

// expireQueuedTasks removes undelivered tasks whose TTL elapsed. Caller holds
// sess.mu.
func expireQueuedTasks(sess *Session, now time.Time) {
	if len(sess.Tasks) == 0 {
		return
	}
	keep := sess.Tasks[:0]
	expired := make(map[string]bool)
	for _, task := range sess.Tasks {
		var info *TaskInfo
		for _, ti := range sess.TaskLog {
			if ti.ID == task.ID {
				info = ti
				break
			}
		}
		if info != nil && !info.ExpiresAt.IsZero() && now.After(info.ExpiresAt) {
			info.State = "expired"
			info.DoneAt = now
			expired[task.ID] = true
			continue
		}
		keep = append(keep, task)
	}
	for _, ti := range sess.TaskLog {
		if expired[ti.ID] && ti.DoneAt.IsZero() {
			ti.DoneAt = now
		}
	}
	sess.Tasks = keep
}

// TaskLog returns a copy of the session's task history.
func (s *Server) TaskLog(sess *Session) []*TaskInfo {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	out := make([]*TaskInfo, len(sess.TaskLog))
	copy(out, sess.TaskLog)
	return out
}

// CancelQueuedTask removes an undelivered queued task. Sent/running tasks are
// already with the agent and require agent-side cooperative cancellation.
func (s *Server) CancelQueuedTask(sess *Session, taskID string) bool {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return false
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	removed := false
	keep := sess.Tasks[:0]
	for _, task := range sess.Tasks {
		if task.ID == taskID {
			removed = true
			continue
		}
		keep = append(keep, task)
	}
	sess.Tasks = keep
	if !removed {
		return false
	}
	now := time.Now()
	for _, ti := range sess.TaskLog {
		if ti.ID == taskID && ti.State == "queued" {
			ti.State = "cancelled"
			ti.DoneAt = now
			return true
		}
	}
	return true
}

// Outstanding returns the number of tasks still queued or running for
// the session - used by the console to suppress the prompt while a
// task is in flight.
func (s *Server) Outstanding(sess *Session) int {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	n := 0
	for _, ti := range sess.TaskLog {
		if ti.State == "queued" || ti.State == "sent" || ti.State == "running" {
			n++
		}
	}
	return n
}

// SetAutorun replaces the list of tasks auto-enqueued on new sessions.
func (s *Server) SetAutorun(tasks []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.autorun = tasks
}

// Autorun returns the current autorun task list.
func (s *Server) Autorun() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.autorun...)
}

// SetPendingOp records a console-side follow-up for a task's result.
func (s *Server) SetPendingOp(sess *Session, taskID, op string) {
	sess.mu.Lock()
	sess.PendingOp[taskID] = op
	sess.mu.Unlock()
}

// PopPendingOp claims a pending follow-up, if any.
func (s *Server) PopPendingOp(sess *Session, taskID string) (string, bool) {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	op, ok := sess.PendingOp[taskID]
	if ok {
		delete(sess.PendingOp, taskID)
	}
	return op, ok
}
