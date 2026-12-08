#Requires -Version 5.1
<#
.SYNOPSIS
    Run mutation testing with gremlins and enforce the kill-rate gate.

.DESCRIPTION
    Mutation testing answers the question coverage cannot: does the suite actually
    *detect* changes? Gremlins mutates the source (flipping comparators, dropping
    conditions, replacing returns) and reruns the tests for each mutant. A mutant
    that survives is either a gap in the suite or provably equivalent code.

    The gate, per docs/engineering/style.md §6:

      * security-boundary packages (securepath, hlc) target 100% kill;
      * everything else >= 80%.

    This script cannot decide equivalence, so it does not pretend to: it reports
    every survivor with its diff, writes a machine-readable report, and fails the
    build while any survivor is undischarged. Each survivor must then either get a
    new test or be recorded as provably equivalent in backend/MUTATION.md.

.PARAMETER Package
    Package directory to mutate. Default: both security-boundary packages.

.PARAMETER Workers
    Parallel mutation workers. Default 2.

    Not "one per CPU": gremlins runs a full `go test` per mutant, and each run
    recompiles the package on this host. With 4 workers those compiles starve
    each other and gremlins reports spurious TIMED OUT mutants that pass when
    re-run alone. Measured on this machine: 8 timeouts at 4 workers, 0 at 2 with
    the raised timeout coefficient below. That is the difference between a
    timeout meaning "the mutant does not terminate" and "the host was busy".

.PARAMETER TimeoutMin
    Floor under each mutant's timeout. Default 60s (gremlins' default is far
    lower and is what produces the spurious timeouts).

.PARAMETER Integration
    Run the whole test suite per mutant instead of only the mutated package.

.PARAMETER DryRun
    Analyse and list the mutants without running tests.

.PARAMETER WallClock
    Hard stop per package, as a Go duration (e.g. '30m'). Empty means no cap.
    `run_gates.ps1 -Full` passes a cap so nightly jobs cannot run unbounded;
    pass `-MutateLong` to lift it for deeper sweeps.

.EXAMPLE
    pwsh -File scripts/mutate.ps1
    pwsh -File scripts/mutate.ps1 -Package ./internal/securepath -Workers 8
    pwsh -File scripts/mutate.ps1 -WallClock 45m -TimeoutMin 120s
#>
[CmdletBinding()]
param(
    [string[]]$Package = @('./internal/securepath', './internal/hlc'),
    [int]$Workers = 2,
    [int]$TimeoutCoefficient = 20,
    [string]$TimeoutMin = '60s',
    [string]$WallClock = '',
    [switch]$Integration,
    [switch]$DryRun
)

. "$PSScriptRoot/common.ps1"

# Convert-GoDuration parses short Go duration strings (e.g. 45s, 30m, 2h).
function Convert-GoDuration {
    param([string]$Text)
    $t = $Text.Trim()
    if ($t -match '^(\d+)(ms|s|m|h)$') {
        $n = [int]$Matches[1]
        switch ($Matches[2]) {
            'ms' { return [TimeSpan]::FromMilliseconds($n) }
            's' { return [TimeSpan]::FromSeconds($n) }
            'm' { return [TimeSpan]::FromMinutes($n) }
            'h' { return [TimeSpan]::FromHours($n) }
        }
    }
    throw "unsupported duration '$Text' (use e.g. 45s, 30m)"
}

# Read-GremlinsReport summarises a gremlins JSON report.
function Read-GremlinsReport {
    param([string]$Path, [string]$Package)

    if (-not (Test-Path $Path)) { return $null }
    try {
        $report = Get-Content $Path -Raw | ConvertFrom-Json
    } catch {
        return $null
    }

    $mutants = @()
    if ($report.files) {
        foreach ($f in $report.files) {
            if (-not $f.mutations) { continue }
            foreach ($m in $f.mutations) {
                $mutants += [pscustomobject]@{
                    File   = $f.file_name
                    Line   = $m.line
                    Column = $m.column
                    Type   = $m.type
                    Status = $m.status
                }
            }
        }
    }
    if ($mutants.Count -eq 0) { return $null }

    $killed = @($mutants | Where-Object { $_.Status -eq 'KILLED' }).Count
    $lived = @($mutants | Where-Object { $_.Status -eq 'LIVED' }).Count
    $notCovered = @($mutants | Where-Object { $_.Status -eq 'NOT COVERED' }).Count
    $timedOut = @($mutants | Where-Object { $_.Status -eq 'TIMED OUT' }).Count

    $effective = $killed + $lived + $timedOut
    $efficacy = if ($effective -gt 0) { 100.0 * $killed / $effective } else { 0 }
    $coverage = if ($mutants.Count -gt 0) { 100.0 * $effective / $mutants.Count } else { 0 }

    $survivors = @($mutants |
        Where-Object { $_.Status -in @('LIVED', 'TIMED OUT') } |
        Select-Object -First 40 |
        ForEach-Object {
            [pscustomobject]@{
                File   = Split-Path -Leaf $_.File
                Line   = $_.Line
                Col    = $_.Column
                Type   = $_.Type
                Status = $_.Status
            }
        })

    return [pscustomobject]@{
        Package   = $Package
        Total     = $mutants.Count
        Killed    = $killed
        Lived     = $lived
        NotCov    = $notCovered
        TimedOut  = $timedOut
        Efficacy  = $efficacy
        Coverage  = $coverage
        Survivors = $survivors
    }
}

# PowerShell 5.1 does not split `-Package a,b` on the comma for [string[]]
# parameters bound with -File; split explicitly.
$Package = @(
    foreach ($p in $Package) {
        foreach ($piece in ("$p" -split ',')) {
            $t = $piece.Trim()
            if ($t) { $t }
        }
    }
)

Push-Location (Get-BackendRoot)
try {
    $gremlins = Get-Command gremlins -ErrorAction SilentlyContinue
    if (-not $gremlins) {
        # Look in the Go binary directory, which may not be on PATH.
        $candidate = Join-Path (& $script:GoBinary env GOPATH).Trim() 'bin\gremlins.exe'
        if (Test-Path $candidate) {
            $gremlins = Get-Item $candidate
        } else {
            Write-Fail 'gremlins is not installed.'
            Write-Host '  Install it with:' -ForegroundColor Yellow
            Write-Host "    go install github.com/go-gremlins/gremlins/cmd/gremlins@latest" -ForegroundColor Yellow
            Write-Host '  (GOPROXY must be reachable; this host needs https://goproxy.cn,direct)' -ForegroundColor Yellow
            exit 1
        }
    }
    $gremlinsExe = if ($gremlins.Source) { $gremlins.Source } else { $gremlins.FullName }

    $reportDir = Join-Path (Get-Location) 'reports'
    New-Item -ItemType Directory -Path $reportDir -Force | Out-Null

    $allResults = @()
    $gateFailed = $false

    foreach ($pkg in $Package) {
        $leaf = Split-Path -Leaf $pkg
        Write-Step "Mutation testing $pkg"

        $jsonOut = Join-Path $reportDir "gremlins-$leaf.json"
        # NOTE: never name this $args -- that is an automatic PowerShell variable.
        $gremlinsArgs = @(
            'unleash', $pkg,
            '--workers', "$Workers",
            '--timeout-coefficient', "$TimeoutCoefficient",
            '--timeout-min', $TimeoutMin,
            '--threshold-efficacy', '0',
            '--output', $jsonOut
        )
        if ($Integration) { $gremlinsArgs += '--integration' }
        if ($DryRun) { $gremlinsArgs += '--dry-run' }

        $deadline = $null
        if ($WallClock) {
            $deadline = (Get-Date).Add((Convert-GoDuration $WallClock))
            Write-Host "    wall clock cap: $WallClock (per package)" -ForegroundColor Gray
        }

        $logOut = Join-Path $env:TEMP "gremlins-$leaf-$PID.stdout"
        $logErr = Join-Path $env:TEMP "gremlins-$leaf-$PID.stderr"
        $proc = Start-Process -FilePath $gremlinsExe -ArgumentList $gremlinsArgs `
            -WorkingDirectory (Get-Location) -NoNewWindow -PassThru `
            -RedirectStandardOutput $logOut -RedirectStandardError $logErr
        $timedOut = $false
        while (-not $proc.HasExited) {
            if ($deadline -and (Get-Date) -ge $deadline) {
                try { $proc.Kill() } catch { }
                Wait-Process -Id $proc.Id -ErrorAction SilentlyContinue
                $timedOut = $true
                break
            }
            Start-Sleep -Milliseconds 500
        }
        if ($timedOut) {
            Write-Fail "${leaf}: wall-clock cap '$WallClock' exceeded before gremlins finished"
            $gateFailed = $true
            Remove-Item $logOut, $logErr -ErrorAction SilentlyContinue
            continue
        }

        $exit = $proc.ExitCode
        @($logOut, $logErr) | ForEach-Object {
            if (Test-Path $_) {
                Get-Content $_ -ErrorAction SilentlyContinue | ForEach-Object { Write-Host "    $_" }
            }
        }
        Remove-Item $logOut, $logErr -ErrorAction SilentlyContinue

        if ($DryRun) {
            if ($exit -eq 0) {
                Write-Ok "${leaf}: dry-run completed (gremlins analysis only)"
            } else {
                Write-Fail "${leaf}: dry-run failed (exit $exit)"
                $gateFailed = $true
            }
            continue
        }

        # Gremlins exits non-zero when a threshold trips, which is not a script
        # error. Parse the JSON to get the real numbers.
        $score = Read-GremlinsReport -Path $jsonOut -Package $leaf
        if ($score -eq $null) {
            Write-Warn2 "${leaf}: no machine-readable report produced (exit $exit)"
            $gateFailed = $true
            continue
        }

        $allResults += $score
        Write-Host ("    killed={0} lived={1} efficacy={2:N2}% coverage={3:N2}%" -f `
            $score.Killed, $score.Lived, $score.Efficacy, $score.Coverage) -ForegroundColor Gray

        if ($score.Lived -gt 0) {
            Write-Fail "${leaf} has $($score.Lived) surviving mutant(s)"
            $score.Survivors | Select-Object -First 8 | ForEach-Object {
                Write-Host ("        {0}:{1} {2} ({3})" -f $_.File, $_.Line, $_.Type, $_.Status) -ForegroundColor Yellow
            }
            $gateFailed = $true
        } else {
            Write-Ok "${leaf}: 100% of covered mutants killed"
        }
    }

    # -----------------------------------------------------------------------
    # Summary
    # -----------------------------------------------------------------------
    Write-Step 'Mutation summary'
    $allResults | Format-Table -AutoSize | Out-String | ForEach-Object { Write-Host $_ }

    if ($gateFailed) {
        Write-Host 'Mutation gate FAILED.' -ForegroundColor Red
        Write-Host 'For each survivor: either add a test that kills it, or record it in' -ForegroundColor Red
        Write-Host 'backend/MUTATION.md as provably equivalent with the reasoning.' -ForegroundColor Red
        exit 1
    }
    Write-Host 'Mutation gate passed: no surviving mutants.' -ForegroundColor Green
}
finally {
    Pop-Location
}
