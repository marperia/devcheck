#!/bin/sh
# Developer convenience: put diagnostic binaries and launchers into dist/diagnostics.
set -eu
cd "$(dirname "$0")/.."
sh scripts/build-payload.sh
mkdir -p dist/diagnostics/bin
cp installer/assets/payload/devcheck-* dist/diagnostics/bin/
cp installer/assets/diagnostic.sh installer/assets/diagnostic.bat installer/assets/diagnostic.ps1 installer/assets/android.sh installer/assets/android.bat dist/diagnostics/
chmod +x dist/diagnostics/diagnostic.sh dist/diagnostics/android.sh
echo "Local diagnostics: dist/diagnostics/"
