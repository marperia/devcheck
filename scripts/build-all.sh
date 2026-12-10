#!/bin/sh
# Attempt every desktop GUI target with the available toolchains.
set -eu
cd "$(dirname "$0")/.."
sh scripts/build-payload.sh
failed=""
if [ "$#" -eq 0 ]; then
 set -- linux-amd64 linux-386 linux-arm64 linux-armv7 windows-amd64 windows-386 windows-arm64 darwin-amd64 darwin-arm64
fi
for target in "$@"; do
 if ! sh scripts/build-installer.sh --target "$target" --reuse-payload; then
  failed="$failed $target"
 fi
done
if [ -n "$failed" ]; then
 printf 'Failed targets:%s\n' "$failed" >&2
 exit 1
fi
