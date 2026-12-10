#!/bin/sh
# Build the GUI for a specified desktop platform. The installer embeds all
# seven diagnostic executables regardless of the preparation computer's OS.
set -eu
cd "$(dirname "$0")/.."
root=$(pwd)
hostos=$(go env GOHOSTOS)
hostarch=$(go env GOHOSTARCH)
[ "$hostarch" != arm ] || hostarch=armv7
target="$hostos-$hostarch"
cli=0
reuse=0
while [ "$#" -gt 0 ]; do
 case "$1" in
  --target) [ "$#" -ge 2 ] || exit 2; target="$2"; shift ;;
  --cli-only) cli=1 ;;
  --reuse-payload) reuse=1 ;;
  --help) echo "Usage: scripts/build-installer.sh [--target OS-ARCH] [--cli-only] [--reuse-payload]"; exit 0 ;;
  *) echo "Unknown option: $1" >&2; exit 2 ;;
 esac
 shift
done
case "$target" in
 linux-amd64|linux-386|linux-arm64|linux-armv7|windows-amd64|windows-386|windows-arm64|darwin-amd64|darwin-arm64) ;;
 *) echo "Unsupported installer target: $target" >&2; exit 2 ;;
esac
os=${target%-*}
arch=${target##*-}
[ "$arch" != armv7 ] || arch=arm
ext=
[ "$os" != windows ] || ext=.exe
name="devcheck-installer-$target$ext"
if [ "$reuse" = 0 ]; then
 sh scripts/build-payload.sh
else
 for payload in linux-386 linux-amd64 linux-arm64 linux-armv7 windows-386.exe windows-amd64.exe windows-arm64.exe; do
  [ -s "installer/assets/payload/devcheck-$payload" ] || { echo "Missing payload: $payload" >&2; exit 1; }
 done
fi
cd installer
if [ "$cli" = 1 ]; then
 mkdir -p "$root/dist/cli"
 output="$root/dist/cli/$name"
 CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOARM=7 go build -tags cli -buildvcs=false -trimpath -ldflags="-s -w" -o "$output.tmp" .
else
 mkdir -p "$root/installers"
 output="$root/installers/$name"
 if [ "$hostos-$hostarch" != "$target" ] && [ -z "${CC:-}" ]; then
  case "$target" in
   windows-amd64) prefix=x86_64-w64-mingw32 ;;
   windows-386) prefix=i686-w64-mingw32 ;;
   windows-arm64) prefix=aarch64-w64-mingw32 ;;
   linux-arm64) prefix=aarch64-linux-gnu ;;
   linux-armv7) prefix=arm-linux-gnueabihf ;;
   linux-386) prefix=i686-linux-gnu ;;
   *) echo "Set CC to a compatible C cross-compiler and provide the target SDK." >&2; exit 1 ;;
  esac
  mingw="$root/.installer-build/mingw/root/usr/bin"
  cross="$root/.installer-build/linux-cross"
  llvm="$root/.installer-build/llvm-mingw/llvm-mingw-20261202-ucrt-ubuntu-22.04-x86_64/bin"
  if [ "$target" = windows-arm64 ] && [ -x "$llvm/$prefix-clang" ]; then
   export PATH="$llvm:$PATH"
   export CC="$llvm/$prefix-clang"
  elif [ "$os" = linux ] && [ -x "$cross/toolchain/root/usr/bin/$prefix-gcc" ]; then
   case "$target" in
    linux-arm64) debarch=arm64; multiarch=aarch64-linux-gnu ;;
    linux-armv7) debarch=armhf; multiarch=arm-linux-gnueabihf ;;
    linux-386) debarch=i386; multiarch=i386-linux-gnu ;;
    *) exit 1 ;;
   esac
   sysroot="$cross/$debarch/root"
   libdir="$sysroot/usr/lib/$multiarch"
   export LD_LIBRARY_PATH="$cross/toolchain/root/usr/lib/x86_64-linux-gnu${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
   export CC="$cross/toolchain/root/usr/bin/$prefix-gcc --sysroot=$cross/toolchain/root"
   export CGO_CFLAGS="${CGO_CFLAGS:--O0 -g0} -I$sysroot/usr/include -I$sysroot/usr/include/$multiarch"
   export CGO_LDFLAGS="${CGO_LDFLAGS:-} -L$libdir -Wl,-rpath-link,$libdir"
   export PKG_CONFIG_PATH=
   export PKG_CONFIG_LIBDIR="$libdir/pkgconfig:$sysroot/usr/share/pkgconfig"
   export PKG_CONFIG_SYSROOT_DIR="$sysroot"
  elif [ -x "$mingw/$prefix-gcc-posix" ]; then
   export PATH="$mingw:$PATH"
   export CC="$mingw/$prefix-gcc-posix"
  elif command -v "$prefix-gcc" >/dev/null 2>&1; then
   export CC="$prefix-gcc"
  elif command -v "$prefix-clang" >/dev/null 2>&1; then
   export CC="$prefix-clang"
  else
   echo "Missing cross-compiler for $target; set CC." >&2
   exit 1
  fi
 fi
 if [ "$target" = linux-amd64 ] && [ "$hostos-$hostarch" = "$target" ] && [ -d "$root/.installer-build/sysroot/usr/include" ]; then
  sysroot="$root/.installer-build/sysroot"
  export CGO_CFLAGS="${CGO_CFLAGS:--I$sysroot/usr/include -I$sysroot/usr/include/x86_64-linux-gnu}"
  export CGO_LDFLAGS="${CGO_LDFLAGS:--L$sysroot/usr/lib/x86_64-linux-gnu}"
  export PKG_CONFIG_PATH="${PKG_CONFIG_PATH:-$sysroot/usr/lib/x86_64-linux-gnu/pkgconfig:$sysroot/usr/share/pkgconfig}"
 fi
 if [ "$hostos-$hostarch" != "$target" ]; then
  export CGO_CFLAGS="${CGO_CFLAGS:--O0 -g0}"
  export CGO_LDFLAGS="${CGO_LDFLAGS:--O0 -g0}"
 fi
 ldflags="-s -w"
 [ "$os" != windows ] || ldflags="$ldflags -extldflags=-static"
 CGO_ENABLED=1 GOOS="$os" GOARCH="$arch" GOARM=7 go build -buildvcs=false -trimpath -ldflags="$ldflags" -o "$output.tmp" .
fi
mv "$output.tmp" "$output"
echo "Built $output"
