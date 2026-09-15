# Darwin cross-compile setup

This guide is for users who run Rangoon or Rangoon Mythic on Linux but want to
generate full macOS payloads with native module support.

You only need this when a Linux builder must create macOS payloads with:

- BOF runner
- Mach-O runner
- dylib runner
- WASM runner when the macOS build needs cgo/native support
- rinject/native macOS helpers

Without this setup, Linux can still build a basic macOS payload only if
`RANGOON_ALLOW_DARWIN_NO_CGO=1` is set, but that basic payload does not include
the macOS native module runners.

## What Rangoon expects

Rangoon looks for an osxcross-style toolchain with:

```text
target/bin/oa64-clang   macOS arm64 / Apple Silicon
target/bin/o64-clang    macOS amd64 / Intel
```

Set:

```bash
export RANGOON_OSXCROSS_ROOT=/path/to/osxcross
```

Example:

```bash
export RANGOON_OSXCROSS_ROOT=/opt/osxcross
```

## 1. Prepare a macOS SDK archive

osxcross needs a macOS SDK. Rangoon does not download or ship the Apple SDK.
Create the SDK archive from a Mac that has Xcode or Command Line Tools
installed, and only use it according to Apple’s license terms.

On macOS:

```bash
SDK_PATH="$(xcrun --sdk macosx --show-sdk-path)"
SDK_PARENT="$(dirname "$SDK_PATH")"
SDK_NAME="$(basename "$SDK_PATH")"
tar -C "$SDK_PARENT" -czf "$HOME/Desktop/$SDK_NAME.tar.gz" "$SDK_NAME"
```

Copy that archive to the Linux builder.

Example:

```bash
scp "$HOME/Desktop/MacOSX*.sdk.tar.gz" user@linux-builder:/tmp/
```

## 2. Install Linux build dependencies

On Ubuntu/Debian:

```bash
sudo apt-get update
sudo apt-get install -y \
  git clang cmake make patch xz-utils cpio file rsync \
  libssl-dev libxml2-dev libbz2-dev zlib1g-dev liblzma-dev uuid-dev
```

## 3. Build osxcross

Choose an install path. These examples use `/opt/osxcross`.

```bash
sudo git clone https://github.com/tpoechtrager/osxcross.git /opt/osxcross
sudo chown -R "$USER":"$USER" /opt/osxcross
cd /opt/osxcross
mkdir -p tarballs
cp /tmp/MacOSX*.sdk.tar.gz tarballs/
UNATTENDED=1 OSX_VERSION_MIN=11.0 ./build.sh
```

Verify:

```bash
/opt/osxcross/target/bin/oa64-clang --version
/opt/osxcross/target/bin/o64-clang --version
```

If you only need Apple Silicon, `oa64-clang` is the important one. If you only
need Intel macOS, `o64-clang` is the important one.

## 4. Use with standalone Rangoon on Linux

Start the Rangoon server with the toolchain path in the environment:

```bash
cd Rangoon
export RANGOON_OSXCROSS_ROOT=/opt/osxcross
go run ./cmd/rangoon-server \
  -addr 0.0.0.0:8443 \
  -api-addr 0.0.0.0:9443 \
  -operator-password 'change-this-password'
```

Then generate macOS payloads normally:

```text
rangoon> generate --listener=lab-https --os=darwin --arch=arm64 --sleep=30 --jitter=20
rangoon> generate --listener=lab-https --os=darwin --arch=amd64 --sleep=30 --jitter=20
```

Expected output format:

```text
darwin/arm64 -> Mach-O executable
darwin/amd64 -> Mach-O executable
```

## 5. Use with Rangoon Mythic on Linux

Package the Mythic payload type with the osxcross path set:

```bash
cd Rangoon
export RANGOON_OSXCROSS_ROOT=/opt/osxcross
./integrations/mythic/package_payload_type.sh
```

Install the generated payload type into Mythic:

```bash
cd /path/to/Mythic
sudo ./mythic-cli install folder /path/to/Rangoon/.mythic-build/rangoon
sudo ./mythic-cli start
```

In Mythic payload creation, choose:

```text
goos: darwin
goarch: arm64 or amd64
macos_build: native
```

Use `macos_build: basic` only when you intentionally want a smaller/non-cgo
macOS payload without BOF/Mach-O/dylib/wasm/rinject native runners.

## 6. Quick build test

Inside a Linux shell where `RANGOON_OSXCROSS_ROOT` is set:

```bash
go run ./cmd/rangoon-mythic-build \
  -goos darwin \
  -goarch arm64 \
  -url http://127.0.0.1:80/data \
  -sleep 10 \
  -jitter 20 \
  -transport mythic-http \
  -payload-uuid test-uuid \
  -crypto-type none \
  -out /tmp/rangoon-darwin-arm64
```

Check the first four bytes:

```bash
od -An -tx1 -N4 /tmp/rangoon-darwin-arm64
```

Mach-O output should start with:

```text
cf fa ed fe
```

Linux ELF output starts with:

```text
7f 45 4c 46
```

## Notes

- Do not commit the macOS SDK, osxcross toolchain, or generated payloads to
  GitHub.
- Keep osxcross on the Linux builder or inside the Mythic payload-type package.
- If the Mythic container fails with a missing osxcross shared library, rebuild
  the payload-type package after updating `RANGOON_OSXCROSS_ROOT`; the package
  script bundles known required osxcross runtime libraries.
