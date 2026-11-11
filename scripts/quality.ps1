# Quality gate: unit+fuzz tests, coverage, CRAP, directed mutation kill.
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

Write-Host "== fmt =="
cargo fmt --all -- --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "== test (incl. fuzz_* ) =="
cargo test --workspace -- --nocapture
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "== coverage (llvm-cov) =="
cargo llvm-cov -p reassay --lib --summary-only --fail-under-lines 85
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
cargo llvm-cov -p reassay --lib --json --output-path cover.json --summary-only
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "== CRAP =="
& "$PSScriptRoot\crap.ps1" -RiskLimit 25 -JsonPath (Join-Path $root "cover.json")
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "== mutation kill =="
& "$PSScriptRoot\mutate.ps1"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "QUALITY_OK"
exit 0
