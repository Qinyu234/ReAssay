# run_gates.ps1 — the orchestrator's gate chain (style.md §4/§7).
# Usage: run_gates.ps1 [-Fast] [-Full] [-FuzzLong] [-MutateLong] [-ReportDir <dir>]
#   -Fast        format + lint + unit/property (pre-commit / integration)
#   -Full        Fast + fuzz 30s/target + mutation + CRAP (CI / nightly)
#   -FuzzLong    Full with 10min fuzz per target (weekly sweep)
#   -MutateLong  Full mutation without per-package wall clock (45s min mutant
#               timeout, coef 25); default Full caps each security package at 35m
#               and uses 45s / coef 15 so the chain cannot hang indefinitely
param([switch]$Fast, [switch]$Full, [switch]$FuzzLong, [switch]$MutateLong, [string]$ReportDir = "")
#Requires -Version 7.0
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$root = Split-Path $PSScriptRoot -Parent
$backendScripts = Join-Path $root 'backend/scripts'
# Ensure go-installed tools (golangci-lint, gremlins) are on PATH for this session.
$goBin = Join-Path (go env GOPATH) 'bin'
if (Test-Path $goBin) { $env:Path = "$goBin;$env:Path" }
# On Windows the default GOCACHE under the user profile can deny Go fuzzing's
# cache writes; pin a writable per-workspace cache. No shell pipelines.
$env:GOCACHE = Join-Path $root '.tmp/opencode/go-build'
$null = New-Item -ItemType Directory -Force $env:GOCACHE
if (-not $Fast -and -not $Full -and -not $FuzzLong) { $Fast = $true }
if ($FuzzLong) { $Full = $true }
if ($Full) { $Fast = $true }
$script:failed = @()

function Gate($name, [scriptblock]$body) {
  Write-Host "== GATE: $name"
  $global:LASTEXITCODE = 0
  try {
    & $body
    $code = if ($null -eq $global:LASTEXITCODE) { 0 } else { [int]$global:LASTEXITCODE }
    if ($code -ne 0) {
      $script:failed += $name
      Write-Host "   FAILED ($name; exit $code)"
    } else {
      Write-Host "   ok ($name)"
    }
  } catch {
    $script:failed += $name
    Write-Host "   FAILED ($name; $($_.Exception.GetType().Name): $($_.Exception.Message))"
    Write-Host $_.ScriptStackTrace
  }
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

Gate "frozen-docs (core 6+3 lock)" {
  # Core 6+3 constitutional docs: no edits except CJK->English; SHA-256 locked in docs/FROZEN.lock.
  Push-Location $root
  go run ./test/lint
  $code = $LASTEXITCODE
  Pop-Location
  cmd /c "exit $code"
}

Gate "no-cjk" { & "$PSScriptRoot/check_no_cjk.ps1" }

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
  Gate "go test" { go test -p=1 -parallel=1 -count=1 ./... }
  if ($Full) {
    Gate "go vet" { go vet ./... }
    $fuzzTime = if ($FuzzLong) { '10m' } else { '30s' }
    Gate "fuzz $fuzzTime/target" {
      & "$backendScripts/fuzz.ps1" -FuzzTime $fuzzTime
    }
    # PowerShell 7.7 array-splatting mis-binds a multi-value `-Package` into
    # `-Workers`; hashtable splatting binds named parameters correctly. No shell pipelines.
    $mutateArgs = @{
      'Package' = @('./internal/securepath', './internal/hlc')
      'Workers' = 2
    }
    if ($MutateLong) {
      $mutateArgs['TimeoutMin'] = '120s'
      $mutateArgs['TimeoutCoefficient'] = 25
    } else {
      $mutateArgs['TimeoutMin'] = '45s'
      $mutateArgs['TimeoutCoefficient'] = 15
      $mutateArgs['WallClock'] = '35m'
    }
    Gate "mutation (hlc, securepath)" {
      & "$backendScripts/mutate.ps1" @mutateArgs
    }
    Gate "CRAP" { & "$backendScripts/crap.ps1" -Quiet }
  }
  Pop-Location
}

Gate "python contract suite (DDL)" {
  if (Test-Path "$root/tests/backend") {
    if (Get-Command uv -ErrorAction SilentlyContinue) {
      # Windows ships a broken `python` app-execution alias and no `pytest`;
      # `uv run --no-project --with pytest` resolves a real interpreter without
      # modifying any system install. No shell pipelines.
      uv run --no-project --with pytest python -m pytest "$root/tests/backend" -q
    } else {
      python -m pytest "$root/tests/backend" -q
    }
  }
}

if (Test-Path "$root/app/package.json") {
  Push-Location "$root/app"
  Gate "prettier" { npx prettier --check "src/**/*.{ts,tsx,css}" }
  Gate "eslint" { npx eslint src --max-warnings 0 }
  Gate "app typecheck" { npm run typecheck }
  Gate "app test" { npm test -- --run --forbid-only --no-file-parallelism --maxWorkers=1 }
  Gate "app e2e" { npx playwright test --forbid-only --retries=0 --workers=1 }
  Pop-Location
}

if (Test-Path "$root/tests/frontend/package.json") {
  Push-Location "$root/tests/frontend"
  Gate "vitest (tests/frontend)" { npm test -- --run }
  Pop-Location
}

if ($ReportDir) {
  $null = New-Item -ItemType Directory -Force $ReportDir
  $summary = "date: $(Get-Date -Format o)`nfailed: $($script:failed -join ', ')"
  Set-Content -Path "$ReportDir/summary.txt" -Value $summary
}
if ($script:failed.Count) { Write-Host "GATES RED: $($script:failed -join ', ')"; exit 1 }
Write-Host "ALL GATES GREEN"
