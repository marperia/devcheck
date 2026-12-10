#!/bin/sh
set -eu
cd "$(dirname "$0")"
root=$(pwd)
mkdir -p installer/assets/payload dist
cp profiles.json dependencies.json diagnostic.sh diagnostic.bat diagnostic.ps1 android.sh android.bat installer/assets/
for target in linux/386 linux/amd64 linux/arm64 linux/arm windows/386 windows/amd64 windows/arm64; do
 os=${target%/*}
 arch=${target#*/}
 name=$arch
 ext=
 [ "$arch" != arm ] || name=armv7
 [ "$os" != windows ] || ext=.exe
 echo "Diagnostic payload: $os/$arch"
 CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOARM=7 go build -trimpath -ldflags="-s -w" -o "installer/assets/payload/devcheck-$os-$name$ext" .
done
cd installer
name="devcheck-installer-$(go env GOOS)-$(go env GOARCH)"
ext=
[ "$(go env GOOS)" != windows ] || ext=.exe
if [ "${1:-}" = "--cli-only" ]; then
 CGO_ENABLED=0 go build -tags cli -trimpath -ldflags="-s -w" -o "$root/dist/$name-cli$ext" .
else
 # Optional local development sysroot (no root access required).
 if [ "$(go env GOOS)" = linux ] && [ "$(go env GOARCH)" = amd64 ] && [ -d "$root/.installer-build/sysroot/usr/include" ]; then
  sysroot="$root/.installer-build/sysroot"
  export CGO_CFLAGS="${CGO_CFLAGS:--I$sysroot/usr/include -I$sysroot/usr/include/x86_64-linux-gnu}"
  export CGO_LDFLAGS="${CGO_LDFLAGS:--L$sysroot/usr/lib/x86_64-linux-gnu}"
  export PKG_CONFIG_PATH="${PKG_CONFIG_PATH:-$sysroot/usr/lib/x86_64-linux-gnu/pkgconfig:$sysroot/usr/share/pkgconfig}"
 fi
 CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o "$root/dist/$name$ext" .
fi
