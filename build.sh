#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ "$#" -gt 0 ]; then
 hostos=$(go env GOHOSTOS)
 hostarch=$(go env GOHOSTARCH)
 exe="dist/devcheck-installer-$hostos-$hostarch"
 [ "$hostos" != windows ] || exe="$exe.exe"
 if [ ! -x "$exe" ]; then
  cli="dist/devcheck-installer-$hostos-$hostarch-cli"
  [ "$hostos" != windows ] || cli="$cli.exe"
  [ -x "$cli" ] || sh build-installer.sh --cli-only
  exe="$cli"
 fi
 exec "$exe" "$@"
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
