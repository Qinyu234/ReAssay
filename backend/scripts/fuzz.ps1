#Requires -Version 5.1
<#
.SYNOPSIS
    Run every Fuzz* target in the backend module for a fixed time.

.DESCRIPTION
    Discovers fuzz targets by parsing the test files for `func Fuzz...(*testing.F)`,
    then runs `go test -run '^$' -fuzz '^<name>$' -fuzztime <dur>` once per
    target in its own package. Running them one at a time matters: a single
    `go test` invocation can only fuzz one target, and serialising them keeps
    the failure output attributable.

    Each target writes new crashers into <pkg>/testdata/fuzz/<Target>/ (Go's own
    layout). The script fails loudly if any crasher appears -- a crasher that
    lands in testdata and is not investigated is worse than no fuzzing, because
    it silently becomes a permanent unit-test seed.

.PARAMETER FuzzTime
    Per-target fuzz duration, as a Go duration string. Default 30s.

.PARAMETER Target
    Restrict to targets whose name matches this wildcard. Default '*'.

.PARAMETER KeepGoing
    Continue after the first failing target. Default is to stop at the first
    finding.

.EXAMPLE
    pwsh -File scripts/fuzz.ps1
    pwsh -File scripts/fuzz.ps1 -FuzzTime 5m -Target 'FuzzRecv'
    pwsh -File scripts/fuzz.ps1 -FuzzTime 30s -KeepGoing
#>
[CmdletBinding()]
param(
    [string]$FuzzTime = '30s',
    [string]$Target = '*',
    [switch]$KeepGoing
)

. "$PSScriptRoot/common.ps1"

# Get-CorpusInventory maps each target name to the file names already present under
# <pkg>/testdata/fuzz/<Target>/. These are committed regression seeds, not findings.
#
# Declared before the script body because PowerShell resolves function calls at
# invocation time, and a definition after the call site is not yet in scope when
# the body executes top-to-bottom.
function Get-CorpusInventory {
    param([object[]]$Targets)
    $inventory = @{}
    foreach ($t in $Targets) {
        $dir = Join-Path (Join-Path $t.Package 'testdata/fuzz') $t.Name
        if (Test-Path $dir) {
            $inventory[$t.Name] = @(Get-ChildItem $dir -File -ErrorAction SilentlyContinue |
                Select-Object -ExpandProperty Name)
        } else {
            $inventory[$t.Name] = @()
        }
    }
    return $inventory
}

Push-Location (Get-BackendRoot)
try {
    # -----------------------------------------------------------------------
    # Discover fuzz targets
    # -----------------------------------------------------------------------
    $targets = @()
    foreach ($pkg in $script:GatePackages) {
        if (-not (Test-Path $pkg)) { continue }
        Get-ChildItem -Path $pkg -Filter '*_test.go' -File | ForEach-Object {
            $file = $_
            $hits = Select-String -Path $file.FullName -Pattern '^func (Fuzz\w+)\(f \*testing\.F\)' -AllMatches
            foreach ($m in $hits) {
                $targets += [pscustomobject]@{
                    Name    = $m.Matches[0].Groups[1].Value
                    Package = $pkg
                    File    = $file.Name
                }
            }
        }
    }

    if ($targets.Count -eq 0) {
        Write-Fail 'no fuzz targets found -- did the Fuzz* functions get renamed?'
        exit 1
    }

    $targets = @($targets | Where-Object { $_.Name -like $Target })
    if ($targets.Count -eq 0) {
        Write-Fail "no fuzz targets matched '$Target'"
        exit 1
    }

    Write-Step "Fuzz targets ($($targets.Count)), $FuzzTime each"
    $targets | ForEach-Object { Write-Host ("    {0,-24} {1}\{2}" -f $_.Name, $_.Package, $_.File) }

    # -----------------------------------------------------------------------
    # Corpus inventory
    # -----------------------------------------------------------------------
    # Crash files under testdata/fuzz/<Target>/ have two roles that must not be
    # conflated:
    #
    #   * a COMMITTED seed is a regression test for a bug already fixed. It lives
    #     in the repository on purpose and `go test` replays it every run.
    #   * a NEW crasher is a finding from this campaign and must be investigated.
    #
    # So we snapshot the corpus before the campaign and compare afterwards. A
    # pre-existing file is never a finding; a file that appears during the run is
    # always one.
    $corpusBefore = Get-CorpusInventory -Targets $targets
    Write-Host ("    corpus: {0} committed seed(s) across {1} target(s)" -f `
        $corpusBefore.Count, ($corpusBefore.Values | Where-Object { $_.Count -gt 0 }).Count)

    # -----------------------------------------------------------------------
    # Run
    # -----------------------------------------------------------------------
    $results = @()
    $failures = 0
    $index = 0

    foreach ($t in $targets) {
        $index++
        Write-Step "[$index/$($targets.Count)] $($t.Name) ($($t.Package)) for $FuzzTime"

        $started = Get-Date
        $output = & $script:GoBinary test "./$($t.Package)/" `
            -run '^$' `
            -fuzz "^$($t.Name)$" `
            -fuzztime $FuzzTime 2>&1
        $exit = $LASTEXITCODE
        $elapsed = (Get-Date) - $started

        $output | ForEach-Object { Write-Host "    $_" }

        # Pull the exec count out of Go's fuzz summary line, e.g.
        #   fuzz: elapsed: 30s, execs: 812344 (27078/sec), new interesting: 12 (total: 45)
        $execs = $null
        $summary = ($output | Select-String -Pattern 'execs:\s*(\d+)' -AllMatches |
                    Select-Object -Last 1)
        if ($summary) { $execs = $summary.Matches[0].Groups[1].Value }

        # Only files that appeared during this run are findings.
        $crasherDir = Join-Path (Join-Path $t.Package 'testdata/fuzz') $t.Name
        $now = @()
        if (Test-Path $crasherDir) {
            $now = @(Get-ChildItem $crasherDir -File -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Name)
        }
        $known = @()
        if ($corpusBefore.ContainsKey($t.Name)) { $known = $corpusBefore[$t.Name] }
        $newCrashers = @($now | Where-Object { $known -notcontains $_ })

        $ok = ($exit -eq 0) -and ($newCrashers.Count -eq 0)
        if ($ok) {
            $execNote = if ($execs) { ", $execs execs" } else { '' }
            $seedNote = if ($now.Count -gt 0) { ", $($now.Count) regression seed(s)" } else { '' }
            Write-Ok ("{0}: no new findings ({1:N1}s{2}{3})" -f $t.Name, $elapsed.TotalSeconds, $execNote, $seedNote)
        } else {
            $failures++
            Write-Fail ("{0}: exit {1}, {2} NEW crasher file(s)" -f $t.Name, $exit, $newCrashers.Count)
            foreach ($c in $newCrashers) { Write-Host "        $crasherDir\$c" }
            $results += [pscustomobject]@{
                Target   = $t.Name
                Package  = $t.Package
                Seconds  = [math]::Round($elapsed.TotalSeconds, 1)
                Execs    = $execs
                Seeds    = $now.Count
                New      = $newCrashers.Count
                Status   = 'FAIL'
            }
            if (-not $KeepGoing) {
                Write-Host "`nStopping at first finding (pass -KeepGoing to continue)." -ForegroundColor Red
                break
            }
            continue
        }

        $results += [pscustomobject]@{
            Target   = $t.Name
            Package  = $t.Package
            Seconds  = [math]::Round($elapsed.TotalSeconds, 1)
            Execs    = $execs
            Seeds    = $now.Count
            New      = 0
            Status   = 'PASS'
        }
    }

    # -----------------------------------------------------------------------
    # Summary
    # -----------------------------------------------------------------------
    Write-Step 'Fuzz summary'
    $results | Format-Table -AutoSize | Out-String | ForEach-Object { Write-Host $_ }

    if ($failures -gt 0) {
        Write-Host "Fuzzing FAILED: $failures target(s) produced NEW findings." -ForegroundColor Red
        Write-Host 'For each new crasher: reproduce with go test, fix the bug, then KEEP the' -ForegroundColor Red
        Write-Host 'crasher as a regression seed and add a named test that explains it.' -ForegroundColor Red
        exit 1
    }
    Write-Host 'All fuzz targets clean: no new findings.' -ForegroundColor Green
}
finally {
    Pop-Location
}
