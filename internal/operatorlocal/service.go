package operatorlocal

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	neturl "net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"rangoon/internal/operatorapi"
	"rangoon/internal/operatorstore"
	"rangoon/internal/protocol"
	"rangoon/internal/server"
	"rangoon/internal/transport"
	"rangoon/internal/transport/httpsbeacon"
	quictransport "rangoon/internal/transport/quic"
	"rangoon/internal/transport/tcpbeacon"
	"rangoon/internal/transport/websockettls"
)

const downloadChunkSize = 512 * 1024

const uploadChunkSize = 512 * 1024

type Service struct {
	srv          *server.Server
	store        *operatorstore.Store
	listenerAddr string
	startedAt    time.Time

	ctx       context.Context
	stateDir  string
	tlsHosts  []string
	rotateTLS bool

	mu        sync.Mutex
	listeners map[string]*listenerJob
}

func New(srv *server.Server, store *operatorstore.Store, listenerAddr string) *Service {
	return NewWithOptions(srv, store, Options{
		Context:      context.Background(),
		ListenerAddr: listenerAddr,
	})
}

type Options struct {
	Context      context.Context
	StateDir     string
	ListenerAddr string
	TLSHosts     []string
	RotateTLS    bool
}

type listenerJob struct {
	info      operatorapi.Listener
	cancel    context.CancelFunc
	transport transport.Listener
}

func NewWithOptions(srv *server.Server, store *operatorstore.Store, opts Options) *Service {
	if opts.Context == nil {
		opts.Context = context.Background()
	}
	svc := &Service{
		srv:          srv,
		store:        store,
		listenerAddr: opts.ListenerAddr,
		startedAt:    time.Now(),
		ctx:          opts.Context,
		stateDir:     opts.StateDir,
		tlsHosts:     append([]string(nil), opts.TLSHosts...),
		rotateTLS:    opts.RotateTLS,
		listeners:    make(map[string]*listenerJob),
	}
	srv.AddSessionHandler(func(sess *server.Session) {
		dto := fromServerSession(sess)
		_ = store.UpsertSession(dto)
		store.LogSession(dto, "session_seen")
		store.Audit(operatorapi.AuditEvent{
			Type:      "session_seen",
			SessionID: sess.ID,
			Message:   "session checked in",
		})
	})
	srv.AddTaskSentHandler(func(sess *server.Session, ti *server.TaskInfo) {
		task := fromServerTask(sess.ID, ti)
		_ = store.MergeTask(task)
		store.LogTask(task, "task_sent")
		store.Audit(operatorapi.AuditEvent{
			Type:      "task_sent",
			SessionID: sess.ID,
			TaskID:    ti.ID,
			Message:   ti.Cmd,
		})
	})
	srv.AddResultHandler(func(sess *server.Session, r protocol.Result) {
		for _, ti := range srv.TaskLog(sess) {
			if ti.ID == r.TaskID {
				task := fromServerTask(sess.ID, ti)
				_ = store.MergeTask(task)
				store.LogTask(task, "task_result")
				break
			}
		}
		result := operatorapi.ResultEvent{
			SessionID: sess.ID,
			TaskID:    r.TaskID,
			Data:      r.Data,
			Error:     r.Error,
			At:        time.Now(),
			Operator:  svc.taskOperator(sess.ID, r.TaskID),
		}
		if rec, handled := svc.handleDownloadResult(sess.ID, r); handled {
			result = downloadResultEvent(rec, r.TaskID)
		} else if rec, handled := svc.handleUploadResult(sess.ID, r); handled {
			result = uploadResultEvent(rec, r.TaskID)
		}
		typ := "task_completed"
		if r.Error != "" {
			typ = "task_failed"
		}
		store.Audit(operatorapi.AuditEvent{
			Type:      typ,
			SessionID: sess.ID,
			TaskID:    r.TaskID,
			Message:   r.Error,
		})
		store.LogResult(result)
	})
	return svc
}

func (s *Service) PSK() string { return s.srv.PSK() }

func (s *Service) ListenerAddr() string { return s.listenerAddr }

func (s *Service) Health() operatorapi.Health {
	return operatorapi.Health{
		Status:       "ok",
		ListenerAddr: s.listenerAddr,
		Sessions:     len(s.Sessions()),
		StartedAt:    s.startedAt,
	}
}

func (s *Service) Listeners() []operatorapi.Listener {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]operatorapi.Listener, 0, len(s.listeners))
	for _, job := range s.listeners {
		out = append(out, job.info)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

func (s *Service) AddListener(name, bindAddr, publicURL string) error {
	return s.AddListenerWithType(transport.TypeHTTPSBeacon, name, bindAddr, publicURL)
}

func (s *Service) AddListenerWithType(transportType, name, bindAddr, publicURL string) error {
	transportType = transport.NormalizeType(strings.TrimSpace(transportType))
	name = strings.TrimSpace(name)
	bindAddr = strings.TrimSpace(bindAddr)
	publicURL = strings.TrimSpace(publicURL)
	if name == "" {
		return fmt.Errorf("listener name is required")
	}
	normalizedBind, err := normalizeBindAddr(bindAddr)
	if err != nil {
		return err
	}
	bindAddr = normalizedBind
	if publicURL == "" {
		publicURL = defaultPublicURLForTransport(transportType, bindAddr)
	}
	if err := validatePublicURL(transportType, publicURL); err != nil {
		return err
	}
	transportPath, err := transport.PathFromPublicURL(transportType, publicURL)
	if err != nil {
		return err
	}

	s.mu.Lock()
	if existing := s.listeners[name]; existing != nil && existing.info.Status != "stopped" && existing.info.Status != "failed" {
		s.mu.Unlock()
		return fmt.Errorf("listener %q already exists", name)
	}
	delete(s.listeners, name)
	ctx, cancel := context.WithCancel(s.ctx)
	job := &listenerJob{
		info: operatorapi.Listener{
			Name:      name,
			Type:      transportType,
			BindAddr:  bindAddr,
			PublicURL: publicURL,
			Status:    "starting",
			StartedAt: time.Now(),
		},
		cancel: cancel,
	}
	s.listeners[name] = job
	s.mu.Unlock()

	s.mu.Lock()
	rotateTLS := s.rotateTLS
	s.mu.Unlock()

	listener, err := s.newTransportListener(transport.Config{
		Name:      name,
		Type:      transportType,
		BindAddr:  bindAddr,
		PublicURL: publicURL,
		Path:      transportPath,
		Handler:   s.srv.BeaconHandler(),
		Envelope: func(env *protocol.Envelope) *protocol.Envelope {
			return s.srv.HandleEnvelopeForListener(name, transportType, env)
		},
		StateDir:  s.stateDir,
		TLSHosts:  s.tlsHosts,
		RotateTLS: rotateTLS,
	})
	if err != nil {
		s.markListenerFailed(name, err)
		cancel()
		return err
	}
	job.transport = listener
	if rotateTLS {
		s.mu.Lock()
		s.rotateTLS = false
		s.mu.Unlock()
	}
	ready := make(chan error, 1)
	go s.runListener(ctx, name, listener, ready)
	if err := <-ready; err != nil {
		s.markListenerFailed(name, err)
		cancel()
		return err
	}
	s.markListenerRunning(name)
	if err := s.store.SaveListener(operatorapi.Listener{
		Name:      name,
		Type:      transportType,
		BindAddr:  bindAddr,
		PublicURL: publicURL,
	}); err != nil {
		return fmt.Errorf("persist listener %q: %w", name, err)
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:    "listener_started",
		Message: name,
		Fields: map[string]any{
			"bind": bindAddr,
			"url":  publicURL,
		},
	})
	return nil
}

func (s *Service) StopListener(name string) error {
	name = strings.TrimSpace(name)
	s.mu.Lock()
	job := s.listeners[name]
	delete(s.listeners, name)
	s.mu.Unlock()
	if job != nil {
		job.cancel()
		if job.transport != nil {
			select {
			case <-job.transport.Done():
			case <-time.After(5 * time.Second):
				return fmt.Errorf("listener %q stop timed out", name)
			}
		}
	}
	if err := s.store.RemoveListener(name); err != nil {
		return fmt.Errorf("remove listener %q from store: %w", name, err)
	}
	s.store.Audit(operatorapi.AuditEvent{Type: "listener_stopped", Message: name})
	return nil
}

func (s *Service) UpdateListener(oldName, transportType, name, bindAddr, publicURL string) error {
	oldName = strings.TrimSpace(oldName)
	transportType = transport.NormalizeType(strings.TrimSpace(transportType))
	name = strings.TrimSpace(name)
	bindAddr = strings.TrimSpace(bindAddr)
	publicURL = strings.TrimSpace(publicURL)
	if oldName == "" {
		return fmt.Errorf("old listener name is required")
	}
	normalizedBind, err := normalizeBindAddr(bindAddr)
	if err != nil {
		return err
	}
	bindAddr = normalizedBind

	var old operatorapi.Listener
	found := false
	for _, listener := range s.Listeners() {
		if listener.Name == oldName {
			old = listener
			found = true
			break
		}
	}
	if !found {
		for _, listener := range s.store.Listeners() {
			if listener.Name == oldName {
				old = listener
				found = true
				break
			}
		}
	}
	if !found {
		return fmt.Errorf("listener %q not found", oldName)
	}

	if transportType == "" {
		transportType = transport.NormalizeType(old.Type)
	}
	if publicURL == "" {
		publicURL = defaultPublicURLForTransport(transportType, bindAddr)
	}

	if oldName == name &&
		transport.NormalizeType(old.Type) == transportType &&
		strings.TrimSpace(old.BindAddr) == bindAddr &&
		strings.TrimSpace(old.PublicURL) == publicURL {
		return nil
	}

	if err := s.StopListener(oldName); err != nil {
		return err
	}
	if err := s.AddListenerWithType(transportType, name, bindAddr, publicURL); err != nil {
		rollbackErr := s.AddListenerWithType(old.Type, old.Name, old.BindAddr, old.PublicURL)
		if rollbackErr != nil {
			return fmt.Errorf("update listener %q failed: %w; rollback failed: %v", oldName, err, rollbackErr)
		}
		return fmt.Errorf("update listener %q failed: %w; restored old listener", oldName, err)
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:    "listener_updated",
		Message: fmt.Sprintf("%s -> %s", oldName, name),
		Fields: map[string]any{
			"old_name": oldName,
			"name":     name,
			"type":     transportType,
			"bind":     bindAddr,
			"url":      publicURL,
		},
	})
	return nil
}

func (s *Service) RestoreListeners() []error {
	saved := s.store.Listeners()
	errs := make([]error, 0)
	for _, listener := range saved {
		if err := s.AddListenerWithType(listener.Type, listener.Name, listener.BindAddr, listener.PublicURL); err != nil {
			err = fmt.Errorf("restore listener %q: %w", listener.Name, err)
			errs = append(errs, err)
			s.store.Audit(operatorapi.AuditEvent{
				Type:    "listener_restore_failed",
				Message: err.Error(),
				Fields: map[string]any{
					"name": listener.Name,
					"type": listener.Type,
					"bind": listener.BindAddr,
					"url":  listener.PublicURL,
				},
			})
		}
	}
	return errs
}

func (s *Service) StopAllListeners(timeout time.Duration) error {
	s.mu.Lock()
	jobs := make(map[string]*listenerJob, len(s.listeners))
	for name, job := range s.listeners {
		jobs[name] = job
		if job.info.Status == "starting" || job.info.Status == "running" {
			job.info.Status = "stopping"
		}
	}
	s.mu.Unlock()

	for _, job := range jobs {
		job.cancel()
	}
	if len(jobs) == 0 {
		return nil
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	var shutdownErr error
	for name, job := range jobs {
		if job.transport == nil {
			continue
		}
		select {
		case <-job.transport.Done():
			err := job.transport.Err()
			if err != nil && shutdownErr == nil {
				shutdownErr = fmt.Errorf("listener %s shutdown failed: %w", name, err)
			}
		case <-timer.C:
			return fmt.Errorf("listener shutdown timed out")
		}
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:    "listeners_stopped",
		Message: fmt.Sprintf("%d listener(s)", len(jobs)),
	})
	return shutdownErr
}

func (s *Service) runListener(ctx context.Context, name string, listener transport.Listener, ready chan<- error) {
	listener.Start(ctx, ready)
	s.mu.Lock()
	defer s.mu.Unlock()
	job := s.listeners[name]
	if job == nil {
		return
	}
	if err := listener.Err(); err != nil {
		job.info.Status = "failed"
		job.info.Error = err.Error()
		return
	}
	job.info.Status = "stopped"
}

func (s *Service) newTransportListener(cfg transport.Config) (transport.Listener, error) {
	switch cfg.Type {
	case transport.TypeHTTPSBeacon:
		return httpsbeacon.New(cfg), nil
	case transport.TypeHTTPSMTLSBeacon:
		clientCAs, err := server.LoadAgentMTLSCAPool(s.stateDir)
		if err != nil {
			return nil, err
		}
		cfg.ClientAuth = tls.RequireAndVerifyClientCert
		cfg.ClientCAs = clientCAs
		return httpsbeacon.New(cfg), nil
	case transport.TypeWebSocketTLS:
		return websockettls.New(cfg), nil
	case transport.TypeQUIC:
		return quictransport.New(cfg), nil
	case transport.TypeTCPBeacon:
		return tcpbeacon.New(cfg), nil
	default:
		return nil, fmt.Errorf("unknown transport type %q", cfg.Type)
	}
}

func (s *Service) AgentMTLSBundle() (*operatorapi.AgentMTLSBundle, error) {
	bundle, err := server.LoadOrCreateAgentMTLSBundle(s.stateDir)
	if err != nil {
		return nil, err
	}
	return &operatorapi.AgentMTLSBundle{
		ServerCertPEM: bundle.ServerCertPEM,
		CACertPEM:     bundle.CACertPEM,
		ClientCertPEM: bundle.ClientCertPEM,
		ClientKeyPEM:  bundle.ClientKeyPEM,
	}, nil
}

func (s *Service) markListenerRunning(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job := s.listeners[name]; job != nil {
		job.info.Status = "running"
		job.info.Error = ""
	}
}

func (s *Service) markListenerFailed(name string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job := s.listeners[name]; job != nil {
		job.info.Status = "failed"
		job.info.Error = err.Error()
	}
}

func validatePublicURL(transportType, rawURL string) error {
	parsed, err := neturl.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("bad public URL: %w", err)
	}
	switch transportType {
	case transport.TypeHTTPSBeacon, transport.TypeHTTPSMTLSBeacon:
		if parsed.Scheme != "https" {
			return fmt.Errorf("public URL for %s must use https", transportType)
		}
	case transport.TypeWebSocketTLS:
		if parsed.Scheme != "wss" {
			return fmt.Errorf("public URL for %s must use wss", transportType)
		}
	case transport.TypeQUIC:
		if parsed.Scheme != "quic" {
			return fmt.Errorf("public URL for %s must use quic", transportType)
		}
	case transport.TypeTCPBeacon:
		if parsed.Scheme != "tcp" {
			return fmt.Errorf("public URL for %s must use tcp", transportType)
		}
	default:
		return fmt.Errorf("unknown transport type %q", transportType)
	}
	host := parsed.Hostname()
	if host == "" {
		return fmt.Errorf("public URL must include a host")
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		return fmt.Errorf("public URL must use a reachable IP/DNS name, not %s", host)
	}
	return nil
}

func normalizeBindAddr(bindAddr string) (string, error) {
	bindAddr = strings.TrimSpace(bindAddr)
	if bindAddr == "" {
		return "", fmt.Errorf("listener bind address is required")
	}
	if strings.Contains(bindAddr, "://") {
		return "", fmt.Errorf("listener bind address must be host:port, not a URL")
	}
	host, port, err := net.SplitHostPort(bindAddr)
	if err != nil {
		return "", fmt.Errorf("bad listener bind address %q: use host:port, for example 0.0.0.0:8443 or :8443", bindAddr)
	}
	if port == "" {
		return "", fmt.Errorf("listener bind address must include a port")
	}
	if host == "" {
		return net.JoinHostPort("", port), nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		return net.JoinHostPort("", port), nil
	}
	return net.JoinHostPort(host, port), nil
}

func defaultPublicURLForTransport(transportType, bindAddr string) string {
	scheme := "https"
	switch transportType {
	case transport.TypeWebSocketTLS:
		scheme = "wss"
	case transport.TypeQUIC:
		scheme = "quic"
	case transport.TypeTCPBeacon:
		scheme = "tcp"
	}
	host, port, err := net.SplitHostPort(bindAddr)
	if err != nil {
		return scheme + "://" + bindAddr
	}
	if host == "" {
		host = "127.0.0.1"
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		host = "127.0.0.1"
	}
	return scheme + "://" + net.JoinHostPort(host, port)
}

func (s *Service) Sessions() []operatorapi.Session {
	live := s.srv.Sessions()
	out := make([]operatorapi.Session, 0, len(live))
	for _, sess := range live {
		dto := fromServerSession(sess)
		if stored, ok := s.store.Session(sess.ID); ok {
			dto.Note = stored.Note
			dto.Tags = stored.Tags
		}
		_ = s.store.UpsertSession(dto)
		out = append(out, dto)
	}
	return out
}

func (s *Service) History() []operatorapi.Session {
	live := make(map[string]bool)
	for _, sess := range s.Sessions() {
		live[sess.ID] = true
	}
	history := s.store.Sessions()
	for i := range history {
		history[i].Live = live[history[i].ID]
	}
	return history
}

func (s *Service) Get(idOrIndex string) *operatorapi.Session {
	if n, err := strconv.Atoi(idOrIndex); err == nil {
		all := s.Sessions()
		if n >= 1 && n <= len(all) {
			return &all[n-1]
		}
	}
	for _, sess := range s.Sessions() {
		if strings.HasPrefix(sess.ID, idOrIndex) {
			return &sess
		}
	}
	return nil
}

func (s *Service) Enqueue(sessionID string, cmd string, args []string) (string, error) {
	return s.EnqueueWithTTL(sessionID, cmd, args, 0)
}

func (s *Service) EnqueueWithTTL(sessionID string, cmd string, args []string, ttl time.Duration) (string, error) {
	sess := s.srv.Get(sessionID)
	if sess == nil {
		return "", fmt.Errorf("session %s not found", sessionID)
	}
	id, err := s.srv.EnqueueWithTTL(sess, cmd, args, ttl)
	if err != nil {
		return "", err
	}
	for _, ti := range s.srv.TaskLog(sess) {
		if ti.ID == id {
			task := fromServerTask(sess.ID, ti)
			_ = s.store.MergeTask(task)
			s.store.LogTask(task, "task_queued")
			break
		}
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "task_queued",
		SessionID: sess.ID,
		TaskID:    id,
		Message:   cmd,
		Fields: map[string]any{
			"args": args,
		},
	})
	return id, nil
}

func (s *Service) LogOperatorCommand(ev operatorapi.OperatorCommandEvent) {
	ev.SessionID = strings.TrimSpace(ev.SessionID)
	if strings.TrimSpace(ev.Line) == "" {
		return
	}
	if ev.At.IsZero() {
		ev.At = time.Now()
	}
	if strings.TrimSpace(ev.Source) == "" {
		ev.Source = "operator-terminal"
	}
	if strings.TrimSpace(ev.LineType) == "" {
		ev.LineType = "output"
	}
	s.store.LogOperatorCommand(ev)
	s.store.Audit(operatorapi.AuditEvent{
		At:        ev.At,
		Type:      "operator_terminal_command",
		SessionID: ev.SessionID,
		Message:   ev.Line,
		Fields: map[string]any{
			"operator": ev.Operator,
			"source":   ev.Source,
		},
	})
}

func (s *Service) TerminalLog(sessionID string) []operatorapi.OperatorCommandEvent {
	return s.store.TerminalLog(strings.TrimSpace(sessionID))
}

func (s *Service) QueueDownload(sessionID, remotePath, operator string) (operatorapi.DownloadRecord, error) {
	sessionID = strings.TrimSpace(sessionID)
	remotePath = strings.TrimSpace(remotePath)
	if sessionID == "" {
		return operatorapi.DownloadRecord{}, fmt.Errorf("session ID is required")
	}
	if remotePath == "" {
		return operatorapi.DownloadRecord{}, fmt.Errorf("remote path is required")
	}
	sess := s.srv.Get(sessionID)
	if sess == nil {
		return operatorapi.DownloadRecord{}, fmt.Errorf("session %s not found", sessionID)
	}
	taskID, err := s.srv.Enqueue(sess, "download_chunk", []string{remotePath, "0", strconv.Itoa(downloadChunkSize)})
	if err != nil {
		return operatorapi.DownloadRecord{}, err
	}
	for _, ti := range s.srv.TaskLog(sess) {
		if ti.ID == taskID {
			task := fromServerTask(sess.ID, ti)
			_ = s.store.MergeTask(task)
			s.store.LogTask(task, "download_queued")
			break
		}
	}
	rec := operatorapi.DownloadRecord{
		ID:            makeDownloadID(sess.ID, taskID),
		SessionID:     sess.ID,
		TaskID:        taskID,
		CurrentTaskID: taskID,
		TaskIDs:       []string{taskID},
		Operator:      strings.TrimSpace(operator),
		RemotePath:    remotePath,
		Name:          filepath.Base(remotePath),
		Status:        "queued",
		ChunkSize:     downloadChunkSize,
		RequestedAt:   time.Now(),
	}
	if rec.Name == "." || rec.Name == "/" || rec.Name == "" {
		rec.Name = "download"
	}
	if err := s.store.UpsertDownload(rec); err != nil {
		return operatorapi.DownloadRecord{}, err
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "download_queued",
		SessionID: sess.ID,
		TaskID:    taskID,
		Message:   remotePath,
		Fields: map[string]any{
			"download_id": rec.ID,
			"operator":    rec.Operator,
		},
	})
	return rec, nil
}

func (s *Service) Downloads() []operatorapi.DownloadRecord {
	return s.store.Downloads()
}

func (s *Service) DownloadFile(downloadID string) ([]byte, error) {
	rec, ok := s.store.Download(downloadID)
	if !ok {
		return nil, fmt.Errorf("download %s not found", downloadID)
	}
	if rec.Status != "saved" {
		return nil, fmt.Errorf("download %s is not saved; status=%s", downloadID, rec.Status)
	}
	if rec.ServerPath == "" {
		return nil, fmt.Errorf("download %s has no server file path", downloadID)
	}
	data, err := os.ReadFile(rec.ServerPath)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (s *Service) DeleteDownload(downloadID string) error {
	rec, ok := s.store.Download(downloadID)
	if !ok {
		return fmt.Errorf("download %s not found", downloadID)
	}
	if rec.Status == "queued" || rec.Status == "downloading" {
		rec.Status = "cancelled"
		rec.Error = "cancelled by operator"
		rec.CompletedAt = time.Now()
		if rec.ServerPath != "" {
			_ = os.Remove(rec.ServerPath)
		}
		if err := s.store.UpsertDownload(rec); err != nil {
			return err
		}
		s.store.Audit(operatorapi.AuditEvent{
			Type:      "download_cancelled",
			SessionID: rec.SessionID,
			TaskID:    rec.CurrentTaskID,
			Message:   rec.RemotePath,
			Fields: map[string]any{
				"download_id": rec.ID,
			},
		})
		return nil
	}
	if rec.ServerPath != "" {
		info, err := os.Stat(rec.ServerPath)
		if err == nil {
			if info.IsDir() {
				return fmt.Errorf("refusing to delete directory: %s", rec.ServerPath)
			}
			if err := os.Remove(rec.ServerPath); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if err := s.store.RemoveDownload(downloadID); err != nil {
		return err
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "download_deleted",
		SessionID: rec.SessionID,
		TaskID:    rec.TaskID,
		Message:   rec.RemotePath,
		Fields: map[string]any{
			"download_id": rec.ID,
		},
	})
	return nil
}

func (s *Service) QueueUpload(sessionID, localName, remotePath string, data []byte, operator string) (operatorapi.UploadRecord, error) {
	sessionID = strings.TrimSpace(sessionID)
	remotePath = strings.TrimSpace(remotePath)
	localName = strings.TrimSpace(localName)
	if sessionID == "" {
		return operatorapi.UploadRecord{}, fmt.Errorf("session ID is required")
	}
	if remotePath == "" {
		return operatorapi.UploadRecord{}, fmt.Errorf("remote path is required")
	}
	if localName == "" {
		localName = filepath.Base(remotePath)
	}
	if len(data) == 0 {
		return operatorapi.UploadRecord{}, fmt.Errorf("upload data is empty")
	}
	sess := s.srv.Get(sessionID)
	if sess == nil {
		return operatorapi.UploadRecord{}, fmt.Errorf("session %s not found", sessionID)
	}
	id := makeUploadID(sess.ID)
	rec := operatorapi.UploadRecord{
		ID:          id,
		SessionID:   sess.ID,
		Operator:    strings.TrimSpace(operator),
		LocalName:   filepath.Base(localName),
		RemotePath:  remotePath,
		Size:        int64(len(data)),
		ChunkSize:   uploadChunkSize,
		Status:      "staged",
		RequestedAt: time.Now(),
		SHA256:      fmt.Sprintf("%x", sha256.Sum256(data)),
	}
	if rec.LocalName == "." || rec.LocalName == "/" || rec.LocalName == "" {
		rec.LocalName = "upload"
	}
	rec.ServerPath = s.uploadServerPath(rec)
	if err := os.MkdirAll(filepath.Dir(rec.ServerPath), 0o700); err != nil {
		return operatorapi.UploadRecord{}, err
	}
	if err := os.WriteFile(rec.ServerPath, data, 0o600); err != nil {
		return operatorapi.UploadRecord{}, err
	}
	taskID, err := s.queueUploadChunk(sess, rec, 0)
	if err != nil {
		return operatorapi.UploadRecord{}, err
	}
	rec.TaskID = taskID
	rec.CurrentTaskID = taskID
	rec.TaskIDs = []string{taskID}
	rec.Status = "queued"
	if err := s.store.UpsertUpload(rec); err != nil {
		return operatorapi.UploadRecord{}, err
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "upload_queued",
		SessionID: sess.ID,
		TaskID:    taskID,
		Message:   remotePath,
		Fields: map[string]any{
			"upload_id":  rec.ID,
			"operator":   rec.Operator,
			"local_name": rec.LocalName,
			"size":       rec.Size,
			"sha256":     rec.SHA256,
		},
	})
	return rec, nil
}

func (s *Service) Uploads() []operatorapi.UploadRecord {
	return s.store.Uploads()
}

func (s *Service) DeleteUpload(uploadID string) error {
	rec, ok := s.store.Upload(uploadID)
	if !ok {
		return fmt.Errorf("upload %s not found", uploadID)
	}
	if rec.Status == "queued" || rec.Status == "uploading" || rec.Status == "staged" {
		rec.Status = "cancelled"
		rec.Error = "cancelled by operator"
		rec.CompletedAt = time.Now()
		if err := s.store.UpsertUpload(rec); err != nil {
			return err
		}
		s.store.Audit(operatorapi.AuditEvent{
			Type:      "upload_cancelled",
			SessionID: rec.SessionID,
			TaskID:    rec.CurrentTaskID,
			Message:   rec.RemotePath,
			Fields: map[string]any{
				"upload_id": rec.ID,
			},
		})
		return nil
	}
	if rec.ServerPath != "" {
		info, err := os.Stat(rec.ServerPath)
		if err == nil {
			if info.IsDir() {
				return fmt.Errorf("refusing to delete directory: %s", rec.ServerPath)
			}
			if err := os.Remove(rec.ServerPath); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if err := s.store.RemoveUpload(uploadID); err != nil {
		return err
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "upload_deleted",
		SessionID: rec.SessionID,
		TaskID:    rec.TaskID,
		Message:   rec.RemotePath,
		Fields: map[string]any{
			"upload_id": rec.ID,
		},
	})
	return nil
}

func (s *Service) TaskLog(sessionID string) []operatorapi.Task {
	sess := s.srv.Get(sessionID)
	if sess == nil {
		return s.store.Tasks(sessionID)
	}
	taskLog := s.srv.TaskLog(sess)
	out := make([]operatorapi.Task, 0, len(taskLog))
	for _, ti := range taskLog {
		task := fromServerTask(sess.ID, ti)
		_ = s.store.MergeTask(task)
		out = append(out, task)
	}
	return out
}

func (s *Service) Results(sessionID string) []operatorapi.ResultEvent {
	return s.store.Results(strings.TrimSpace(sessionID))
}

func (s *Service) CancelTask(sessionID, taskID string) error {
	sessionID = strings.TrimSpace(sessionID)
	taskID = strings.TrimSpace(taskID)
	if sessionID == "" || taskID == "" {
		return fmt.Errorf("session ID and task ID are required")
	}
	sess := s.srv.Get(sessionID)
	if sess == nil {
		return fmt.Errorf("session %s not active; only queued active-session tasks can be cancelled", sessionID)
	}
	if !s.srv.CancelQueuedTask(sess, taskID) {
		return fmt.Errorf("task %s is not queued or was already sent", taskID)
	}
	for _, ti := range s.srv.TaskLog(sess) {
		if ti.ID == taskID {
			task := fromServerTask(sess.ID, ti)
			_ = s.store.MergeTask(task)
			s.store.LogTask(task, "task_cancelled")
			break
		}
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "task_cancelled",
		SessionID: sess.ID,
		TaskID:    taskID,
	})
	return nil
}

func (s *Service) SetTaskOperator(sessionID, taskID, operator string) error {
	operator = strings.TrimSpace(operator)
	if operator == "" {
		return nil
	}
	if err := s.store.SetTaskOperator(strings.TrimSpace(sessionID), strings.TrimSpace(taskID), operator); err != nil && !os.IsNotExist(err) {
		return err
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "task_operator_set",
		SessionID: strings.TrimSpace(sessionID),
		TaskID:    strings.TrimSpace(taskID),
		Fields: map[string]any{
			"operator": operator,
		},
	})
	return nil
}

func (s *Service) taskOperator(sessionID, taskID string) string {
	for _, task := range s.store.Tasks(strings.TrimSpace(sessionID)) {
		if task.ID == taskID {
			return task.Operator
		}
	}
	return ""
}

func (s *Service) Outstanding(sessionID string) int {
	sess := s.srv.Get(sessionID)
	if sess == nil {
		return 0
	}
	return s.srv.Outstanding(sess)
}

func (s *Service) StartSocks(sessionID string, port int) (string, error) {
	sess := s.srv.Get(sessionID)
	if sess == nil {
		return "", fmt.Errorf("session %s not found", sessionID)
	}
	addr, err := s.srv.StartSocks(sess, port)
	if err == nil {
		s.store.Audit(operatorapi.AuditEvent{Type: "socks_started", SessionID: sess.ID, Message: addr})
	}
	return addr, err
}

func (s *Service) StopSocks() bool {
	ok := s.srv.StopSocks()
	if ok {
		s.store.Audit(operatorapi.AuditEvent{Type: "socks_stopped"})
	}
	return ok
}

func (s *Service) Proxies() []operatorapi.ProxyPivot {
	addr, sessionID, started, ok := s.srv.SocksInfo()
	if !ok {
		return nil
	}
	return []operatorapi.ProxyPivot{{
		ID:        "socks",
		Type:      "socks5",
		SessionID: sessionID,
		BindAddr:  addr,
		Status:    "running",
		StartedAt: started,
	}}
}

func (s *Service) Autorun() []string { return s.srv.Autorun() }

func (s *Service) SetAutorun(tasks []string) {
	s.srv.SetAutorun(tasks)
	s.store.Audit(operatorapi.AuditEvent{Type: "autorun_set", Fields: map[string]any{"tasks": tasks}})
}

func (s *Service) SetSessionNote(sessionID, note string) error {
	if err := s.store.SetNote(sessionID, note); err != nil {
		return err
	}
	if sess, ok := s.store.Session(sessionID); ok {
		s.store.LogSession(sess, "session_note")
	}
	s.store.Audit(operatorapi.AuditEvent{Type: "session_note", SessionID: sessionID})
	return nil
}

func (s *Service) SetSessionTags(sessionID string, tags []string) error {
	if err := s.store.SetTags(sessionID, tags); err != nil {
		return err
	}
	if sess, ok := s.store.Session(sessionID); ok {
		s.store.LogSession(sess, "session_tags")
	}
	s.store.Audit(operatorapi.AuditEvent{Type: "session_tags", SessionID: sessionID, Fields: map[string]any{"tags": tags}})
	return nil
}

func (s *Service) RemoveSession(sessionID string) error {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return fmt.Errorf("session ID is required")
	}
	resolvedID, err := s.resolveSessionID(sessionID)
	if err != nil {
		return err
	}
	sessionID = resolvedID
	removedLive := s.srv.Remove(sessionID)
	removedStore := true
	if err := s.store.RemoveSession(sessionID); err != nil {
		removedStore = false
		if !removedLive {
			return fmt.Errorf("session %s not found", sessionID)
		}
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "session_removed",
		SessionID: sessionID,
		Fields: map[string]any{
			"removed_live":  removedLive,
			"removed_store": removedStore,
		},
	})
	s.store.LogSession(operatorapi.Session{ID: sessionID, Live: false}, "session_removed")
	return nil
}

func (s *Service) resolveSessionID(idOrPrefix string) (string, error) {
	idOrPrefix = strings.TrimSpace(idOrPrefix)
	if idOrPrefix == "" {
		return "", fmt.Errorf("session ID is required")
	}
	for _, live := range s.srv.Sessions() {
		if live.ID == idOrPrefix {
			return live.ID, nil
		}
	}
	for _, stored := range s.store.Sessions() {
		if stored.ID == idOrPrefix {
			return stored.ID, nil
		}
	}
	var matches []string
	seen := make(map[string]bool)
	for _, live := range s.srv.Sessions() {
		if strings.HasPrefix(live.ID, idOrPrefix) && !seen[live.ID] {
			matches = append(matches, live.ID)
			seen[live.ID] = true
		}
	}
	for _, stored := range s.store.Sessions() {
		if strings.HasPrefix(stored.ID, idOrPrefix) && !seen[stored.ID] {
			matches = append(matches, stored.ID)
			seen[stored.ID] = true
		}
	}
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("session %s not found", idOrPrefix)
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf("session prefix %q is ambiguous; use the full session ID", idOrPrefix)
	}
}

func (s *Service) AuditEvents(limit int) []operatorapi.AuditEvent {
	return s.store.AuditEvents(limit)
}

func (s *Service) ExportSession(sessionID string) (*operatorapi.SessionExport, error) {
	if live := s.Get(sessionID); live != nil {
		_ = s.store.UpsertSession(*live)
		sessionID = live.ID
	}
	return s.store.ExportSession(sessionID)
}

func (s *Service) OperatorClients() []operatorapi.OperatorClient {
	return nil
}

func (s *Service) AddResultHandler(handler func(operatorapi.ResultEvent)) {
	s.srv.AddResultHandler(func(sess *server.Session, r protocol.Result) {
		if rec, ok := s.store.DownloadByTask(sess.ID, r.TaskID); ok {
			handler(downloadResultEvent(rec, r.TaskID))
			return
		}
		if rec, ok := s.store.UploadByTask(sess.ID, r.TaskID); ok {
			handler(uploadResultEvent(rec, r.TaskID))
			return
		}
		handler(operatorapi.ResultEvent{
			SessionID: sess.ID,
			TaskID:    r.TaskID,
			Data:      r.Data,
			Error:     r.Error,
			At:        time.Now(),
		})
	})
}

type downloadChunkPayload struct {
	Path   string `json:"path"`
	Offset int64  `json:"offset"`
	Size   int    `json:"size"`
	Data   string `json:"data"`
	EOF    bool   `json:"eof"`
	Total  int64  `json:"total,omitempty"`
}

func (s *Service) handleDownloadResult(sessionID string, r protocol.Result) (operatorapi.DownloadRecord, bool) {
	rec, ok := s.store.DownloadByTask(sessionID, r.TaskID)
	if !ok {
		return operatorapi.DownloadRecord{}, false
	}
	if rec.Status == "cancelled" {
		return rec, true
	}
	if r.Error != "" {
		rec.Status = "failed"
		rec.Error = r.Error
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertDownload(rec)
		s.store.Audit(operatorapi.AuditEvent{
			Type:      "download_failed",
			SessionID: sessionID,
			TaskID:    r.TaskID,
			Message:   r.Error,
			Fields: map[string]any{
				"download_id": rec.ID,
				"remote_path": rec.RemotePath,
			},
		})
		return rec, true
	}

	var chunk downloadChunkPayload
	if err := json.Unmarshal([]byte(r.Data), &chunk); err != nil {
		return s.handleLegacyDownloadResult(sessionID, r, rec), true
	}
	data, err := base64.StdEncoding.DecodeString(chunk.Data)
	if err != nil {
		rec.Status = "failed"
		rec.Error = "decode failed: " + err.Error()
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertDownload(rec)
		return rec, true
	}
	path := s.downloadServerPath(rec)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		rec.Status = "failed"
		rec.Error = "mkdir failed: " + err.Error()
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertDownload(rec)
		return rec, true
	}

	flags := os.O_CREATE | os.O_WRONLY
	if chunk.Offset == 0 {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(path, flags, 0o600)
	if err != nil {
		rec.Status = "failed"
		rec.Error = "open failed: " + err.Error()
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertDownload(rec)
		return rec, true
	}
	_, err = f.WriteAt(data, chunk.Offset)
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		rec.Status = "failed"
		rec.Error = "write failed: " + err.Error()
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertDownload(rec)
		return rec, true
	}
	nextOffset := chunk.Offset + int64(len(data))
	rec.Status = "downloading"
	rec.Size = nextOffset
	rec.ReceivedSize = nextOffset
	rec.TotalSize = chunk.Total
	rec.NextOffset = nextOffset
	rec.Chunks++
	rec.ServerPath = path
	rec.Error = ""
	if rec.ChunkSize <= 0 {
		rec.ChunkSize = downloadChunkSize
	}
	if rec.TaskID == "" {
		rec.TaskID = r.TaskID
	}
	if rec.CurrentTaskID == "" {
		rec.CurrentTaskID = r.TaskID
	}
	rec.TaskIDs = appendUniqueString(rec.TaskIDs, r.TaskID)

	if chunk.EOF {
		rec.Status = "saved"
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertDownload(rec)
		s.store.Audit(operatorapi.AuditEvent{
			Type:      "download_saved",
			SessionID: sessionID,
			TaskID:    r.TaskID,
			Message:   rec.RemotePath,
			Fields: map[string]any{
				"download_id": rec.ID,
				"size":        rec.Size,
				"chunks":      rec.Chunks,
				"operator":    rec.Operator,
			},
		})
		return rec, true
	}

	sess := s.srv.Get(sessionID)
	if sess == nil {
		rec.Status = "failed"
		rec.Error = "session went offline before next chunk could be queued"
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertDownload(rec)
		return rec, true
	}
	nextTaskID, err := s.srv.Enqueue(sess, "download_chunk", []string{
		rec.RemotePath,
		strconv.FormatInt(nextOffset, 10),
		strconv.Itoa(rec.ChunkSize),
	})
	if err != nil {
		rec.Status = "failed"
		rec.Error = "next chunk queue failed: " + err.Error()
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertDownload(rec)
		return rec, true
	}
	rec.CurrentTaskID = nextTaskID
	rec.TaskIDs = appendUniqueString(rec.TaskIDs, nextTaskID)
	_ = s.store.UpsertDownload(rec)
	for _, ti := range s.srv.TaskLog(sess) {
		if ti.ID == nextTaskID {
			task := fromServerTask(sess.ID, ti)
			_ = s.store.MergeTask(task)
			s.store.LogTask(task, "download_chunk_queued")
			break
		}
	}
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "download_chunk_saved",
		SessionID: sessionID,
		TaskID:    r.TaskID,
		Message:   rec.RemotePath,
		Fields: map[string]any{
			"download_id": rec.ID,
			"received":    rec.ReceivedSize,
			"total":       rec.TotalSize,
			"next_task":   nextTaskID,
			"operator":    rec.Operator,
		},
	})
	return rec, true
}

func (s *Service) handleLegacyDownloadResult(sessionID string, r protocol.Result, rec operatorapi.DownloadRecord) operatorapi.DownloadRecord {
	rec.CompletedAt = time.Now()
	data, err := base64.StdEncoding.DecodeString(r.Data)
	if err != nil {
		rec.Status = "failed"
		rec.Error = "decode failed: " + err.Error()
		_ = s.store.UpsertDownload(rec)
		return rec
	}
	path := s.downloadServerPath(rec)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		rec.Status = "failed"
		rec.Error = "mkdir failed: " + err.Error()
		_ = s.store.UpsertDownload(rec)
		return rec
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		rec.Status = "failed"
		rec.Error = "write failed: " + err.Error()
		_ = s.store.UpsertDownload(rec)
		return rec
	}
	rec.Status = "saved"
	rec.Size = int64(len(data))
	rec.TotalSize = rec.Size
	rec.ReceivedSize = rec.Size
	rec.Chunks = 1
	rec.ServerPath = path
	rec.Error = ""
	_ = s.store.UpsertDownload(rec)
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "download_saved",
		SessionID: sessionID,
		TaskID:    r.TaskID,
		Message:   rec.RemotePath,
		Fields: map[string]any{
			"download_id": rec.ID,
			"size":        rec.Size,
			"operator":    rec.Operator,
		},
	})
	return rec
}

type uploadChunkPayload struct {
	Path   string `json:"path"`
	Offset int64  `json:"offset"`
	Size   int    `json:"size"`
	Total  int64  `json:"total"`
}

func (s *Service) handleUploadResult(sessionID string, r protocol.Result) (operatorapi.UploadRecord, bool) {
	rec, ok := s.store.UploadByTask(sessionID, r.TaskID)
	if !ok {
		return operatorapi.UploadRecord{}, false
	}
	if rec.Status == "cancelled" {
		return rec, true
	}
	if r.Error != "" {
		rec.Status = "failed"
		rec.Error = r.Error
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertUpload(rec)
		s.store.Audit(operatorapi.AuditEvent{
			Type:      "upload_failed",
			SessionID: sessionID,
			TaskID:    r.TaskID,
			Message:   r.Error,
			Fields: map[string]any{
				"upload_id":   rec.ID,
				"remote_path": rec.RemotePath,
			},
		})
		return rec, true
	}

	var ack uploadChunkPayload
	if err := json.Unmarshal([]byte(r.Data), &ack); err != nil {
		rec.Status = "failed"
		rec.Error = "ack parse failed: " + err.Error()
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertUpload(rec)
		return rec, true
	}
	nextOffset := ack.Offset + int64(ack.Size)
	rec.SentSize = nextOffset
	rec.NextOffset = nextOffset
	rec.Chunks++
	rec.Status = "uploading"
	rec.Error = ""
	rec.TaskIDs = appendUniqueString(rec.TaskIDs, r.TaskID)
	if rec.ChunkSize <= 0 {
		rec.ChunkSize = uploadChunkSize
	}
	if nextOffset >= rec.Size {
		rec.Status = "saved"
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertUpload(rec)
		s.store.Audit(operatorapi.AuditEvent{
			Type:      "upload_saved",
			SessionID: sessionID,
			TaskID:    r.TaskID,
			Message:   rec.RemotePath,
			Fields: map[string]any{
				"upload_id": rec.ID,
				"size":      rec.Size,
				"chunks":    rec.Chunks,
				"operator":  rec.Operator,
				"sha256":    rec.SHA256,
			},
		})
		return rec, true
	}
	sess := s.srv.Get(sessionID)
	if sess == nil {
		rec.Status = "failed"
		rec.Error = "session went offline before next upload chunk could be queued"
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertUpload(rec)
		return rec, true
	}
	nextTaskID, err := s.queueUploadChunk(sess, rec, nextOffset)
	if err != nil {
		rec.Status = "failed"
		rec.Error = "next upload chunk queue failed: " + err.Error()
		rec.CompletedAt = time.Now()
		_ = s.store.UpsertUpload(rec)
		return rec, true
	}
	rec.CurrentTaskID = nextTaskID
	rec.TaskIDs = appendUniqueString(rec.TaskIDs, nextTaskID)
	_ = s.store.UpsertUpload(rec)
	s.store.Audit(operatorapi.AuditEvent{
		Type:      "upload_chunk_sent",
		SessionID: sessionID,
		TaskID:    r.TaskID,
		Message:   rec.RemotePath,
		Fields: map[string]any{
			"upload_id": rec.ID,
			"sent":      rec.SentSize,
			"total":     rec.Size,
			"next_task": nextTaskID,
			"operator":  rec.Operator,
		},
	})
	return rec, true
}

func (s *Service) downloadServerPath(rec operatorapi.DownloadRecord) string {
	root := s.stateDir
	if strings.TrimSpace(root) == "" {
		root = "server-state"
	}
	name := safeDownloadName(rec.Name)
	return filepath.Join(root, "downloads", shortIDForPath(rec.SessionID), rec.ID+"-"+name)
}

func (s *Service) queueUploadChunk(sess *server.Session, rec operatorapi.UploadRecord, offset int64) (string, error) {
	f, err := os.Open(rec.ServerPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	chunkSize := rec.ChunkSize
	if chunkSize <= 0 {
		chunkSize = uploadChunkSize
	}
	buf := make([]byte, chunkSize)
	n, err := f.ReadAt(buf, offset)
	if err != nil && err != io.EOF {
		return "", err
	}
	if n == 0 && err == io.EOF {
		return "", fmt.Errorf("upload chunk offset %d is at EOF", offset)
	}
	buf = buf[:n]
	mode := "append"
	if offset == 0 {
		mode = "create"
	}
	taskID, err := s.srv.Enqueue(sess, "upload_chunk", []string{
		rec.RemotePath,
		strconv.FormatInt(offset, 10),
		strconv.FormatInt(rec.Size, 10),
		mode,
		base64.StdEncoding.EncodeToString(buf),
	})
	if err != nil {
		return "", err
	}
	for _, ti := range s.srv.TaskLog(sess) {
		if ti.ID == taskID {
			task := fromServerTask(sess.ID, ti)
			_ = s.store.MergeTask(task)
			s.store.LogTask(task, "upload_chunk_queued")
			break
		}
	}
	return taskID, nil
}

func (s *Service) uploadServerPath(rec operatorapi.UploadRecord) string {
	root := s.stateDir
	if strings.TrimSpace(root) == "" {
		root = "server-state"
	}
	name := safeDownloadName(rec.LocalName)
	return filepath.Join(root, "uploads", shortIDForPath(rec.SessionID), rec.ID+"-"+name)
}

func makeUploadID(sessionID string) string {
	prefix := shortIDForPath(sessionID)
	return fmt.Sprintf("u-%s-%d", prefix, time.Now().UnixNano())
}

func makeDownloadID(sessionID, taskID string) string {
	prefix := shortIDForPath(sessionID)
	return fmt.Sprintf("d-%s-%s-%d", prefix, strings.TrimSpace(taskID), time.Now().UnixNano())
}

func shortIDForPath(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return "unknown"
	}
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func safeDownloadName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "." || name == "/" || name == "" {
		return "download"
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	if b.Len() == 0 {
		return "download"
	}
	return b.String()
}

func appendUniqueString(items []string, value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return items
	}
	for _, item := range items {
		if item == value {
			return items
		}
	}
	return append(items, value)
}

func downloadResultEvent(rec operatorapi.DownloadRecord, taskID string) operatorapi.ResultEvent {
	ev := operatorapi.ResultEvent{
		SessionID: rec.SessionID,
		TaskID:    taskID,
		At:        time.Now(),
		Operator:  rec.Operator,
	}
	if rec.Status == "saved" {
		ev.Data = fmt.Sprintf("download saved on server: %s (%d bytes, %d chunks)", rec.RemotePath, rec.Size, rec.Chunks)
		return ev
	}
	if rec.Error != "" {
		ev.Error = fmt.Sprintf("download %s: %s", rec.Status, rec.Error)
	} else {
		if rec.TotalSize > 0 {
			ev.Data = fmt.Sprintf("download %s: %s (%d/%d bytes)", rec.Status, rec.RemotePath, rec.ReceivedSize, rec.TotalSize)
		} else {
			ev.Data = fmt.Sprintf("download %s: %s (%d bytes)", rec.Status, rec.RemotePath, rec.ReceivedSize)
		}
	}
	return ev
}

func uploadResultEvent(rec operatorapi.UploadRecord, taskID string) operatorapi.ResultEvent {
	ev := operatorapi.ResultEvent{
		SessionID: rec.SessionID,
		TaskID:    taskID,
		At:        time.Now(),
		Operator:  rec.Operator,
	}
	if rec.Status == "saved" {
		ev.Data = fmt.Sprintf("upload saved on agent: %s (%d bytes, %d chunks)", rec.RemotePath, rec.Size, rec.Chunks)
		return ev
	}
	if rec.Error != "" {
		ev.Error = fmt.Sprintf("upload %s: %s", rec.Status, rec.Error)
		return ev
	}
	if rec.Size > 0 {
		ev.Data = fmt.Sprintf("upload %s: %s (%d/%d bytes)", rec.Status, rec.RemotePath, rec.SentSize, rec.Size)
	} else {
		ev.Data = fmt.Sprintf("upload %s: %s", rec.Status, rec.RemotePath)
	}
	return ev
}

var _ operatorapi.Service = (*Service)(nil)

func fromProtocolMeta(m *protocol.Meta) *operatorapi.Meta {
	if m == nil {
		return nil
	}
	return &operatorapi.Meta{
		ID:        m.ID,
		Version:   m.Version,
		Hostname:  m.Hostname,
		Username:  m.Username,
		UID:       m.UID,
		GID:       m.GID,
		OS:        m.OS,
		Arch:      m.Arch,
		PID:       m.PID,
		CWD:       m.CWD,
		GoVersion: m.GoVersion,
		Addrs:     m.Addrs,
		SleepSec:  m.SleepSec,
		Jitter:    m.Jitter,
	}
}

func fromServerSession(sess *server.Session) operatorapi.Session {
	return operatorapi.Session{
		ID:           sess.ID,
		Meta:         fromProtocolMeta(sess.Meta),
		LastSeen:     sess.LastSeen,
		Live:         isSessionLive(sess.LastSeen),
		ListenerName: sess.ListenerName,
		ListenerType: sess.ListenerType,
	}
}

func isSessionLive(lastSeen time.Time) bool {
	return !lastSeen.IsZero() && time.Since(lastSeen) < 2*time.Minute
}

func fromServerTask(sessionID string, ti *server.TaskInfo) operatorapi.Task {
	if ti == nil {
		return operatorapi.Task{SessionID: sessionID}
	}
	return operatorapi.Task{
		ID:        ti.ID,
		SessionID: sessionID,
		Cmd:       ti.Cmd,
		Args:      append([]string(nil), ti.Args...),
		State:     ti.State,
		QueuedAt:  ti.QueuedAt,
		SentAt:    ti.SentAt,
		DoneAt:    ti.DoneAt,
		ExpiresAt: ti.ExpiresAt,
	}
}
