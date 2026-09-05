package websockettls

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"rangoon/internal/protocol"
	"rangoon/internal/server"
	"rangoon/internal/transport"
	"rangoon/internal/wsutil"
)

type Listener struct {
	cfg  transport.Config
	done chan struct{}

	mu  sync.Mutex
	err error
}

func New(cfg transport.Config) *Listener {
	return &Listener{
		cfg:  cfg,
		done: make(chan struct{}),
	}
}

func (l *Listener) Type() string { return transport.TypeWebSocketTLS }

func (l *Listener) Done() <-chan struct{} { return l.done }

func (l *Listener) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

func (l *Listener) setErr(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.err = err
}

func (l *Listener) Start(ctx context.Context, ready chan<- error) {
	defer close(l.done)

	if l.cfg.Envelope == nil {
		err := fmt.Errorf("websocket transport requires an envelope handler")
		l.setErr(err)
		ready <- err
		return
	}
	cert, err := server.LoadOrCreateCertWithHosts(l.cfg.StateDir, l.cfg.TLSHosts, l.cfg.RotateTLS)
	if err != nil {
		l.setErr(err)
		ready <- err
		return
	}

	transportPath := l.cfg.Path
	if transportPath == "" {
		transportPath = transport.DefaultPath(l.Type())
	}

	mux := http.NewServeMux()
	for _, path := range transport.PathsWithLegacy(l.Type(), transportPath) {
		mux.HandleFunc("GET "+path, l.handleWS)
	}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	httpSrv := &http.Server{
		Addr:    l.cfg.BindAddr,
		Handler: mux,
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS13,
		},
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			_ = httpSrv.Close()
		}
	}()

	ln, err := tls.Listen("tcp", l.cfg.BindAddr, httpSrv.TLSConfig)
	if err != nil {
		l.setErr(err)
		ready <- err
		return
	}
	ready <- nil

	err = httpSrv.Serve(ln)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		l.setErr(err)
	}
}

func (l *Listener) handleWS(w http.ResponseWriter, r *http.Request) {
	if err := transport.ValidateAgentQuery(r.URL.Query()); err != nil {
		http.Error(w, err.Error(), http.StatusUpgradeRequired)
		return
	}
	conn, err := wsutil.Upgrade(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer conn.Close()

	for {
		payload, err := conn.ReadMessage()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				l.setErr(err)
			}
			return
		}
		env, wasCover, err := protocol.UnwrapEnvelope(payload)
		if err != nil {
			_ = conn.WriteMessage(marshalEnvelope(&protocol.Envelope{Type: "error", Err: "bad request"}, false))
			continue
		}
		resp := l.cfg.Envelope(env)
		if resp == nil {
			resp = &protocol.Envelope{Type: "error", Err: "internal"}
		}
		if err := conn.WriteMessage(marshalEnvelope(resp, wasCover)); err != nil {
			l.setErr(err)
			return
		}
	}
}

// marshalEnvelope renders the reply, cover-wrapped when the peer used it.
func marshalEnvelope(env *protocol.Envelope, wasCover bool) []byte {
	if wasCover {
		if b, err := protocol.WrapEnvelope(env); err == nil {
			return b
		}
	}
	b, _ := json.Marshal(env)
	return b
}
