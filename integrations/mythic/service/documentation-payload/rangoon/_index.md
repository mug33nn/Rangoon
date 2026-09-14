# Rangoon

Rangoon is a cross-platform Go agent that can be built for Mythic with the
standard Mythic `http` C2 profile. This Mythic mode is separate from the normal
Rangoon server/client workflow.

## Supported targets

- Linux: `amd64`, `arm64`
- macOS: `amd64`, `arm64`

## C2 profile

Use the Mythic `http` C2 profile when creating a Rangoon payload.

Common lab examples:

- Plain HTTP: `callback_host=http://<host>`, `callback_port=80`
- HTTPS: `callback_host=https://<host>`, `callback_port=443`

For HTTPS, the Mythic HTTP C2 profile must run with `use_ssl: true`. If the
configured certificate and key files do not exist, the Mythic HTTP profile can
generate a self-signed certificate when it starts.

Rangoon supports Mythic AESPSK mode:

- `AESPSK: aes256_hmac` with `encrypted_exchange_check: true`
- `AESPSK: none` with `encrypted_exchange_check: false`

## Build parameters

- `goos`: target OS, normally `linux` or `darwin`
- `goarch`: target CPU, normally `amd64` or `arm64`
- `sleep`: callback interval in seconds
- `jitter`: callback jitter percentage

## Commands

Core:

- `info`
- `sysinfo`
- `pwd`
- `cd`
- `ls`
- `cat`
- `find`
- `rm`
- `sleep`
- `exit`

Host and network inventory:

- `ps`
- `ps_net`
- `env`
- `disk_usage`
- `interfaces`
- `routes`
- `netstat`
- `service_status`
- `defenses`
- `privesc`
- `persist_list`

Network/operator utilities:

- `portscan`
- `rportfwd`
- `link_tcp`
- `sshexec`

macOS-specific commands:

- `browser_history`
- `clipboard`
- `wifi`
- `creds`
- `keychain`
- `keychain_find`
- `tcc`
- `spotlight`
- `jxa`
- `osa`
- `askpass`

Advanced/experimental:

- `rinject`
- `rspawn`
- `rspawnto`

## Module support status

Native Rangoon supports BOF, WASM, Mach-O object/executable, and dylib modules.
The Mythic integration currently registers text-output commands first. File API
support for loading BOF/module files directly through Mythic is the next module
integration step.

