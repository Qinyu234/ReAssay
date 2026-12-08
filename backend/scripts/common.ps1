# scripts/common.ps1
#
# Shared helpers for the ReAssay backend pipeline scripts. Dot-source this from
# the other scripts:
#
#   . "$PSScriptRoot/common.ps1"
#
# It resolves the Go toolchain (this host installs Go outside PATH), pins the
# module proxy that actually works here, and defines the small amount of output
# formatting the other scripts share.

$ErrorActionPreference = 'Stop'

# ---------------------------------------------------------------------------
# Toolchain discovery
# ---------------------------------------------------------------------------
#
# The host has no Go on PATH by default; ReAssay's toolchain lives in
# D:\Dev_Tools\go1.27.4. We look for `go` on PATH first so CI and Unix hosts use
# their own toolchain, then fall back to the pinned local install, then to any
# standard install location. RESEASSAY_GO overrides everything.

function Resolve-GoBinary {
    if ($env:RESEASSAY_GO) {
        if (-not (Test-Path $env:RESEASSAY_GO)) {
            throw "RESEASSAY_GO is set to '$env:RESEASSAY_GO' but that file does not exist."
        }
        return $env:RESEASSAY_GO
    }

    $onPath = Get-Command go -ErrorAction SilentlyContinue
    if ($onPath) { return $onPath.Source }

    $candidates = @(
        'D:\Dev_Tools\go1.27.4\go\bin\go.exe',
        "$env:ProgramFiles\Go\bin\go.exe",
        "$env:LOCALAPPDATA\Programs\Go\bin\go.exe",
        'C:\Go\bin\go.exe'
    )
    foreach ($c in $candidates) {
        if (Test-Path $c) { return $c }
    }
    throw "No Go toolchain found. Install Go >= 1.25 or set RESEASSAY_GO to go.exe."
}

$script:GoBinary = Resolve-GoBinary
$script:GoRoot = Split-Path -Parent (Split-Path -Parent $script:GoBinary)

# Put the toolchain (and therefore `gofmt`, and $GOROOT\bin) on PATH for child
# processes such as the fuzz worker binaries.
$env:GOROOT = $script:GoRoot
$env:PATH = (Join-Path $script:GoRoot 'bin') + [IO.Path]::PathSeparator + $env:PATH

# `go install`ed gate tooling (golangci-lint, gremlins) lands in GOPATH\bin,
# which is not necessarily on PATH. Append it (PS 5.1-compatible) so the lint
# and mutation gates can discover their tools without a separate install step.
$goPath = (& $script:GoBinary env GOPATH)
if ($goPath) {
    $goPathBin = Join-Path $goPath.Trim() 'bin'
    if (Test-Path $goPathBin) {
        $env:PATH = $env:PATH + [IO.Path]::PathSeparator + $goPathBin
    }
}

# ---------------------------------------------------------------------------
# Module proxy
# ---------------------------------------------------------------------------
#
# proxy.golang.org is unreachable from this network (dial timeout), so the
# pinned mirror is used when the caller has not chosen one. Both packages in
# this module are stdlib-only, so this only matters for `go install`ing the
# mutation tool.

if (-not $env:GOPROXY) { $env:GOPROXY = 'https://goproxy.cn,direct' }
if (-not $env:GOSUMDB) { $env:GOSUMDB = 'sum.golang.google.cn' }

# ---------------------------------------------------------------------------
# Output helpers
# ---------------------------------------------------------------------------

function Write-Step { param([string]$Message) Write-Host "`n==> $Message" -ForegroundColor Cyan }
function Write-Ok   { param([string]$Message) Write-Host "    OK  $Message" -ForegroundColor Green }
function Write-Warn2{ param([string]$Message) Write-Host "    WARN $Message" -ForegroundColor Yellow }
function Write-Fail { param([string]$Message) Write-Host "    FAIL $Message" -ForegroundColor Red }

function Invoke-Go {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Arguments)
    & $script:GoBinary @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "go $($Arguments -join ' ') failed with exit code $LASTEXITCODE"
    }
}

function Get-BackendRoot {
    # scripts/ lives directly under backend/.
    return (Split-Path -Parent $PSScriptRoot)
}

# Package directories that participate in the quality gates, relative to
# backend/. Kept in one place so test/fuzz/mutate cannot disagree about which
# packages are in scope.
$script:GatePackages = @(
    'internal/hlc',
    'internal/securepath'
)
