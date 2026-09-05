package operatorhttp

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"rangoon/internal/operatorapi"
	"rangoon/internal/server"
)

type Server struct {
	svc          operatorapi.Service
	token        string
	passwordAuth *PasswordAuth

	mu          sync.Mutex
	subscribers map[chan operatorapi.ResultEvent]bool
	clients     map[string]*operatorapi.OperatorClient
}

func New(svc operatorapi.Service, token string, passwordAuth ...*PasswordAuth) *Server {
	api := &Server{
		svc:         svc,
		token:       token,
		subscribers: make(map[chan operatorapi.ResultEvent]bool),
		clients:     make(map[string]*operatorapi.OperatorClient),
	}
	if len(passwordAuth) > 0 {
		api.passwordAuth = passwordAuth[0]
	}
	svc.AddResultHandler(api.broadcast)
	return api
}

func (s *Server) Serve(addr, stateDir string, ready chan<- error) error {
	return s.ServeWithTLSHosts(addr, stateDir, nil, false, ready)
}

func (s *Server) ServeWithTLSHosts(addr, stateDir string, tlsHosts []string, rotateTLS bool, ready chan<- error) error {
	return s.ServeWithTLSHostsContext(context.Background(), addr, stateDir, tlsHosts, rotateTLS, ready)
}

func (s *Server) ServeWithTLSHostsContext(ctx context.Context, addr, stateDir string, tlsHosts []string, rotateTLS bool, ready chan<- error) error {
	cert, err := server.LoadOrCreateCertWithHosts(stateDir, tlsHosts, rotateTLS)
	if err != nil {
		if ready != nil {
			ready <- err
		}
		return err
	}
	httpSrv := &http.Server{
		Addr:    addr,
		Handler: s.routes(),
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS13,
		},
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	ln, err := tls.Listen("tcp", addr, httpSrv.TLSConfig)
	if err != nil {
		if ready != nil {
			ready <- err
		}
		return err
	}
	if ready != nil {
		ready <- nil
	}
	err = httpSrv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", s.handleLogin)
	mux.HandleFunc("GET /api/health", s.auth(s.handleHealth))
	mux.HandleFunc("GET /api/psk", s.auth(s.handlePSK))
	mux.HandleFunc("GET /api/sessions", s.auth(s.handleSessions))
	mux.HandleFunc("GET /api/clients", s.auth(s.handleClients))
	mux.HandleFunc("GET /api/listeners", s.auth(s.handleListeners))
	mux.HandleFunc("POST /api/listeners", s.auth(s.handleListenerCreate))
	mux.HandleFunc("PUT /api/listeners/{name}", s.auth(s.handleListenerUpdate))
	mux.HandleFunc("DELETE /api/listeners/{name}", s.auth(s.handleListenerStop))
	mux.HandleFunc("GET /api/agent-mtls-bundle", s.auth(s.handleAgentMTLSBundle))
	mux.HandleFunc("GET /api/history", s.auth(s.handleHistory))
	mux.HandleFunc("GET /api/audit", s.auth(s.handleAudit))
	mux.HandleFunc("GET /api/proxies", s.auth(s.handleProxies))
	mux.HandleFunc("GET /api/downloads", s.auth(s.handleDownloads))
	mux.HandleFunc("GET /api/downloads/{id}/file", s.auth(s.handleDownloadFile))
	mux.HandleFunc("DELETE /api/downloads/{id}", s.auth(s.handleDownloadDelete))
	mux.HandleFunc("GET /api/uploads", s.auth(s.handleUploads))
	mux.HandleFunc("DELETE /api/uploads/{id}", s.auth(s.handleUploadDelete))
	mux.HandleFunc("POST /api/operator/terminal", s.auth(s.handleOperatorTerminalLog))
	mux.HandleFunc("GET /api/events", s.auth(s.handleEvents))
	mux.HandleFunc("GET /api/autorun", s.auth(s.handleAutorunGet))
	mux.HandleFunc("POST /api/autorun", s.auth(s.handleAutorunSet))
	mux.HandleFunc("GET /api/sessions/{id}/tasks", s.auth(s.handleTasks))
	mux.HandleFunc("GET /api/sessions/{id}/results", s.auth(s.handleResults))
	mux.HandleFunc("GET /api/sessions/{id}/terminal", s.auth(s.handleTerminalLog))
	mux.HandleFunc("POST /api/sessions/{id}/downloads", s.auth(s.handleDownloadCreate))
	mux.HandleFunc("POST /api/sessions/{id}/uploads", s.auth(s.handleUploadCreate))
	mux.HandleFunc("POST /api/sessions/{id}/tasks", s.auth(s.handleTaskCreate))
	mux.HandleFunc("DELETE /api/sessions/{id}/tasks/{task_id}", s.auth(s.handleTaskCancel))
	mux.HandleFunc("PUT /api/sessions/{id}/note", s.auth(s.handleNoteSet))
	mux.HandleFunc("PUT /api/sessions/{id}/tags", s.auth(s.handleTagsSet))
	mux.HandleFunc("DELETE /api/sessions/{id}", s.auth(s.handleSessionRemove))
	mux.HandleFunc("GET /api/sessions/{id}/export", s.auth(s.handleExport))
	mux.HandleFunc("POST /api/sessions/{id}/socks", s.auth(s.handleSocksStart))
	mux.HandleFunc("DELETE /api/socks", s.auth(s.handleSocksStop))
	return mux
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if s.passwordAuth == nil {
		writeError(w, http.StatusNotFound, errors.New("password login is not enabled"))
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if !s.passwordAuth.Verify(req.Password) {
		writeError(w, http.StatusUnauthorized, errors.New("invalid password"))
		return
	}
	writeJSON(w, map[string]string{"token": s.token})
}

func (s *Server) auth(next func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+s.token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		s.recordRequest(r)
		next(w, r)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.svc.Health())
}

func (s *Server) handlePSK(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"psk": s.svc.PSK()})
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.svc.Sessions())
}

func (s *Server) handleClients(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.OperatorClients())
}

func (s *Server) handleListeners(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.svc.Listeners())
}

func (s *Server) handleListenerCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string `json:"name"`
		Type      string `json:"type"`
		BindAddr  string `json:"bind_addr"`
		PublicURL string `json:"public_url"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.AddListenerWithType(req.Type, req.Name, req.BindAddr, req.PublicURL); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleListenerUpdate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string `json:"name"`
		Type      string `json:"type"`
		BindAddr  string `json:"bind_addr"`
		PublicURL string `json:"public_url"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.UpdateListener(r.PathValue("name"), req.Type, req.Name, req.BindAddr, req.PublicURL); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleListenerStop(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.StopListener(r.PathValue("name")); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleAgentMTLSBundle(w http.ResponseWriter, r *http.Request) {
	bundle, err := s.svc.AgentMTLSBundle()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, bundle)
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.svc.History())
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	limit := 200
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	writeJSON(w, s.svc.AuditEvents(limit))
}

func (s *Server) handleOperatorTerminalLog(w http.ResponseWriter, r *http.Request) {
	var req operatorapi.OperatorCommandEvent
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if strings.TrimSpace(req.Operator) == "" {
		req.Operator = clientName(r)
	}
	if strings.TrimSpace(req.Source) == "" {
		req.Source = "operator-api"
	}
	if req.At.IsZero() {
		req.At = time.Now()
	}
	s.svc.LogOperatorCommand(req)
	s.broadcast(operatorapi.ResultEvent{
		SessionID: req.SessionID,
		At:        req.At,
		EventType: "terminal",
		Operator:  req.Operator,
		Line:      req.Line,
		LineType:  req.LineType,
	})
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleAutorunGet(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string][]string{"tasks": s.svc.Autorun()})
}

func (s *Server) handleAutorunSet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Tasks []string `json:"tasks"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.svc.SetAutorun(req.Tasks)
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.svc.TaskLog(r.PathValue("id")))
}

func (s *Server) handleDownloadCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RemotePath string `json:"remote_path"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	rec, err := s.svc.QueueDownload(r.PathValue("id"), req.RemotePath, clientName(r))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, rec)
}

func (s *Server) handleDownloads(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.svc.Downloads())
}

func (s *Server) handleProxies(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.svc.Proxies())
}

func (s *Server) handleDownloadFile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	data, err := s.svc.DownloadFile(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	rec := operatorapi.DownloadRecord{ID: id, Name: "download"}
	for _, item := range s.svc.Downloads() {
		if item.ID == id {
			rec = item
			break
		}
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.Name))
	w.Header().Set("X-Rangoon-Download-ID", rec.ID)
	w.Header().Set("X-Rangoon-Remote-Path", rec.RemotePath)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) handleDownloadDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteDownload(r.PathValue("id")); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, map[string]string{"status": "deleted"})
}

func (s *Server) handleUploadCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LocalName  string `json:"local_name"`
		RemotePath string `json:"remote_path"`
		Data       string `json:"data"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	data, err := base64.StdEncoding.DecodeString(req.Data)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("bad data base64: %w", err))
		return
	}
	rec, err := s.svc.QueueUpload(r.PathValue("id"), req.LocalName, req.RemotePath, data, clientName(r))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, rec)
}

func (s *Server) handleUploads(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.svc.Uploads())
}

func (s *Server) handleUploadDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteUpload(r.PathValue("id")); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, map[string]string{"status": "deleted"})
}

func (s *Server) handleResults(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.svc.Results(r.PathValue("id")))
}

func (s *Server) handleTerminalLog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.svc.TerminalLog(r.PathValue("id")))
}

func (s *Server) handleTaskCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cmd        string   `json:"cmd"`
		Args       []string `json:"args"`
		TTLSeconds int      `json:"ttl_seconds"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.Cmd == "" {
		writeError(w, http.StatusBadRequest, errors.New("cmd is required"))
		return
	}
	var ttl time.Duration
	if req.TTLSeconds > 0 {
		ttl = time.Duration(req.TTLSeconds) * time.Second
	}
	id, err := s.svc.EnqueueWithTTL(r.PathValue("id"), req.Cmd, req.Args, ttl)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	_ = s.svc.SetTaskOperator(r.PathValue("id"), id, clientName(r))
	writeJSON(w, map[string]string{"id": id})
}

func (s *Server) handleTaskCancel(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.CancelTask(r.PathValue("id"), r.PathValue("task_id")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, map[string]string{"status": "cancelled"})
}

func (s *Server) handleNoteSet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Note string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.SetSessionNote(r.PathValue("id"), req.Note); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleTagsSet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Tags []string `json:"tags"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.SetSessionTags(r.PathValue("id"), req.Tags); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleSessionRemove(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.RemoveSession(r.PathValue("id")); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	exp, err := s.svc.ExportSession(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, exp)
}

func (s *Server) handleSocksStart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Port int `json:"port"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.Port == 0 {
		req.Port = 1080
	}
	addr, err := s.svc.StartSocks(r.PathValue("id"), req.Port)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, map[string]string{"addr": addr})
}

func (s *Server) handleSocksStop(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]bool{"stopped": s.svc.StopSocks()})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, errors.New("streaming unsupported"))
		return
	}
	ch := make(chan operatorapi.ResultEvent, 32)
	s.addSubscriber(ch)
	clientID := s.clientID(r)
	s.markEventStream(clientID, true)
	defer s.removeSubscriber(ch)
	defer s.markEventStream(clientID, false)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case ev := <-ch:
			b, _ := json.Marshal(ev)
			fmt.Fprintf(w, "event: result\ndata: %s\n\n", b)
			flusher.Flush()
		}
	}
}

func (s *Server) addSubscriber(ch chan operatorapi.ResultEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscribers[ch] = true
}

func (s *Server) removeSubscriber(ch chan operatorapi.ResultEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.subscribers, ch)
	close(ch)
}

func (s *Server) OperatorClients() []operatorapi.OperatorClient {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]operatorapi.OperatorClient, 0, len(s.clients))
	for _, client := range s.clients {
		copy := *client
		copy.Active = copy.EventStream || time.Since(copy.LastSeen) < 2*time.Minute
		out = append(out, copy)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Active != out[j].Active {
			return out[i].Active
		}
		return out[i].LastSeen.After(out[j].LastSeen)
	})
	return out
}

func (s *Server) recordRequest(r *http.Request) {
	now := time.Now()
	id := s.clientID(r)
	s.mu.Lock()
	defer s.mu.Unlock()
	client := s.clients[id]
	if client == nil {
		client = &operatorapi.OperatorClient{
			ID:         id,
			Name:       clientName(r),
			RemoteAddr: r.RemoteAddr,
			UserAgent:  r.UserAgent(),
			FirstSeen:  now,
		}
		s.clients[id] = client
	}
	client.LastSeen = now
	client.Requests++
	client.LastEndpoint = r.Method + " " + r.URL.Path
	if name := clientName(r); name != "" {
		client.Name = name
	}
	client.RemoteAddr = r.RemoteAddr
	if r.UserAgent() != "" {
		client.UserAgent = r.UserAgent()
	}
}

func (s *Server) markEventStream(id string, active bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	client := s.clients[id]
	if client == nil {
		return
	}
	client.EventStream = active
	client.LastSeen = time.Now()
}

func (s *Server) clientID(r *http.Request) string {
	if name := strings.TrimSpace(r.Header.Get("X-Rangoon-Client-Name")); name != "" {
		return "name:" + name
	}
	ua := r.UserAgent()
	if ua == "" {
		ua = "-"
	}
	return r.RemoteAddr + "|" + ua
}

func clientName(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get("X-Rangoon-Client-Name"))
}

func (s *Server) broadcast(ev operatorapi.ResultEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.subscribers {
		select {
		case ch <- ev:
		default:
		}
	}
}

func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	http.Error(w, err.Error(), status)
}
