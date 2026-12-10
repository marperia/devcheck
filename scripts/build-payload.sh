#!/bin/sh
# Generate the seven embedded diagnostic executables (no GUI or CGO).
set -eu
cd "$(dirname "$0")/.."
mkdir -p installer/assets/payload
for target in linux/386 linux/amd64 linux/arm64 linux/arm windows/386 windows/amd64 windows/arm64; do
 os=${target%/*}
 arch=${target#*/}
 name=$arch
 ext=
 [ "$arch" != arm ] || name=armv7
 [ "$os" != windows ] || ext=.exe
 echo "Diagnostic payload: $os/$arch"
 file="installer/assets/payload/devcheck-$os-$name$ext"
 CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOARM=7 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$file.tmp" ./diagnostic
 mv "$file.tmp" "$file"
done
