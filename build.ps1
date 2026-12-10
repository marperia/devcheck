$ErrorActionPreference = 'Stop'
if (Get-Command py -ErrorAction SilentlyContinue) {
    & py -3 (Join-Path $PSScriptRoot 'bundle.py') @args
} else {
    & python (Join-Path $PSScriptRoot 'bundle.py') @args
}
exit $LASTEXITCODE
