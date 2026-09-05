package server

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"sync"
	"time"

	"rangoon/internal/protocol"
)

const (
	streamChunk       = 32 * 1024 // max bytes per StreamMsg
	streamMaxQ        = 512       // max queued server->agent stream messages
	socksDeadline     = 30 * time.Second
	streamDialTimeout = 10 * time.Second
)

// streamState is one tunneled TCP connection, server side. Downstream
// (operator -> agent) bytes are queued on the session; upstream
// (agent -> operator) bytes arrive via HandleMsg and are pushed to the
// operator connection through up.
type streamState struct {
	id   string
	conn net.Conn

	ready   chan struct{} // closed once the agent's dial result is known
	dialErr string

	up          chan []byte
	upOnce      sync.Once
	drained     chan struct{} // closed by the writer after st.up is empty
	drainedOnce sync.Once
}

func (st *streamState) closeUp() {
	st.upOnce.Do(func() { close(st.up) })
}

func (st *streamState) markDrained() {
	st.drainedOnce.Do(func() { close(st.drained) })
}

// --- session stream table -------------------------------------------------

func (sess *Session) addStream(id string, st *streamState) {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.streams == nil {
		sess.streams = make(map[string]*streamState)
	}
	sess.streams[id] = st
}

func (sess *Session) getStream(id string) *streamState {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	return sess.streams[id]
}

// queueDown appends a server->agent stream message, dropping and closing
// the stream if the operator outpaces the agent unreasonably.
func (sess *Session) queueDown(m protocol.StreamMsg) bool {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if len(sess.down) >= streamMaxQ {
		return false
	}
	sess.down = append(sess.down, m)
	return true
}

// drainDown returns and clears queued server->agent stream messages.
func (sess *Session) drainDown() []protocol.StreamMsg {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	out := sess.down
	sess.down = nil
	return out
}

// closeStream tears down one stream; notifyAgent sends a close downstream.
func (s *Server) closeStream(sess *Session, id string, notifyAgent bool) {
	sess.mu.Lock()
	st := sess.streams[id]
	if st != nil {
		delete(sess.streams, id)
	}
	if notifyAgent {
		sess.down = append(sess.down, protocol.StreamMsg{ID: id, Op: "close"})
	}
	sess.mu.Unlock()

	if st != nil {
		// stop new upstream sends, let the writer flush buffered data to
		// the operator, THEN close the TCP connection - closing first
		// loses whatever is still queued in st.up
		st.closeUp()
		select {
		case <-st.drained:
		case <-time.After(2 * time.Second):
		}
		st.conn.Close()
	}
}

// --- agent -> operator routing (called from HandleMsg) --------------------

func (s *Server) handleAgentStreams(sess *Session, msgs []protocol.StreamMsg) {
	if os.Getenv("RG_DBG") != "" {
		fmt.Fprintf(os.Stderr, "server: agent-streams batch %d\n", len(msgs))
	}
	for _, m := range msgs {
		if os.Getenv("RG_DBG") != "" {
			fmt.Fprintf(os.Stderr, "server: stream op %s %s len=%d\n", m.ID, m.Op, len(m.Data))
		}
		st := sess.getStream(m.ID)
		switch m.Op {
		case "open":
			if st != nil {
				close(st.ready)
			}
		case "fail":
			if st != nil {
				st.dialErr = m.Err
				close(st.ready)
			}
			s.closeStream(sess, m.ID, false)
		case "data":
			if st == nil {
				// rdial still in flight (rportfwd) - buffer until the
				// destination connection is registered
				sess.mu.Lock()
				if len(sess.upPending[m.ID]) < 64 {
					sess.upPending[m.ID] = append(sess.upPending[m.ID], m)
				}
				sess.mu.Unlock()
				continue
			}
			select {
			case st.up <- m.Data:
			case <-time.After(10 * time.Second):
				s.closeStream(sess, m.ID, true)
			}
		case "rdial":
			// rportfwd: agent accepted a connection; server dials the
			// real destination and relays both directions
			go func(m protocol.StreamMsg) {
				conn, err := net.DialTimeout("tcp", m.Addr, streamDialTimeout)
				if err != nil {
					sess.queueDown(protocol.StreamMsg{ID: m.ID, Op: "fail", Err: err.Error()})
					return
				}
				st := &streamState{
					id:      m.ID,
					conn:    conn,
					ready:   make(chan struct{}),
					up:      make(chan []byte, 128),
					drained: make(chan struct{}),
				}
				sess.addStream(m.ID, st)

				// flush agent data that arrived while the dial was in flight
				sess.mu.Lock()
				pending := sess.upPending[m.ID]
				delete(sess.upPending, m.ID)
				sess.mu.Unlock()
				for _, pm := range pending {
					st.up <- pm.Data
				}

				sess.queueDown(protocol.StreamMsg{ID: m.ID, Op: "open"})

				// destination -> agent
				go func() {
					buf := make([]byte, streamChunk)
					for {
						n, rerr := conn.Read(buf)
						if n > 0 {
							chunk := make([]byte, n)
							copy(chunk, buf[:n])
							if !sess.queueDown(protocol.StreamMsg{ID: m.ID, Op: "data", Data: chunk}) {
								s.closeStream(sess, m.ID, true)
								return
							}
						}
						if rerr != nil {
							s.closeStream(sess, m.ID, true)
							return
						}
					}
				}()

				// agent -> destination
				go func() {
					defer st.markDrained()
					for chunk := range st.up {
						if _, err := conn.Write(chunk); err != nil {
							s.closeStream(sess, m.ID, true)
							return
						}
					}
				}()
			}(m)
		case "close":
			s.closeStream(sess, m.ID, false)
		}
	}
}

// --- SOCKS5 listener -------------------------------------------------------

// StartSocks binds a SOCKS5 listener that tunnels through the session.
func (s *Server) StartSocks(sess *Session, port int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.socksLn != nil {
		return "", fmt.Errorf("socks already listening on %s ('socks stop' first)", s.socksLn.Addr())
	}
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return "", err
	}
	s.socksLn = ln
	s.socksSessID = sess.ID
	s.socksStarted = time.Now()
	go s.socksAccept()
	return ln.Addr().String(), nil
}

// StopSocks closes the SOCKS5 listener (active streams keep draining).
func (s *Server) StopSocks() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.socksLn == nil {
		return false
	}
	s.socksLn.Close()
	s.socksLn = nil
	s.socksSessID = ""
	s.socksStarted = time.Time{}
	return true
}

// SocksInfo returns the current server-side SOCKS listener state.
func (s *Server) SocksInfo() (addr, sessionID string, started time.Time, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.socksLn == nil {
		return "", "", time.Time{}, false
	}
	return s.socksLn.Addr().String(), s.socksSessID, s.socksStarted, true
}

func (s *Server) socksAccept() {
	for {
		conn, err := func() (net.Conn, error) {
			s.mu.Lock()
			ln := s.socksLn
			s.mu.Unlock()
			if ln == nil {
				return nil, net.ErrClosed
			}
			return ln.Accept()
		}()
		if err != nil {
			return
		}
		go s.socksHandle(conn)
	}
}

func (s *Server) socksHandle(conn net.Conn) {
	s.mu.Lock()
	sessID := s.socksSessID
	s.mu.Unlock()
	sess := s.Get(sessID)
	if sess == nil {
		conn.Close()
		return
	}

	addr, err := socksHandshake(conn)
	if err != nil {
		conn.Close()
		return
	}

	s.mu.Lock()
	s.streamSeq++
	id := fmt.Sprintf("s%d", s.streamSeq)
	s.mu.Unlock()

	st := &streamState{
		id:      id,
		conn:    conn,
		ready:   make(chan struct{}),
		up:      make(chan []byte, 128),
		drained: make(chan struct{}),
	}
	sess.addStream(id, st)
	if !sess.queueDown(protocol.StreamMsg{ID: id, Op: "dial", Addr: addr}) {
		s.closeStream(sess, id, true)
		return
	}

	// operator -> agent: read the SOCKS connection, queue downstream
	go func() {
		buf := make([]byte, streamChunk)
		for {
			n, err := conn.Read(buf)
			if n > 0 {
				chunk := make([]byte, n)
				copy(chunk, buf[:n])
				if !sess.queueDown(protocol.StreamMsg{ID: id, Op: "data", Data: chunk}) {
					s.closeStream(sess, id, true)
					return
				}
			}
			if err != nil {
				s.closeStream(sess, id, true)
				return
			}
		}
	}()

	// wait for the agent's dial result, then reply to the SOCKS client
	go func() {
		select {
		case <-st.ready:
		case <-time.After(socksDeadline):
			s.closeStream(sess, id, true)
			return
		}
		if st.dialErr != "" {
			conn.Write([]byte{5, 1, 0, 1, 0, 0, 0, 0, 0, 0}) // general failure
			s.closeStream(sess, id, true)
			return
		}
		conn.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0}) // success
	}()

	// agent -> operator
	go func() {
		defer st.markDrained()
		for chunk := range st.up {
			if _, err := conn.Write(chunk); err != nil {
				s.closeStream(sess, id, true)
				return
			}
		}
	}()
}

// socksHandshake implements the minimal SOCKS5 server side: no-auth
// greeting + CONNECT. Returns the target host:port.
func socksHandshake(conn net.Conn) (string, error) {
	conn.SetReadDeadline(time.Now().Add(socksDeadline))

	hdr := make([]byte, 2)
	if _, err := io.ReadFull(conn, hdr); err != nil || hdr[0] != 5 {
		return "", errors.New("socks: bad greeting")
	}
	methods := make([]byte, int(hdr[1]))
	if _, err := io.ReadFull(conn, methods); err != nil {
		return "", err
	}
	if _, err := conn.Write([]byte{5, 0}); err != nil { // no auth
		return "", err
	}

	req := make([]byte, 4)
	if _, err := io.ReadFull(conn, req); err != nil || req[0] != 5 {
		return "", errors.New("socks: bad request")
	}
	if req[1] != 1 { // only CONNECT
		conn.Write([]byte{5, 7, 0, 1, 0, 0, 0, 0, 0, 0})
		return "", errors.New("socks: only CONNECT supported")
	}

	var host string
	switch req[3] {
	case 1: // IPv4
		b := make([]byte, 4)
		if _, err := io.ReadFull(conn, b); err != nil {
			return "", err
		}
		host = net.IP(b).String()
	case 3: // domain
		l := make([]byte, 1)
		if _, err := io.ReadFull(conn, l); err != nil {
			return "", err
		}
		b := make([]byte, int(l[0]))
		if _, err := io.ReadFull(conn, b); err != nil {
			return "", err
		}
		host = string(b)
	case 4: // IPv6
		b := make([]byte, 16)
		if _, err := io.ReadFull(conn, b); err != nil {
			return "", err
		}
		host = net.IP(b).String()
	default:
		return "", errors.New("socks: bad address type")
	}

	p := make([]byte, 2)
	if _, err := io.ReadFull(conn, p); err != nil {
		return "", err
	}
	port := binary.BigEndian.Uint16(p)

	conn.SetReadDeadline(time.Time{})
	return net.JoinHostPort(host, strconv.Itoa(int(port))), nil
}
