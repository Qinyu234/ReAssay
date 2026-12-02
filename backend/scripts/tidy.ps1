#Requires -Version 5.1
<#
.SYNOPSIS
    Verify go.mod/go.sum are tidy, and that no external dependency crept in.

.DESCRIPTION
    Two assertions:

      1. `go mod tidy` is a no-op (a diff means go.mod/go.sum were stale).
      2. The module has zero non-stdlib requirements. That second check is the
         point of this whole exercise: hlc and securepath are declared
         stdlib-only, so a stray `require` line is a design regression, not a
         formatting nit.

.EXAMPLE
    pwsh -File scripts/tidy.ps1
#>
[CmdletBinding()]
param()

. "$PSScriptRoot/common.ps1"

Push-Location (Get-BackendRoot)
try {
    Write-Step 'go mod tidy'
    $before = @{}
    foreach ($f in 'go.mod', 'go.sum') {
        if (Test-Path $f) { $before[$f] = (Get-FileHash $f -Algorithm SHA256).Hash }
    }

    & $script:GoBinary mod tidy 2>&1 | ForEach-Object { Write-Host "    $_" }
    if ($LASTEXITCODE -ne 0) { Write-Fail 'go mod tidy failed'; exit 1 }

    $drift = @()
    foreach ($f in 'go.mod', 'go.sum') {
        $after = if (Test-Path $f) { (Get-FileHash $f -Algorithm SHA256).Hash } else { $null }
        if ($before[$f] -ne $after) { $drift += $f }
    }
    if ($drift.Count -gt 0) {
        Write-Fail "tidy changed: $($drift -join ', ')"
        & $script:GoBinary mod tidy -diff 2>&1 | ForEach-Object { Write-Host "    $_" }
        exit 1
    }
    Write-Ok 'go.mod / go.sum unchanged by tidy'

    Write-Step 'Dependency check (stdlib only)'
    $mod = Get-Content go.mod -Raw
    # A `require (` block or a single-line `require x v1` both count.
    $requires = [regex]::Matches($mod, '(?m)^\s*(?:require\s+)?([a-z0-9.\-]+(?:\.[a-z]{2,})/[^\s]+)\s+v[0-9]')
    if ($requires.Count -gt 0) {
        $list = ($requires | ForEach-Object { $_.Groups[1].Value }) -join ', '
        Write-Fail "module has non-stdlib requirements: $list"
        exit 1
    }
    if (Test-Path go.sum) {
        $sumLines = @(Get-Content go.sum | Where-Object { $_.Trim() })
        if ($sumLines.Count -gt 0) {
            Write-Fail "go.sum is non-empty ($($sumLines.Count) lines) but no requirements are declared"
            exit 1
        }
    }
    Write-Ok 'zero external dependencies'

    if (Test-Path 'go.sum') {
        Write-Step 'Removing empty go.sum'
        Remove-Item go.sum -Force
        Write-Ok 'go.sum removed (nothing to sum)'
    }

    Write-Host "`nTidy gate passed." -ForegroundColor Green
}
finally {
    Pop-Location
}
