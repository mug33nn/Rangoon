// Package config holds the per-payload settings injected at build time
// by the server's "generate" command via -ldflags -X. Only string values
// are used because -X only works on strings.
package config

var (
	ServerURL     = "https://127.0.0.1:8443"
	PSK           = "dev-rangoon-change-me"
	Transport     = "https-beacon"
	ClientCertB64 = ""
	ClientKeyB64  = ""
	ServerCAB64   = ""
	SleepStr      = "5"
	JitterStr     = "20"
	// MythicPayloadUUID is injected for payloads built in mythic-http mode.
	// It is the UUID Mythic assigns to the payload at build time.
	MythicPayloadUUID = ""
	// Version is injected by generate from protocol.AgentVersion.
	Version = "0.0"
)
