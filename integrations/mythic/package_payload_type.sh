#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "$script_dir/../.." && pwd)"
out_root="${1:-"$repo_root/.mythic-build/rangoon"}"
payload_dir="$out_root/Payload_Type/rangoon"
source_dir="$payload_dir/rangoon/rangoon_source"

if [[ "$out_root" != "$repo_root/.mythic-build/"* && "$out_root" != /tmp/* ]]; then
  echo "Refusing to package outside .mythic-build or /tmp: $out_root" >&2
  exit 1
fi

mkdir -p "$out_root"
find "$out_root" -mindepth 1 -maxdepth 1 -exec rm -rf {} +

mkdir -p "$payload_dir/rangoon"
cp -R "$script_dir/service/." "$out_root/"
mkdir -p "$payload_dir/.docker/osxcross"

if [[ -n "${RANGOON_OSXCROSS_ROOT:-}" ]]; then
  if [[ ! -d "$RANGOON_OSXCROSS_ROOT/target/bin" ]]; then
    echo "RANGOON_OSXCROSS_ROOT is set, but target/bin was not found: $RANGOON_OSXCROSS_ROOT" >&2
    exit 1
  fi
  echo "Including Darwin cross-toolchain from: $RANGOON_OSXCROSS_ROOT"
  mkdir -p "$payload_dir/.docker/osxcross/target"
  for item in bin include lib libexec share toolchain.cmake; do
    if [[ -e "$RANGOON_OSXCROSS_ROOT/target/$item" ]]; then
      rsync -a "$RANGOON_OSXCROSS_ROOT/target/$item" "$payload_dir/.docker/osxcross/target/"
    fi
  done

  # Some osxcross helper/linker binaries are dynamically linked against the
  # Linux host's libxml2 soname. Ubuntu-built toolchains can require
  # libxml2.so.16, while Debian-based Mythic containers commonly ship
  # libxml2.so.2. Bundle the exact host runtime when available so the packaged
  # payload type can build native macOS payloads inside the container.
  mkdir -p "$payload_dir/.docker/osxcross/target/lib"
  if command -v ldconfig >/dev/null 2>&1; then
    while read -r dep_path; do
      [[ -n "$dep_path" && -e "$dep_path" ]] || continue
      cp -a "$dep_path" "$payload_dir/.docker/osxcross/target/lib/"
      if [[ -L "$dep_path" ]]; then
        dep_real="$(readlink -f "$dep_path")"
        [[ -n "$dep_real" && -e "$dep_real" ]] && cp -a "$dep_real" "$payload_dir/.docker/osxcross/target/lib/"
      fi
    done < <(ldconfig -p 2>/dev/null | awk '$1 == "libxml2.so.16" {print $NF}')
  fi

  sdk_src="$(find "$RANGOON_OSXCROSS_ROOT/target/SDK" -maxdepth 1 -mindepth 1 -type d -name 'MacOSX*.sdk' | sort | tail -n 1)"
  if [[ -z "$sdk_src" ]]; then
    echo "RANGOON_OSXCROSS_ROOT is set, but no MacOSX*.sdk was found under target/SDK" >&2
    exit 1
  fi
  sdk_name="$(basename "$sdk_src")"
  sdk_dst="$payload_dir/.docker/osxcross/target/SDK/$sdk_name"
  mkdir -p "$sdk_dst/System/Library"
  rsync -a "$sdk_src/usr" "$sdk_dst/"
  rsync -a "$sdk_src/System/Library/Frameworks" "$sdk_dst/System/Library/"
fi

mkdir -p "$source_dir"
rsync -a \
  --exclude '.git' \
  --exclude '.DS_Store' \
  --exclude '.mythic-build' \
  --exclude 'out' \
  --exclude 'downloads' \
  --exclude 'logs' \
  --exclude 'server-state' \
  --exclude 'rangoon-ui/build' \
  --exclude 'rangoon-ui/frontend/dist' \
  --exclude 'rangoon-ui/frontend/node_modules' \
  --exclude '__pycache__' \
  --exclude '*.pyc' \
  "$repo_root/" "$source_dir/"

echo "$out_root"
echo "Install on the Mythic host with:"
echo "  sudo ./mythic-cli install folder $out_root"
