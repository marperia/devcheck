param([switch]$Raw)
$base = Split-Path -Parent $MyInvocation.MyCommand.Path
$argsList = @()
if ($Raw) { $argsList += '-raw' }
& (Join-Path $base 'diagnostic.bat') @argsList
