#!/bin/sh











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
