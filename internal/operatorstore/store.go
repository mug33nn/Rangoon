package operatorstore

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"rangoon/internal/operatorapi"
)

type Store struct {
	mu        sync.Mutex
	path      string
	auditPath string
	logDir    string
	state     stateFile
}

type stateFile struct {
	Sessions  map[string]sessionRecord              `json:"sessions"`
	Listeners map[string]operatorapi.Listener       `json:"listeners,omitempty"`
	Downloads map[string]operatorapi.DownloadRecord `json:"downloads,omitempty"`
	Uploads   map[string]operatorapi.UploadRecord   `json:"uploads,omitempty"`
}

type sessionRecord struct {
	Session operatorapi.Session `json:"session"`
	Tasks   []operatorapi.Task  `json:"tasks,omitempty"`
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	logDir := filepath.Join(dir, "logs")
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		return nil, err
	}
	st := &Store{
		path:      filepath.Join(dir, "operator-state.json"),
		auditPath: filepath.Join(dir, "audit.jsonl"),
		logDir:    logDir,
		state: stateFile{
			Sessions:  make(map[string]sessionRecord),
			Listeners: make(map[string]operatorapi.Listener),
			Downloads: make(map[string]operatorapi.DownloadRecord),
			Uploads:   make(map[string]operatorapi.UploadRecord),
		},
	}
	if err := st.load(); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *Store) load() error {
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return nil
	}
	if err := json.Unmarshal(b, &s.state); err != nil {
		return err
	}
	if s.state.Sessions == nil {
		s.state.Sessions = make(map[string]sessionRecord)
	}
	if s.state.Listeners == nil {
		s.state.Listeners = make(map[string]operatorapi.Listener)
	}
	if s.state.Downloads == nil {
		s.state.Downloads = make(map[string]operatorapi.DownloadRecord)
	}
	if s.state.Uploads == nil {
		s.state.Uploads = make(map[string]operatorapi.UploadRecord)
	}
	return nil
}

func (s *Store) saveLocked() error {
	tmp := s.path + ".tmp"
	b, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) UpsertSession(sess operatorapi.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := s.state.Sessions[sess.ID]
	if rec.Session.ID == "" {
		rec.Session = sess
	} else {
		note, tags := rec.Session.Note, append([]string(nil), rec.Session.Tags...)
		rec.Session = sess
		rec.Session.Note = note
		rec.Session.Tags = tags
	}
	s.state.Sessions[sess.ID] = rec
	return s.saveLocked()
}

func (s *Store) SetNote(sessionID, note string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := s.state.Sessions[sessionID]
	rec.Session.ID = sessionID
	rec.Session.Note = note
	s.state.Sessions[sessionID] = rec
	return s.saveLocked()
}

func (s *Store) SetTags(sessionID string, tags []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := s.state.Sessions[sessionID]
	rec.Session.ID = sessionID
	rec.Session.Tags = normalizeTags(tags)
	s.state.Sessions[sessionID] = rec
	return s.saveLocked()
}

func (s *Store) MergeTask(task operatorapi.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := s.state.Sessions[task.SessionID]
	rec.Session.ID = task.SessionID
	found := false
	for i := range rec.Tasks {
		if rec.Tasks[i].ID == task.ID {
			if task.Operator == "" {
				task.Operator = rec.Tasks[i].Operator
			}
			rec.Tasks[i] = task
			found = true
			break
		}
	}
	if !found {
		rec.Tasks = append(rec.Tasks, task)
	}
	s.state.Sessions[task.SessionID] = rec
	return s.saveLocked()
}

func (s *Store) SetTaskOperator(sessionID, taskID, operator string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := s.state.Sessions[sessionID]
	for i := range rec.Tasks {
		if rec.Tasks[i].ID == taskID {
			rec.Tasks[i].Operator = strings.TrimSpace(operator)
			s.state.Sessions[sessionID] = rec
			return s.saveLocked()
		}
	}
	return os.ErrNotExist
}

func (s *Store) Sessions() []operatorapi.Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]operatorapi.Session, 0, len(s.state.Sessions))
	for _, rec := range s.state.Sessions {
		out = append(out, cloneSession(rec.Session))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].LastSeen.After(out[j].LastSeen)
	})
	return out
}

func (s *Store) Session(sessionID string) (operatorapi.Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.state.Sessions[sessionID]
	return cloneSession(rec.Session), ok
}

func (s *Store) RemoveSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.state.Sessions[sessionID]; !ok {
		return os.ErrNotExist
	}
	delete(s.state.Sessions, sessionID)
	return s.saveLocked()
}

func (s *Store) UpsertDownload(rec operatorapi.DownloadRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec.ID == "" {
		return errors.New("download ID is required")
	}
	if s.state.Downloads == nil {
		s.state.Downloads = make(map[string]operatorapi.DownloadRecord)
	}
	s.state.Downloads[rec.ID] = rec
	return s.saveLocked()
}

func (s *Store) Downloads() []operatorapi.DownloadRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]operatorapi.DownloadRecord, 0, len(s.state.Downloads))
	for _, rec := range s.state.Downloads {
		out = append(out, rec)
	}
	sort.SliceStable(out, func(i, j int) bool {
		left := out[i].CompletedAt
		if left.IsZero() {
			left = out[i].RequestedAt
		}
		right := out[j].CompletedAt
		if right.IsZero() {
			right = out[j].RequestedAt
		}
		return left.After(right)
	})
	return out
}

func (s *Store) Download(downloadID string) (operatorapi.DownloadRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.state.Downloads[strings.TrimSpace(downloadID)]
	return rec, ok
}

func (s *Store) DownloadByTask(sessionID, taskID string) (operatorapi.DownloadRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, rec := range s.state.Downloads {
		if rec.SessionID != sessionID {
			continue
		}
		if rec.TaskID == taskID || rec.CurrentTaskID == taskID {
			return rec, true
		}
		for _, id := range rec.TaskIDs {
			if id == taskID {
				return rec, true
			}
		}
	}
	return operatorapi.DownloadRecord{}, false
}

func (s *Store) RemoveDownload(downloadID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	downloadID = strings.TrimSpace(downloadID)
	if _, ok := s.state.Downloads[downloadID]; !ok {
		return os.ErrNotExist
	}
	delete(s.state.Downloads, downloadID)
	return s.saveLocked()
}

func (s *Store) UpsertUpload(rec operatorapi.UploadRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec.ID == "" {
		return errors.New("upload ID is required")
	}
	if s.state.Uploads == nil {
		s.state.Uploads = make(map[string]operatorapi.UploadRecord)
	}
	s.state.Uploads[rec.ID] = rec
	return s.saveLocked()
}

func (s *Store) Uploads() []operatorapi.UploadRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]operatorapi.UploadRecord, 0, len(s.state.Uploads))
	for _, rec := range s.state.Uploads {
		out = append(out, rec)
	}
	sort.SliceStable(out, func(i, j int) bool {
		left := out[i].CompletedAt
		if left.IsZero() {
			left = out[i].RequestedAt
		}
		right := out[j].CompletedAt
		if right.IsZero() {
			right = out[j].RequestedAt
		}
		return left.After(right)
	})
	return out
}

func (s *Store) Upload(uploadID string) (operatorapi.UploadRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.state.Uploads[strings.TrimSpace(uploadID)]
	return rec, ok
}

func (s *Store) UploadByTask(sessionID, taskID string) (operatorapi.UploadRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, rec := range s.state.Uploads {
		if rec.SessionID != sessionID {
			continue
		}
		if rec.TaskID == taskID || rec.CurrentTaskID == taskID {
			return rec, true
		}
		for _, id := range rec.TaskIDs {
			if id == taskID {
				return rec, true
			}
		}
	}
	return operatorapi.UploadRecord{}, false
}

func (s *Store) RemoveUpload(uploadID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	uploadID = strings.TrimSpace(uploadID)
	if _, ok := s.state.Uploads[uploadID]; !ok {
		return os.ErrNotExist
	}
	delete(s.state.Uploads, uploadID)
	return s.saveLocked()
}

func (s *Store) SaveListener(listener operatorapi.Listener) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	listener.Name = strings.TrimSpace(listener.Name)
	if listener.Name == "" {
		return errors.New("listener name is required")
	}
	listener.Type = strings.TrimSpace(listener.Type)
	listener.BindAddr = strings.TrimSpace(listener.BindAddr)
	listener.PublicURL = strings.TrimSpace(listener.PublicURL)
	listener.Status = ""
	listener.Error = ""
	listener.StartedAt = time.Time{}
	s.state.Listeners[listener.Name] = listener
	return s.saveLocked()
}

func (s *Store) RemoveListener(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.state.Listeners, strings.TrimSpace(name))
	return s.saveLocked()
}

func (s *Store) Listeners() []operatorapi.Listener {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]operatorapi.Listener, 0, len(s.state.Listeners))
	for _, listener := range s.state.Listeners {
		out = append(out, listener)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

func (s *Store) Tasks(sessionID string) []operatorapi.Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := s.state.Sessions[sessionID]
	out := make([]operatorapi.Task, len(rec.Tasks))
	copy(out, rec.Tasks)
	return out
}

func (s *Store) Audit(ev operatorapi.AuditEvent) {
	if ev.At.IsZero() {
		ev.At = time.Now()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = appendJSONL(s.auditPath, ev)
}

func (s *Store) LogSession(sess operatorapi.Session, event string) {
	if event == "" {
		event = "session"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = appendJSONL(filepath.Join(s.logDir, "sessions.jsonl"), map[string]any{
		"at":            time.Now(),
		"event":         event,
		"session_id":    sess.ID,
		"live":          sess.Live,
		"listener_name": sess.ListenerName,
		"listener_type": sess.ListenerType,
		"last_seen":     sess.LastSeen,
		"metadata":      sess.Meta,
		"note":          sess.Note,
		"tags":          sess.Tags,
	})
}

func (s *Store) LogTask(task operatorapi.Task, event string) {
	if event == "" {
		event = "task"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = appendJSONL(filepath.Join(s.logDir, "tasks.jsonl"), map[string]any{
		"at":         time.Now(),
		"event":      event,
		"session_id": task.SessionID,
		"task_id":    task.ID,
		"cmd":        task.Cmd,
		"args":       task.Args,
		"operator":   task.Operator,
		"state":      task.State,
		"queued_at":  task.QueuedAt,
		"sent_at":    task.SentAt,
		"done_at":    task.DoneAt,
		"expires_at": task.ExpiresAt,
	})
}

func (s *Store) LogResult(ev operatorapi.ResultEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = appendJSONL(filepath.Join(s.logDir, "results.jsonl"), ev)
}

func (s *Store) LogOperatorCommand(ev operatorapi.OperatorCommandEvent) {
	if ev.At.IsZero() {
		ev.At = time.Now()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = appendJSONL(filepath.Join(s.logDir, "operator_terminal.jsonl"), ev)
}

func (s *Store) TerminalLog(sessionID string) []operatorapi.OperatorCommandEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.Open(filepath.Join(s.logDir, "operator_terminal.jsonl"))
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
		if sessionID == "" || ev.SessionID == sessionID {
			events = append(events, ev)
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].At.Before(events[j].At)
	})
	return events
}

func (s *Store) Results(sessionID string) []operatorapi.ResultEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.Open(filepath.Join(s.logDir, "results.jsonl"))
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
		if sessionID == "" || ev.SessionID == sessionID {
			events = append(events, ev)
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].At.Before(events[j].At)
	})
	return events
}

func appendJSONL(path string, v any) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(v)
}

func (s *Store) AuditEvents(limit int) []operatorapi.AuditEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.Open(s.auditPath)
	if err != nil {
		return nil
	}
	defer f.Close()
	var events []operatorapi.AuditEvent
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		var ev operatorapi.AuditEvent
		if json.Unmarshal(scanner.Bytes(), &ev) == nil {
			events = append(events, ev)
		}
	}
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	return events
}

func (s *Store) ExportSession(sessionID string) (*operatorapi.SessionExport, error) {
	sess, ok := s.Session(sessionID)
	if !ok {
		return nil, os.ErrNotExist
	}
	var audit []operatorapi.AuditEvent
	for _, ev := range s.AuditEvents(0) {
		if ev.SessionID == sessionID {
			audit = append(audit, ev)
		}
	}
	return &operatorapi.SessionExport{
		Session: sess,
		Tasks:   s.Tasks(sessionID),
		Results: s.Results(sessionID),
		Audit:   audit,
	}, nil
}

func normalizeTags(tags []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, tag := range tags {
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		out = append(out, tag)
	}
	sort.Strings(out)
	return out
}

func cloneSession(sess operatorapi.Session) operatorapi.Session {
	sess.Tags = append([]string(nil), sess.Tags...)
	return sess
}
