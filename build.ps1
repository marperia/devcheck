$ErrorActionPreference = 'Stop'
$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    'ARM64' { 'arm64' }
    'x86' { '386' }
    default { 'amd64' }
}
if ($env:PROCESSOR_ARCHITEW6432 -eq 'AMD64') { $arch = 'amd64' }
if ($env:PROCESSOR_ARCHITEW6432 -eq 'ARM64') { $arch = 'arm64' }
$exe = Join-Path $PSScriptRoot "dist/devcheck-installer-windows-$arch.exe"
if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) {
    $exe = Join-Path $PSScriptRoot "dist/devcheck-installer-windows-$arch-cli.exe"
}
if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) {
    throw 'Build or obtain the Go installer for Windows first.'
}
& $exe @args
exit $LASTEXITCODE
