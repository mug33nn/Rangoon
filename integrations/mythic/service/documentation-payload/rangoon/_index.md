# Rangoon

Rangoon is a Go implant that can be built in `mythic-http` mode for basic
Mythic checkin, tasking, and response handling.

This MVP supports:

- `info`
- `sysinfo`
- `pwd`
- `ls`
- `cd`
- `ps`
- `sleep`

When creating the payload, use the `http` C2 profile and set the profile crypto
option to `none`. Encrypted Mythic messages can be added after the plaintext
task loop is validated.
