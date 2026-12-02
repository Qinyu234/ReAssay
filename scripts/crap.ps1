#Requires -Version 5.1
# Forwards to backend/scripts/crap.ps1 (module-local gate implementation).
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$target = Join-Path (Split-Path $here -Parent) 'backend/scripts/crap.ps1'
if (-not (Test-Path $target)) { throw "missing $target" }
& $target @args
exit $LASTEXITCODE