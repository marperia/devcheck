#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ "$#" -gt 0 ]; then
 exec python3 bundle.py "$@"
fi
mkdir -p bin
for target in linux/386 linux/amd64 linux/arm64 linux/arm windows/386 windows/amd64 windows/arm64; do
 os=${target%/*}
 arch=${target#*/}
 name=$arch
 ext=
 [ "$arch" != arm ] || name=armv7
 [ "$os" != windows ] || ext=.exe
 echo "Building $os/$arch"
 CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOARM=7 go build -trimpath -o "bin/devcheck-$os-$name$ext.tmp" .
 mv "bin/devcheck-$os-$name$ext.tmp" "bin/devcheck-$os-$name$ext"
done
