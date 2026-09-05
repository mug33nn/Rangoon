# Rangoon — Project Notes / Roadmap

Working notes for future development. Build in milestone order, verify each.

## Status (v0.8)

Done:
- [x] PSK-authenticated ECDH -> AES-256-GCM channel, encrypted metadata
- [x] Sessions, task lifecycle (queued/running/completed/failed), task log
- [x] Core tasks: info, exec, shell, ps, env, pwd, ls, read, write, rm,
      find, netstat, portscan, screenshot (macOS), get (staging),
      persist (LaunchAgent / @reboot cron), selfdelete, sleep, die
- [x] creds: catalog (ssh/cloud/dev/db/vpn/sys) + home-wide key/secret hunt
- [x] Job model: async task pool (8 workers), out-of-order results
- [x] defenses: EDR/monitoring recon (word-boundary proc match + paths +
      macOS ESF extensions + Linux services)
- [x] autorun: server-side tasks fired on every new session
- [x] Agent version stamping + stale-agent warnings
- [x] Console: liner (history, arrow keys), prompt suppression while
      tasks run, per-session full-output logs in logs/
- [x] Operator API split: neutral models, local adapter, loopback HTTPS JSON
      API, bearer-token auth, standalone `rangoon-client`
- [x] TUI client: sessions, current tasking, jobs, operator clients, history,
      audit, listener/status, and payload generation views
- [x] Named listener jobs: start without default listener, create/list/stop
      beacon listeners from API/CLI/TUI, generate payloads by listener name
- [x] Operator password login: bcrypt hash in state, `/api/login` exchanges
      password for the API bearer token over TLS
- [x] Operator state: persisted session history, task history, notes, tags,
      session export, and JSONL audit events
- [x] Task TTL expiry support for API-submitted queued tasks
- [x] Built-in benign inventory modules: sysinfo, processes, interfaces,
      routes, disk_usage, service_status
- [x] Signed external-module manifest verifier (Ed25519 + SHA-256) as the
      trust boundary for packaged lab modules
- [x] BOF-style native object examples and loaders: Mach-O `MH_OBJECT` on
      macOS and ELF `ET_REL` on Linux, with a minimal no-libc SDK.
- [x] CI workflow: test, race test, vet, staticcheck, server/client release
      cross-builds

## Milestone A — operational maturity: DONE (see above)

## Milestone B — movement / networking: DONE (v0.6-v0.7)

- [x] SOCKS5 reverse proxy (v0.6): server-side SOCKS5 listener, streams
      multiplexed over the beacon channel (dial/open/fail/data/close),
      agent fast-polls (300ms) while tunnels are open, downstream data
      buffered until the dial completes, operator-side drain-before-close.
      Verified: full HTTPS round-trip through the tunnel (curl --socks5-hostname).
      Debug: run server/agent with RG_DBG=1 for stream-op traces.
- [x] rportfwd (v0.7): agent binds <port>, accepted connections tunnel to
      the server which dials the real destination (rdial op + server-side
      early-data buffering). Verified: bidirectional relay + clean stop.
- [x] sshexec (v0.7): in-process SSH via x/crypto/ssh with a private key
      path (feed it creds output). First implant dependency - binary size
      grows; Rust implant later keeps this in check.
      Verified against a local test sshd (key auth + exec round-trip).
- [ ] SSH pivoting (dynamic forwarding / full client) - stretch

## Milestone C — AD from Unix (Poseidon territory)

- [ ] Kerberos suite via jcmturner/gokrb5 (implant's first big dep):
      klist (parse ccache), TGT requests (password/key), kerberoast,
      pass-the-key. Requires discussing dependency trade-off first.

## Milestone D — stealth (agent side)

- [x] Cover traffic v1 (v0.8): envelope hidden as CDN cache-management
      JSON (etag=base64 payload), padded to size buckets with randomized
      two-bucket selection; applied to ALL four transports; negotiated by
      request format (legacy raw envelopes still accepted on all paths);
      browser-style header dressing (UA pool, Accept, Origin on WS);
      rare long-dwell jitter breaks beacon periodicity.
- [ ] uTLS / JA3-JA4 masquerade: Go's default TLS ClientHello is a known
      Go signature; refraction-networking/utls fixes (biggest remaining
      wire tell for https/wss)
- [ ] QUIC masquerade: custom ALPN (rangoon-quic-v1) is itself a
      fingerprint - disguise as HTTP/3 (h3 ALPN + real http3 semantics)
- [ ] mTLS anomaly note: client-cert-requested TLS is rare in the wild
      and detectable; reserve https-mtls for infra you control
- [x] GET/POST split (v0.9, https-beacon + mtls variant): idle beacons
      answered with 304 Not Modified (cache-revalidation cover); tasking
      handed back as an ETag token, payload fetched via GET like a
      cache-buster (?v=<token>); results still ride POST bodies; raw
      legacy traffic keeps the direct response (bidirectional compat).
      Verified live: 8x 304 idle + GET task fetch.
- [ ] Per-agent URI pools baked at generate (path rotation)
- [ ] Redirectors / plausible domains / real certs in front of listeners
- [ ] Masquerading (Linux): argv rewrite via prctl, parent spoofing
- [ ] In-memory execution (Linux): memfd_create + fexecve staging
- [ ] Encrypted sleep / memory hygiene (Go-specific; Poseidon-style;
      hard - treat as research)

## Mach-O memory loader (v0.14) - COMPLETE

All three payload types load and run in-memory; see
docs/MACHO_LOADER_NOTES.md for the six bug fixes (import bits, segment
starts layout, page_start=0, runtime addressing, GOT load rewrite,
capture deadlock) and known-good constraints.

## macOS post-exploitation (v0.11) - organized by post-ex pillars - organized by post-ex pillars

Done:
- [x] jxa / osa (in-memory scripting bridge), askpass (native password dialog)
- [x] tcc (user+system TCC.db enum, honest SIP/FDA reporting)
- [x] keychain / keychain_find (inventory + single item)
- [x] clipboard / clipboard_watch, screenshot, persist (user LaunchAgent),
      persist_shellrc

Pillar gaps (priority order):

PRIVESC:
- [x] privesc (v0.11): root context, SIP status, SUID/SGID scan,
      launch-item permissions, user-writable PATH dirs (pure stat,
      no writes), passwordless sudo rules

CREDENTIALS (~50%):
- [ ] browser_creds (chromium v10 via keychain pepper; firefox key4.db -
      no keychain) + browser_cookies
- [x] wifi (v0.11): network services + preferred SSIDs, list-only;
      password retrieval deliberately left to keychain_find (prompt risk)
- [ ] keychain batch (iterate items, attempt -g per item - prompt-gated)
- [ ] Kerberos CCAPI (AD-joined Macs: klist, ccache theft)

ENUMERATION (~70%):
- [x] spotlight (v0.11): mdfind content search
- [x] browser_history (v0.11): chrome/edge/brave/safari, synthetic-tested;
      optional base-dir arg exists for testing
- [x] ps_net (v0.11): lsof socket<->process mapping
- [x] persist_list (v0.11): Launch*/cron/shell-rc/periodic inventory
- [ ] file watcher (Documents/.ssh monitoring)

LATERAL (~40%):
- [x] hostsweep (v0.11): ping+arp subnet discovery (prefix or CIDR);
      unit-tested parsing, NOT live-tested (LAN traffic)
- [ ] SSH agent hijack (SSH_AUTH_SOCK enumeration)
- [ ] Kerberos ticket use (chains with CCAPI)

PERSISTENCE (~40%):
- [ ] persist_list (shared with enumeration pillar)
- [ ] LaunchDaemons (root), login items (SMAppService), cron/periodic
- [ ] persistence rollback/cleanup commands

Cross-cutting:
- [ ] TCC-awareness: every permission-gated module probes and reports
      its TCC state instead of failing blind (chains with tcc output)
- [ ] frontapp + screen-lock awareness (beacon/surveillance pauses
      when user is active) - one JXA line each
- [ ] Keylogger (CGEventTap via cgo + Accessibility TCC - research)

## Poseidon feature mapping

| Poseidon capability | Rangoon status |
|---|---|
| shell / execute / jobs | done (job model v0.5) |
| file ops, upload/download | done |
| ps / file browser | done (ls/find) |
| port scan | done |
| SOCKS / port forwarding | Milestone B |
| SSH client + pivoting | Milestone B |
| Kerberos (klist/TGT/kerberoast/s4u) | Milestone C |
| sleep obfuscation | Milestone D (research) |
| BOF loader | basic Mach-O/ELF object support done |
| cross-platform (Windows/BSD) | later (Windows per PROJECT plan: per-OS task layer) |

## Quick wins (anytime)

- [ ] clipboard capture (pbpaste / xclip)
- [ ] saved WiFi passwords (macOS Keychain queries)
- [ ] zshrc persistence variant
- [ ] secrets regex scanner (AKIA..., ghp_..., sk_...) as a `secrets` task
- [ ] immediate-beacon after task batch (halve result latency)

## Server/GUI (parallel track)

- [x] move the interactive console out of `internal/server`
- [x] define an explicit in-process `OperatorService` boundary
- [x] daemon + REST-style JSON split (the API seam)
- [x] standalone operator client using the same console package
- [x] session notes + tagging
- [ ] multi-operator presence/locking
- [ ] TUI or web UI

## References

- Sliver (Go) - closest model; Poseidon agent for Mythic (open source) -
  production Unix implant design; Merlin; Havoc (GUI phase).
