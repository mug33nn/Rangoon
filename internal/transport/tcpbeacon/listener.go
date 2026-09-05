package tcpbeacon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"rangoon/internal/protocol"
	"rangoon/internal/transport"
	"rangoon/internal/transport/tcpframe"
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

func (l *Listener) Type() string { return transport.TypeTCPBeacon }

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
		err := fmt.Errorf("tcp-beacon transport requires an envelope handler")
		l.setErr(err)
		ready <- err
		return
	}

	listener, err := net.Listen("tcp", l.cfg.BindAddr)
	if err != nil {
		l.setErr(err)
		ready <- err
		return
	}
	defer listener.Close()
	go func() {
		<-ctx.Done()
		_ = listener.Close()
	}()
	ready <- nil

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) || ctx.Err() != nil {
				return
			}
			l.setErr(err)
			return
		}
		go l.handleConn(conn)
	}
}

func (l *Listener) handleConn(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	payload, err := tcpframe.Read(conn)
	if err != nil {
		return
	}
	env, wasCover, err := protocol.UnwrapEnvelope(payload)
	if err != nil {
		_ = writeEnvelope(conn, &protocol.Envelope{Type: "error", Err: "bad request"}, false)
		return
	}
	resp := l.cfg.Envelope(env)
	if resp == nil {
		resp = &protocol.Envelope{Type: "error", Err: "internal"}
	}
	_ = writeEnvelope(conn, resp, wasCover)
}

func writeEnvelope(conn net.Conn, env *protocol.Envelope, wasCover bool) error {
	var body []byte
	if wasCover {
		if wrapped, err := protocol.WrapEnvelope(env); err == nil {
			body = wrapped
		}
	}
	if body == nil {
		body, _ = json.Marshal(env)
	}
	return tcpframe.Write(conn, body)
}
