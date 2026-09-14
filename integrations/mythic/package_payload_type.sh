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
