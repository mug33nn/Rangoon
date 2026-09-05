#!/bin/sh
# Build raw shellcode from a .S source: assemble with clang, extract the
# code section bytes to a flat .bin next to it.
#
# Usage:
#   ./build.sh mac-arm64/hello.S            # -> mac-arm64/hello.bin
#   clang -arch x86_64 ... is used automatically for linux-amd64 sources
#
# Host-specific extraction (objcopy on Linux would also drag in
# .note.gnu.property, so both hosts parse a hex dump instead):
#   macOS: otool -t          (Mach-O __TEXT,__text bytes)
#   Linux: objdump -s -j .text
set -e

if [ $# -lt 1 ]; then
    echo "usage: $0 <input.S> [output.bin]" >&2
    exit 1
fi

in=$1
out=${2:-$(dirname "$in")/$(basename "$in" .S).bin}

case "$in" in
    *amd64*) arch=x86_64 ;;
    *)       arch=arm64   ;;
esac

obj=$(mktemp -t rangoon-sc).o
trap 'rm -f "$obj"' EXIT

clang -c -arch "$arch" -o "$obj" "$in"

if command -v otool >/dev/null 2>&1; then
    # otool -t layout differs by arch:
    #   arm64: "addr  dword dword ..." where each 8-hex group is the
    #          big-endian rendering of 4 memory bytes -> reverse pairs
    #   x86:   "addr  byte byte ..." individual memory-order bytes
    otool -t "$obj" | awk '
        /\(__TEXT,__text\) section/ { inz = 1; next }
        inz && NF > 1 {
            for (i = 2; i <= NF; i++) {
                if ($i ~ /^[0-9a-f]+$/) {
                    n = length($i)
                    if (n == 8)
                        printf "%s%s%s%s", substr($i,7,2), substr($i,5,2), substr($i,3,2), substr($i,1,2)
                    else if (n == 2)
                        printf "%s", $i
                }
            }
        }
        END { printf "\n" }' | xxd -r -p > "$out"
elif command -v objdump >/dev/null 2>&1; then
    # objdump -s prints "addr  dword dword ...  ascii"; keep only the
    # 8-hex-char dword columns so the ASCII tail cannot pollute the bytes.
    objdump -s -j .text "$obj" | awk '
        /^[[:space:]]*[0-9a-f]+[[:space:]]/ {
            for (i = 2; i <= NF; i++)
                if ($i ~ /^[0-9a-f]+$/ && length($i) == 8) printf "%s", $i
        }
        END { printf "\n" }' | xxd -r -p > "$out"
else
    echo "need otool (macOS) or objdump (Linux) to extract bytes" >&2
    exit 1
fi

echo "$in -> $out ($(wc -c < "$out" | tr -d ' ') bytes)"
