[CmdletBinding()]
param(
    [switch]$Race
)

$ErrorActionPreference = 'Continue'

$testRoot = (Resolve-Path $PSScriptRoot).Path
$repoRoot = (Resolve-Path (Join-Path $testRoot '..')).Path
$mirror = Join-Path $testRoot 'src'

& powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $testRoot 'sync.ps1')
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}

Set-Location -LiteralPath $mirror
if ($Race) {
    & go test -race -count=1 ./...
} else {
    & go test -count=1 ./...
}
exit $LASTEXITCODE
