$ErrorActionPreference = 'Stop'
if (Get-Command py -ErrorAction SilentlyContinue) {
    & py -3 (Join-Path $PSScriptRoot 'download-tools.py') @args
} else {
    & python (Join-Path $PSScriptRoot 'download-tools.py') @args
}
exit $LASTEXITCODE
