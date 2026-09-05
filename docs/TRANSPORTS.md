# Rangoon transport methods

This document explains the lab transport methods currently implemented in
Rangoon and where they live in the codebase.

Rangoon separates the encrypted agent protocol from the network carrier:

```text
agent task protocol  -> protocol.Envelope + ECDH/PSK/AES-GCM
transport carrier    -> HTTPS, mTLS HTTPS, WebSocket TLS, QUIC, or TCP
```

That means each transport carries the same outer `protocol.Envelope`. The
transport changes how bytes move over the network, not the task/result protocol.

## Transport summary

| Type | Network | Default endpoint | Notes |
| --- | --- | --- | --- |
| `https-beacon` | TCP/TLS/HTTPS | `POST /api/v1/agent/checkin` | Default pull-beacon transport |
| `https-mtls-beacon` | TCP/TLS/HTTPS + client cert | `POST /api/v1/agent/checkin` | Requires authorized lab agent certificate |
| `websocket-tls` | TCP/TLS/WebSocket | `GET /api/v1/agent/stream` | WebSocket carrier for the same envelope |
| `quic` | UDP/QUIC/TLS | QUIC stream | UDP transport using `quic-go` |
| `tcp-beacon` | TCP | length-prefixed frame | Raw TCP carrier for the same envelope |

Legacy compatibility is still enabled:

```text
https-beacon / https-mtls-beacon also accept POST /beacon
websocket-tls also accepts GET /ws
```

## Shared transport interface

The shared interface is in:

```text
internal/transport/transport.go
```

Core interface:

```go
type Listener interface {
    Type() string
    Start(ctx context.Context, ready chan<- error)
    Done() <-chan struct{}
    Err() error
}
```

`operatorlocal.Service` uses this interface so listener management does not
need to know whether the listener is HTTPS, mTLS, WebSocket, QUIC, or TCP.

Transport selection happens in:

```text
internal/operatorlocal/service.go
```

The selection logic maps:

```text
https-beacon        -> internal/transport/httpsbeacon
https-mtls-beacon   -> internal/transport/httpsbeacon with required client cert
websocket-tls       -> internal/transport/websockettls
quic                -> internal/transport/quic
tcp-beacon          -> internal/transport/tcpbeacon
```

## URL path and query handling

Default paths and query helpers are in:

```text
internal/transport/transport.go
```

Current defaults:

```text
https-beacon        /api/v1/agent/checkin
https-mtls-beacon   /api/v1/agent/checkin
websocket-tls       /api/v1/agent/stream
quic                no HTTP path
tcp-beacon          no HTTP path
```

If the listener public URL includes a custom path, Rangoon uses that path:

```text
https://192.168.0.204:8443        -> /api/v1/agent/checkin
https://192.168.0.204:8443/lab    -> /lab
wss://192.168.0.204:8445          -> /api/v1/agent/stream
wss://192.168.0.204:8445/lab-ws   -> /lab-ws
quic://192.168.0.204:8446         -> no path
tcp://192.168.0.204:8447          -> no path
```

Generated HTTP and WebSocket agent URLs include real protocol metadata:

```text
protocol=1
agent_version=<current agent version>
```

Server behavior:

```text
missing protocol    allowed for backward compatibility
protocol=1          allowed
protocol=other      rejected
```

## HTTPS beacon

Type:

```text
https-beacon
```

Implementation:

```text
internal/transport/httpsbeacon/listener.go
```

Behavior:

```text
agent -> HTTPS POST -> server
server -> JSON response -> agent
```

The HTTPS listener:

1. Loads or creates the server TLS certificate.
2. Mounts the configured endpoint path.
3. Accepts a JSON `protocol.Envelope`.
4. Validates the transport query parameter.
5. Passes the envelope into the shared server handler.
6. Returns a JSON `protocol.Envelope` response.

Example:

```text
listener add lab \
  --type=https-beacon \
  --bind=0.0.0.0:8443 \
  --url=https://192.168.0.204:8443
```

Generated agent URL:

```text
https://192.168.0.204:8443/api/v1/agent/checkin?agent_version=<current-agent-version>&protocol=1
```

## HTTPS mTLS beacon

Type:

```text
https-mtls-beacon
```

Implementation:

```text
internal/transport/httpsbeacon/listener.go
internal/server/mtls.go
```

This reuses the HTTPS beacon carrier, but enables:

```go
tls.RequireAndVerifyClientCert
```

The server creates and stores lab agent certificate material in:

```text
server-state/agent-ca.crt
server-state/agent-ca.key
server-state/agent-client.crt
server-state/agent-client.key
```

The authenticated operator API exposes the mTLS bundle for payload generation:

```text
GET /api/agent-mtls-bundle
```

The generator embeds the client certificate/key into the generated lab agent.
The mTLS listener then accepts only agents presenting a certificate signed by
the lab agent CA.

Example:

```text
listener add lab-mtls \
  --type=https-mtls-beacon \
  --bind=0.0.0.0:8444 \
  --url=https://192.168.0.204:8444
```

## WebSocket TLS

Type:

```text
websocket-tls
```

Implementation:

```text
internal/transport/websockettls/listener.go
internal/wsutil/wsutil.go
```

Behavior:

```text
agent -> WSS connection -> JSON envelope frame
server -> JSON envelope frame -> agent
```

The WebSocket implementation is intentionally small:

```text
no compression
no extensions
one envelope request/response per exchange
```

The helper in `internal/wsutil` handles the WebSocket handshake and basic
frame read/write. The transport listener validates query parameters before
upgrading the connection.

Example:

```text
listener add lab-ws \
  --type=websocket-tls \
  --bind=0.0.0.0:8445 \
  --url=wss://192.168.0.204:8445
```

Generated agent URL:

```text
wss://192.168.0.204:8445/api/v1/agent/stream?agent_version=<current-agent-version>&protocol=1
```

## QUIC

Type:

```text
quic
```

Implementation:

```text
internal/transport/quic/listener.go
internal/implant/implant.go
```

Dependency:

```text
github.com/quic-go/quic-go
```

QUIC uses UDP and TLS. In Rangoon, each exchange uses a QUIC stream:

```text
agent -> QUIC connection over UDP
agent -> open QUIC stream
agent -> JSON protocol.Envelope
server -> JSON protocol.Envelope
```

The QUIC ALPN is:

```text
rangoon-quic-v1
```

Example:

```text
listener add lab-quic \
  --type=quic \
  --bind=0.0.0.0:8446 \
  --url=quic://192.168.0.204:8446
```

## TCP beacon

Type:

```text
tcp-beacon
```

Implementation:

```text
internal/transport/tcpbeacon/listener.go
internal/transport/tcpframe/frame.go
```

Behavior:

```text
agent -> TCP frame -> server
server -> TCP frame -> agent
```

Each frame is:

```text
4-byte big-endian length + covered JSON protocol.Envelope
```

The TCP listener accepts one beacon request and returns one response per
connection. It does not use HTTP paths, HTTP query parameters, TLS certificates,
or WebSocket upgrade headers.

Example:

```text
listener add lab-tcp \
  --type=tcp-beacon \
  --bind=0.0.0.0:8447 \
  --url=tcp://192.168.0.204:8447
```

Generated agent URL:

```text
tcp://192.168.0.204:8447
```

## TCP link

Command:

```text
link_tcp
```

Implementation:

```text
internal/implant/link_tcp.go
```

`link_tcp` runs on an existing parent agent. It starts a TCP listener on that
host. A child payload generated with `tcp-beacon` connects to the parent
listener, and the parent forwards the child's envelopes to the Rangoon server
inside the parent's encrypted session.

```text
child tcp-beacon payload -> parent link_tcp listener -> parent beacon -> server
```

Usage:

```text
link_tcp <port>
link_tcp <bind-host> <port>
link_tcp stop <port>
```

Child payload generation:

```text
generate --type=tcp-beacon --url=tcp://PARENT_HOST:8447 --os=linux --arch=amd64
```

Linked child sessions appear with listener type:

```text
link_tcp
```

Operational note: QUIC requires UDP firewall rules, not TCP firewall rules.
For example, check a local QUIC listener with:

```bash
lsof -nP -iUDP:8446
```

## Agent-side transport selection

Agent-side selection is in:

```text
internal/implant/implant.go
```

The generated payload receives its transport type through build-time config:

```text
rangoon/internal/config.Transport
```

The exchange function chooses the carrier:

```text
websocket-tls -> WSS exchange
quic          -> QUIC exchange
tcp-beacon    -> TCP frame exchange
default       -> HTTPS POST exchange
```

## Generator behavior

Generator code is in:

```text
internal/generator/generator.go
```

The generator injects:

```text
ServerURL
PSK
Transport
SleepStr
JitterStr
Version
ClientCertB64
ClientKeyB64
ServerCAB64
```

For HTTP and WebSocket transports, it also adds:

```text
protocol=1
agent_version=<current agent version>
```

QUIC and TCP payload URLs do not use HTTP query parameters.

QUIC does not use HTTP query parameters.

## Testing coverage

Relevant tests:

```text
internal/operatorlocal/service_test.go
internal/transport/transport_test.go
internal/implant/transport_test.go
internal/server/https_test.go
internal/server/cert_test.go
```

These cover:

```text
starting/stopping all transport listener types
default path derivation
custom path preservation
legacy path compatibility
protocol query validation
mTLS certificate generation and verification
```
