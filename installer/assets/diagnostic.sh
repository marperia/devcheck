#!/bin/sh
# POSIX shell fallback; no installation and no automatic privilege elevation.
base=$(CDPATH= cd -- "$(dirname "$0")" && pwd) || exit 1
arch=$(uname -m 2>/dev/null)
case "$arch" in x86_64|amd64) arch=amd64;; i?86) arch=386;; aarch64|arm64) arch=arm64;; armv7*) arch=armv7;; esac
exe="$base/bin/devcheck-linux-$arch"
# If USB is mounted noexec, the fallback still runs via sh.
if [ -x "$exe" ] && "$exe" -out "$base/reports" "$@"; then exit 0; fi
case " $* " in *' -android '*) printf "%s\n" "ADB mode requires the compatible devcheck binary." >&2; exit 1;; esac
mkdir -p "$base/reports" || exit 1
stamp=$(date +%Y%m%d-%H%M%S 2>/dev/null || echo unknown)
dir="$base/reports/linux-$stamp-$$"; mkdir "$dir" || exit 1
umask 077
check() { printf '\n=== %s ===\n' "$*"; if command -v "$1" >/dev/null 2>&1; then "$@"; printf '[exit=%s]\n' "$?"; else printf '[unavailable]\n'; fi; }
{ for f in /etc/os-release /proc/cpuinfo /proc/meminfo /proc/partitions /proc/uptime /proc/net/dev /sys/class/dmi/id/board_name /sys/class/thermal/thermal_zone*/temp; do if [ -r "$f" ]; then check cat "$f"; else printf '\n%s [unavailable]\n' "$f"; fi; done; check uname -a; check id; check lsblk; check df -h; check lspci -nn; check lsusb; check ip -br link; check sensors; check smartctl --scan-open; case " $* " in *' -raw '*) check dmesg; check journalctl -p warning -n 100 --no-pager;; esac; } > "$dir/report.txt" 2>&1
printf '%s\n' "$dir"
