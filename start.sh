#!/bin/sh
# Launch the prebuilt GUI, or forward CLI arguments to the same executable.
set -eu
base=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
case "$(uname -s)" in
 Linux) os=linux ;;
 Darwin) os=darwin ;;
 *) printf '%s\n' 'Unsupported operating system / Неподдерживаемая ОС' >&2; exit 1 ;;
esac
case "$(uname -m)" in
 x86_64|amd64) arch=amd64 ;;
 i?86) arch=386 ;;
 aarch64|arm64) arch=arm64 ;;
 armv7*) arch=armv7 ;;
 *) printf '%s\n' 'Unsupported CPU architecture / Неподдерживаемая архитектура' >&2; exit 1 ;;
esac
exe="$base/installers/devcheck-installer-$os-$arch"
if [ ! -f "$exe" ]; then
 printf 'Installer not built for %s/%s / Нет сборки установщика для %s/%s\n' "$os" "$arch" "$os" "$arch" >&2
 printf '%s\n' 'See installers/README.md for available binaries.' >&2
 exit 1
fi
if [ ! -x "$exe" ]; then
 printf 'Executable permission required / Нужно разрешение на запуск: chmod +x "%s"\n' "$exe" >&2
 exit 1
fi
exec "$exe" "$@"
