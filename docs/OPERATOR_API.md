# Operator API

The operator API is a loopback HTTPS JSON API for separating the Rangoon team
server from operator clients. It is enabled by default on `127.0.0.1:9443` and
requires either a bearer token from `server-state/operator-token` or password
login when the server was started with `-operator-password`.

Start a headless server:

```sh
go run ./cmd/rangoon-server -addr 0.0.0.0:8443 -no-console
```

Connect with the standalone client:

```sh
go run ./cmd/rangoon-client -url https://127.0.0.1:9443 -state server-state
```

Or connect with the terminal UI:

```sh
go run ./cmd/rangoon-tui -url https://127.0.0.1:9443 -state server-state
```

The client pins the API certificate by loading `server-state/server.crt`.
The pinned certificate must match the certificate served by the currently
running API process. If `-rotate-tls` is used while another server process is
still running from the same `-state` directory, the cert on disk can differ from
the live in-memory cert. Stop the old server before rotating TLS, or restart all
clients after rotation.

Password login:

```sh
go run ./cmd/rangoon-server -no-console -operator-password='change-this-long-password'
go run ./cmd/rangoon-client -url https://127.0.0.1:9443 -ca server-state/server.crt -password='change-this-long-password'
```

TUI password login:

```sh
go run ./cmd/rangoon-tui -url https://127.0.0.1:9443 -ca server-state/server.crt -password='change-this-long-password'
```

If the client has no token file and no `-password`/`-password-file`, it prompts
for the operator password.

## Endpoints

All endpoints except `/api/login` require:

```text
Authorization: Bearer <token>
```

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/api/login` | exchange operator password for bearer token |
| `GET` | `/api/health` | API/server status |
| `GET` | `/api/sessions` | live sessions |
| `GET` | `/api/clients` | active/recent operator API clients |
| `GET` | `/api/listeners` | beacon listener jobs |
| `POST` | `/api/listeners` | create/start a named beacon listener |
| `DELETE` | `/api/listeners/{name}` | stop a named beacon listener |
| `GET` | `/api/agent-mtls-bundle` | authenticated lab agent mTLS material |
| `GET` | `/api/history` | persisted session records |
| `GET` | `/api/sessions/{id}/tasks` | task history |
| `GET` | `/api/sessions/{id}/results` | persisted task result history |
| `GET` | `/api/sessions/{id}/terminal` | persisted UI terminal transcript |
| `POST` | `/api/sessions/{id}/tasks` | queue a task |
| `POST` | `/api/sessions/{id}/downloads` | queue a server-side file download |
| `POST` | `/api/sessions/{id}/uploads` | stage a local file on the server and queue upload chunks |
| `GET` | `/api/downloads` | list server-side download records |
| `GET` | `/api/downloads/{download_id}/file` | sync/download a completed file from the server |
| `DELETE` | `/api/downloads/{download_id}` | delete a server-side downloaded file and record |
| `GET` | `/api/uploads` | list server-side upload records |
| `DELETE` | `/api/uploads/{upload_id}` | delete a server-side upload staging file and record |
| `PUT` | `/api/sessions/{id}/note` | set a session note |
| `PUT` | `/api/sessions/{id}/tags` | set session tags |
| `DELETE` | `/api/sessions/{id}` | remove a session from active registry and persisted history |
| `GET` | `/api/sessions/{id}/export` | export session/tasks/audit |
| `GET` | `/api/audit?limit=200` | audit events |
| `POST` | `/api/operator/terminal` | append an operator terminal transcript/audit record |
| `GET` | `/api/events` | Server-Sent Events result/terminal stream |
| `GET` | `/api/autorun` | current autorun list |
| `POST` | `/api/autorun` | replace autorun list |
| `POST` | `/api/sessions/{id}/socks` | start server-side SOCKS |
| `DELETE` | `/api/socks` | stop server-side SOCKS |

Queue task request:

```json
{
  "cmd": "sysinfo",
  "args": [],
  "ttl_seconds": 300
}
```

Create listener request:

```json
{
  "name": "lab-linux",
  "type": "https-beacon",
  "bind_addr": "0.0.0.0:8443",
  "public_url": "https://192.168.0.204:8443"
}
```

Listener `type` defaults to `https-beacon` when omitted. Supported values:

```text
https-beacon
https-mtls-beacon
websocket-tls
quic
tcp-beacon
```

For HTTP and WebSocket transports, the listener path is derived from
`public_url`:

```text
https://host:8443       -> /api/v1/agent/checkin
https://host:8443/lab   -> /lab
wss://host:8445         -> /api/v1/agent/stream
wss://host:8445/lab-ws  -> /lab-ws
```

`quic` and `tcp-beacon` do not use URL paths.

HTTPS listeners also accept legacy `POST /beacon`; WebSocket listeners also
accept legacy `GET /ws`. Generated HTTP and WebSocket payload URLs include
`protocol=1` and `agent_version=<current agent version>`. Missing values are
allowed for backward compatibility; unsupported `protocol` values are rejected.

Task states are `queued`, `running`, `completed`, `failed`, and `expired`.
The internal model also reserves `sent` for clients that want to distinguish
delivery from execution in future transports.

Direct remote client without SSH tunnel:

```sh
go run ./cmd/rangoon-server \
  -addr 0.0.0.0:8443 \
  -api-addr 0.0.0.0:9443 \
  -no-console \
  -operator-password='change-this-long-password' \
  -tls-hosts localhost,127.0.0.1,192.168.0.204 \
  -rotate-tls
```

Copy `server-state/server.crt` to the client machine and connect:

```sh
go run ./cmd/rangoon-client \
  -url https://192.168.0.204:9443 \
  -ca server.crt \
  -password='change-this-long-password' \
  -name client-a
```

TUI:

```sh
go run ./cmd/rangoon-tui \
  -url https://192.168.0.204:9443 \
  -ca server.crt \
  -password='change-this-long-password' \
  -name client-b
```

Only expose `-api-addr 0.0.0.0:9443` on a private lab network. Password login
authenticates the operator, while the copied CA certificate lets the client
verify it is talking to the expected server.

To compare the disk cert with the live API cert:

```sh
openssl x509 -in server-state/server.crt -noout -fingerprint -sha256

openssl s_client -connect 127.0.0.1:9443 -servername 127.0.0.1 -showcerts </dev/null 2>/dev/null \
  | openssl x509 -noout -fingerprint -sha256
```

To see operator clients from the console, run:

```text
rangoon> clients
```

The view reports active event-stream clients and recent authenticated API
callers. Agent/beacon connections are separate and are still listed with
`sessions`.

Clients can send `X-Rangoon-Client-Name` to make server-side client tracking
stable across multiple HTTP connections. The CLI and TUI set that header when
started with `-name`.
