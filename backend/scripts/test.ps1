#Requires -Version 5.1
<#
.SYNOPSIS
    Run the ReAssay backend test gate: gofmt check, go vet, go test.

.DESCRIPTION
    Three checks, in order, all of which must pass:

      1. gofmt -l must be empty (formatting is not a review comment).
      2. go vet ./... must be clean.
      3. go test ./... must be green, with -race where the host supports it.

    Race detection needs cgo and a C compiler on Windows; this host has no gcc,
    so the script detects that, skips -race, and says so rather than silently
    weakening the gate.

.PARAMETER Cover
    Also write a coverage profile per package and print the percentages.

.PARAMETER Detail
    Pass -v to go test (verbose test output).

.PARAMETER Packages
    Package pattern(s) for vet and test. Defaults to './...' (the whole module,
    which is what CI should use).

    Pass an explicit list to gate only the packages you own, e.g. while another
    branch is mid-write elsewhere in the same module:

        pwsh -File scripts/test.ps1 -Packages ./internal/hlc/,./internal/securepath/

.EXAMPLE
    pwsh -File scripts/test.ps1
    pwsh -File scripts/test.ps1 -Cover -Detail
    pwsh -File scripts/test.ps1 -Packages ./internal/hlc/,./internal/securepath/
#>
[CmdletBinding()]
param(
    [switch]$Cover,
    [switch]$Detail,
    [string[]]$Packages = @('./...')
)

. "$PSScriptRoot/common.ps1"

# PowerShell 5.1 does not split `-Packages a,b` on the comma for [string[]]
# parameters bound with -File; split explicitly so `a,b` and `a b` both work.
$Packages = @(
    foreach ($p in $Packages) {
        foreach ($piece in ("$p" -split ',')) {
            $t = $piece.Trim()
            if ($t) { $t }
        }
    }
)

Push-Location (Get-BackendRoot)
try {
    $failed = $false

    Write-Step 'Formatting (gofmt)'
    # gofmt ships beside go; -l lists files whose formatting differs.
    $gofmt = Join-Path (Split-Path -Parent $script:GoBinary) 'gofmt.exe'
    if (-not (Test-Path $gofmt)) { $gofmt = 'gofmt' }
    $bad = @(& $gofmt -l . 2>&1 | Where-Object { $_ -and $_ -notmatch '^\s*$' })
    if ($bad.Count -gt 0) {
        Write-Fail "unformatted files:`n      $($bad -join "`n      ")"
        $failed = $true
    } else {
        Write-Ok 'all files formatted'
    }

    Write-Step "Vet ($($Packages -join ', '))"
    & $script:GoBinary vet @Packages 2>&1 | ForEach-Object { Write-Host "    $_" }
    if ($LASTEXITCODE -ne 0) { Write-Fail 'go vet reported problems'; $failed = $true }
    else { Write-Ok 'go vet clean' }

    # Race detector availability. `go test -race` on windows/amd64 requires cgo
    # and gcc on PATH.
    $raceArgs = @()
    $hasGcc = [bool](Get-Command gcc -ErrorAction SilentlyContinue) -or
              [bool](Get-Command clang -ErrorAction SilentlyContinue)
    $cgoEnabled = (& $script:GoBinary env CGO_ENABLED).Trim()
    if ($hasGcc -and $cgoEnabled -eq '1') {
        $raceArgs = @('-race')
        Write-Ok 'race detector enabled'
    } else {
        Write-Warn2 'race detector unavailable (no C compiler or CGO_ENABLED=0); running without -race'
    }

    Write-Step "Tests ($($Packages -join ', '))"
    $testArgs = @('test', '-p=1', '-parallel=1', '-count=1') + $raceArgs
    if ($Detail) { $testArgs += '-v' }
    if ($Cover) {
        $testArgs += @('-coverpkg=./internal/...', '-coverprofile=coverage.out', '-covermode=atomic')
    }
    $testArgs += $Packages

    & $script:GoBinary @testArgs 2>&1 | ForEach-Object { Write-Host $_ }
    if ($LASTEXITCODE -ne 0) {
        Write-Fail 'go test failed'
        $failed = $true
    } else {
        Write-Ok 'go test green'
    }

    if ($Cover -and (Test-Path 'coverage.out')) {
        Write-Step 'Coverage by package'
        & $script:GoBinary tool cover -func=coverage.out 2>&1 |
            Select-String -Pattern 'total:' |
            ForEach-Object { Write-Host "    $_" }
    }

    if ($failed) {
        Write-Host "`nTest gate FAILED" -ForegroundColor Red
        exit 1
    }
    Write-Host "`nTest gate passed" -ForegroundColor Green
}
finally {
    Pop-Location
}
