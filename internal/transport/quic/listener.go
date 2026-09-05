package quictransport

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/quic-go/quic-go"

	"rangoon/internal/protocol"
	"rangoon/internal/server"
	"rangoon/internal/transport"
)

const nextProto = "rangoon-quic-v1"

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

func (l *Listener) Type() string { return transport.TypeQUIC }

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
		err := fmt.Errorf("quic transport requires an envelope handler")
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
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS13,
		NextProtos:   []string{nextProto},
	}
	listener, err := quic.ListenAddr(l.cfg.BindAddr, tlsConfig, nil)
	if err != nil {
		l.setErr(err)
		ready <- err
		return
	}
	defer listener.Close()
	ready <- nil

	for {
		conn, err := listener.Accept(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				return
			}
			l.setErr(err)
			return
		}
		go l.handleConn(ctx, conn)
	}
}

func (l *Listener) handleConn(ctx context.Context, conn *quic.Conn) {
	defer conn.CloseWithError(0, "")
	for {
		stream, err := conn.AcceptStream(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, io.EOF) || ctx.Err() != nil {
				return
			}
			l.setErr(err)
			return
		}
		go l.handleStream(stream)
	}
}

func (l *Listener) handleStream(stream *quic.Stream) {
	defer stream.Close()

	// newline-delimited frames: one cover-wrapped (or raw) envelope per line
	reader := bufio.NewReader(stream)
	line, err := reader.ReadBytes('\n')
	if err != nil && len(line) == 0 {
		return
	}
	env, wasCover, err := protocol.UnwrapEnvelope(line)
	if err != nil {
		writeStreamEnvelope(stream, &protocol.Envelope{Type: "error", Err: "bad request"}, false)
		return
	}
	resp := l.cfg.Envelope(env)
	if resp == nil {
		resp = &protocol.Envelope{Type: "error", Err: "internal"}
	}
	writeStreamEnvelope(stream, resp, wasCover)
}

func writeStreamEnvelope(stream *quic.Stream, env *protocol.Envelope, wasCover bool) {
	var body []byte
	if wasCover {
		if wrapped, err := protocol.WrapEnvelope(env); err == nil {
			body = wrapped
		}
	}
	if body == nil {
		body, _ = json.Marshal(env)
	}
	_, _ = stream.Write(append(body, '\n'))
}

func NextProto() string { return nextProto }
