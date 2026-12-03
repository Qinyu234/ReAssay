# run_gates.ps1 — the orchestrator's gate chain (style.md §4/§7).
# Usage: run_gates.ps1 [-Fast] [-Full] [-FuzzLong] [-MutateLong] [-ReportDir <dir>]
#   -Fast        format + lint + unit/property (pre-commit / integration)
#   -Full        Fast + fuzz 30s/target + mutation + CRAP (CI / nightly)
#   -FuzzLong    Full with 10min fuzz per target (weekly sweep)
#   -MutateLong  Full mutation without per-package wall clock (45s min mutant
#               timeout, coef 25); default Full caps each security package at 35m
#               and uses 45s / coef 15 so the chain cannot hang indefinitely
param([switch]$Fast, [switch]$Full, [switch]$FuzzLong, [switch]$MutateLong, [string]$ReportDir = "")
$ErrorActionPreference = 'Continue'
$root = Split-Path $PSScriptRoot -Parent
$backendScripts = Join-Path $root 'backend/scripts'
# Ensure go-installed tools (golangci-lint, gremlins) are on PATH for this session.
$goBin = Join-Path (go env GOPATH) 'bin'
if (Test-Path $goBin) { $env:Path = "$goBin;$env:Path" }
if (-not $Fast -and -not $Full -and -not $FuzzLong) { $Fast = $true }
if ($FuzzLong) { $Full = $true }
if ($Full) { $Fast = $true }
$failed = @()

function Gate($name, [scriptblock]$body) {
  Write-Host "== GATE: $name"
  & $body
  if ($LASTEXITCODE -ne 0) { $script:failed += $name; Write-Host "   FAILED ($LASTEXITCODE)" } else { Write-Host "   ok" }
}

Gate "gofmt" {
  # List only — never `exit` inside a Gate body (that aborts the whole chain).
  Push-Location "$root/backend"
  $bad = @()
  foreach ($file in (Get-ChildItem -Recurse -Filter *.go)) {
    foreach ($line in (gofmt -l $file.FullName)) {
      if ($line) { $bad += $line }
    }
  }
  Pop-Location
  if ($bad) {
    foreach ($line in $bad) { Write-Host $line }
    cmd /c "exit 1"
  } else { cmd /c "exit 0" }
}
Gate "markers" { & "$PSScriptRoot/check_markers.ps1" }

if (Test-Path "$root/backend/go.mod") {
  Push-Location "$root/backend"
  Gate "golangci-lint" {
    if (Get-Command golangci-lint -ErrorAction SilentlyContinue) { golangci-lint run ./...; cmd /c "exit $LASTEXITCODE" }
    else { Write-Host "golangci-lint not installed (go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)"; cmd /c "exit 1" }
  }
  Gate "golangci-lint-strict (CC<=8 security pkgs)" {
    if (Get-Command golangci-lint -ErrorAction SilentlyContinue) {
      golangci-lint run --config .golangci.strict.yml ./internal/securepath/... ./internal/hlc/...
      cmd /c "exit $LASTEXITCODE"
    } else { cmd /c "exit 1" }
  }
  Gate "go test" { go test ./... }
  if ($Full) {
    Gate "go vet" { go vet ./... }
    $fuzzTime = if ($FuzzLong) { '10m' } else { '30s' }
    Gate "fuzz $fuzzTime/target" {
      & "$backendScripts/fuzz.ps1" -FuzzTime $fuzzTime
    }
    $mutateArgs = @(
      '-Package', './internal/securepath', './internal/hlc',
      '-Workers', '2'
    )
    if ($MutateLong) {
      $mutateArgs += @('-TimeoutMin', '120s', '-TimeoutCoefficient', '25')
    } else {
      $mutateArgs += @('-TimeoutMin', '45s', '-TimeoutCoefficient', '15', '-WallClock', '35m')
    }
    Gate "mutation (hlc, securepath)" {
      & "$backendScripts/mutate.ps1" @mutateArgs
    }
    Gate "CRAP" { & "$backendScripts/crap.ps1" -Quiet }
  }
  Pop-Location
}

Gate "python contract suite (DDL)" {
  if (Test-Path "$root/tests/backend") { python -m pytest "$root/tests/backend" -q }
}

if (Test-Path "$root/app/package.json") {
  Push-Location "$root/app"
  Gate "prettier" { npx prettier --check "src/**/*.{ts,tsx,css}" }
  Gate "eslint" { npx eslint src --max-warnings 0 }
  Gate "app typecheck" { npm run typecheck }
  Gate "app test" { npm test -- --run }
  Pop-Location
}

if (Test-Path "$root/tests/frontend/package.json") {
  Push-Location "$root/tests/frontend"
  Gate "vitest (tests/frontend)" { npm test -- --run }
  Pop-Location
}

if ($ReportDir) {
  $null = New-Item -ItemType Directory -Force $ReportDir
  $summary = "date: $(Get-Date -Format o)`nfailed: $($failed -join ', ')"
  Set-Content -Path "$ReportDir/summary.txt" -Value $summary
}
if ($failed.Count) { Write-Host "GATES RED: $($failed -join ', ')"; exit 1 }
Write-Host "ALL GATES GREEN"
