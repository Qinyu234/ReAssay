# run_tlc.ps1 -- model-check every spec in spec/ui with TLC.
#
# Usage:
#   .\run_tlc.ps1                 # all specs, all configs, summary table
#   .\run_tlc.ps1 -Spec StreamBuffer
#   .\run_tlc.ps1 -Config StreamBuffer_Eager
#   .\run_tlc.ps1 -Java  C:\path\to\java.exe
#
# Exit code: 0 if every config produced its EXPECTED outcome, 1 otherwise.
# "Expected" is declared per config in $Expected below, so a spec that starts
# passing when it should fail (or vice versa) is a build break, not a shrug.
#
# This script never prints a result it did not observe: it parses TLC's own
# stdout for "Model checking completed" / "Invariant X is violated" and
# reports exactly that. If TLC cannot run at all, it says so and exits 1.

[CmdletBinding()]
param(
    [string]$Spec,
    [string]$Config,
    [string]$Java,
    [string]$Jar,
    [switch]$KeepTraces
)

$ErrorActionPreference = 'Stop'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
Push-Location $here
try {

# ---------------------------------------------------------------------------
# Locate the toolchain. Java is frequently installed but NOT on PATH on
# Windows, so PATH alone is not enough; the same is true of the TLA+ jar,
# which this repo keeps under spec/tools/.
# ---------------------------------------------------------------------------
function Find-Java {
    param([string]$Explicit)
    if ($Explicit) {
        if (Test-Path $Explicit) { return (Resolve-Path $Explicit).Path }
        throw "Java not found at '$Explicit'."
    }
    $onPath = Get-Command java -ErrorAction SilentlyContinue
    if ($onPath) { return $onPath.Source }

    if ($env:JAVA_HOME) {
        $c = Join-Path $env:JAVA_HOME 'bin\java.exe'
        if (Test-Path $c) { return $c }
    }
    $roots = @(
        'C:\Program Files\Java', 'C:\Program Files\Eclipse Adoptium',
        'C:\Program Files\Microsoft\jdk', 'C:\Program Files\Zulu',
        'C:\Program Files\Amazon Corretto', 'C:\Program Files\BellSoft',
        "$env:LOCALAPPDATA\Programs\Eclipse Adoptium", "$env:USERPROFILE\.jdks"
    ) | Where-Object { $_ -and (Test-Path $_) }
    foreach ($r in $roots) {
        $hit = Get-ChildItem -Path $r -Filter java.exe -Recurse -Depth 3 -ErrorAction SilentlyContinue |
               Select-Object -First 1
        if ($hit) { return $hit.FullName }
    }
    return $null
}

function Find-Jar {
    param([string]$Explicit)
    if ($Explicit) {
        if (Test-Path $Explicit) { return (Resolve-Path $Explicit).Path }
        throw "tla2tools.jar not found at '$Explicit'."
    }
    # Own copy first, then the shared one owned by the backend spec agent.
    $candidates = @(
        (Join-Path $here 'tools\tla2tools.jar'),
        (Join-Path $here '..\tools\tla2tools.jar')
    )
    foreach ($c in $candidates) { if (Test-Path $c) { return (Resolve-Path $c).Path } }
    return $null
}

$javaExe = Find-Java -Explicit $Java
$jarPath = Find-Jar  -Explicit $Jar

if (-not $javaExe) {
    Write-Host "BLOCKED: no Java runtime found." -ForegroundColor Red
    Write-Host "  Pass -Java <path-to-java.exe>, or set JAVA_HOME, or put java on PATH."
    Write-Host "  Nothing was model-checked. This script does not fabricate results."
    exit 1
}
if (-not $jarPath) {
    Write-Host "BLOCKED: tla2tools.jar not found." -ForegroundColor Red
    Write-Host "  Expected at spec/ui/tools/tla2tools.jar or spec/tools/tla2tools.jar."
    Write-Host "  Nothing was model-checked."
    exit 1
}

Write-Host "java : $javaExe"
Write-Host "tla2 : $jarPath"
# `java -version` writes to stderr by design, which would trip
# $ErrorActionPreference = 'Stop'. Probe with redirects, and treat failure to
# print a version as a blocker rather than continuing blindly.
$prevEap = $ErrorActionPreference
$ErrorActionPreference = 'Continue'
# Route through cmd so PowerShell does not colour `java -version`'s intentional
# stderr output as a NativeCommandError in the transcript.
$verText = (& cmd /c "`"$javaExe`" -version 2>&1" | Out-String)
$ErrorActionPreference = $prevEap
if ($LASTEXITCODE -ne 0 -or $verText -notmatch 'version') {
    Write-Host "BLOCKED: '$javaExe' did not report a version." -ForegroundColor Red
    Write-Host $verText
    exit 1
}
$verText.Split("`n") | Where-Object { $_.Trim() } | ForEach-Object { Write-Host "       $($_.Trim())" }
Write-Host ''

# ---------------------------------------------------------------------------
# Expected outcomes. A config is either expected to be CLEAN (all invariants
# hold) or to VIOLATE a named invariant. Everything here is a deliberate
# experiment; the mapping is the point of the suite.
# ---------------------------------------------------------------------------
$Expected = [ordered]@{
    # --- StreamBuffer: the intended design, then one knob broken at a time ---
    'StreamBuffer.cfg'                    = @{ Spec='StreamBuffer'; Expect='clean' }
    'StreamBuffer_Eager.cfg'              = @{ Spec='StreamBuffer'; Expect='NoSilentLoss' }
    'StreamBuffer_EagerClear.cfg'         = @{ Spec='StreamBuffer'; Expect='NoSilentLoss' }
    'StreamBuffer_LateOnly.cfg'           = @{ Spec='StreamBuffer'; Expect='LateDeltaSurfaced' }
    'StreamBuffer_EagerLateOnly.cfg'      = @{ Spec='StreamBuffer'; Expect='clean' }
    'StreamBuffer_DropLate.cfg'           = @{ Spec='StreamBuffer'; Expect='NoSilentLoss' }
    'StreamBuffer_Concat.cfg'             = @{ Spec='StreamBuffer'; Expect='NoDuplicateToken' }
    'StreamBuffer_DupNotify.cfg'          = @{ Spec='StreamBuffer'; Expect='BlockOnce' }

    # --- ApprovalGate ---
    'ApprovalGate.cfg'                    = @{ Spec='ApprovalGate'; Expect='clean' }
    'ApprovalGate_TypedBatch.cfg'         = @{ Spec='ApprovalGate'; Expect='clean' }
    'ApprovalGate_TypedBatch_Narrow.cfg'  = @{ Spec='ApprovalGate'; Expect='DestructiveNeverBatched' }
    'ApprovalGate_FlatEnter.cfg'          = @{ Spec='ApprovalGate'; Expect='DestructiveOnlyViaTyped' }
    'ApprovalGate_ExpiryAllows.cfg'       = @{ Spec='ApprovalGate'; Expect='ExpiryDenies' }
    'ApprovalGate_OpenReentry.cfg'        = @{ Spec='ApprovalGate'; Expect='NoDoubleSubmit' }
    'ApprovalGate_FlatBatch.cfg'          = @{ Spec='ApprovalGate'; Expect='DestructiveOnlyViaTyped' }
    # Non-vacuity probes: must FAIL, i.e. the thing they deny must be reachable.
    'ApprovalGate_ReachBatch.cfg'         = @{ Spec='ApprovalGate'; Expect='NoWriteBatchEver' }
    'ApprovalGate_ReachBatchTyped.cfg'    = @{ Spec='ApprovalGate'; Expect='NoDestructiveBatchEver' }
    'ApprovalGate_ReachEnter.cfg'         = @{ Spec='ApprovalGate'; Expect='NoEnterEver' }

    # --- CacheCoherence ---
    'CacheCoherence.cfg'                  = @{ Spec='CacheCoherence'; Expect='clean' }
    'CacheCoherence_LateResponse.cfg'     = @{ Spec='CacheCoherence'; Expect='CacheAgreesWithTruth' }
    'CacheCoherence_LateOnly.cfg'         = @{ Spec='CacheCoherence'; Expect='OneBodyPerKey' }
    'CacheCoherence_Rebase.cfg'           = @{ Spec='CacheCoherence'; Expect='CacheAgreesWithTruth' }
    'CacheCoherence_RebaseImmutable.cfg'  = @{ Spec='CacheCoherence'; Expect='clean' }
    'CacheCoherence_FollowHead.cfg'       = @{ Spec='CacheCoherence'; Expect='PinnedStaysPinned' }
    # Both probes expected to FAIL: see the comment on
    # StaleEntryIsAlwaysDoubleWritten -- that is the failed prediction.
    'CacheCoherence_StaleProbe_Rebase.cfg'       = @{ Spec='CacheCoherence'; Expect='StaleEntryIsAlwaysDoubleWritten' }
    'CacheCoherence_StaleProbe_LateResponse.cfg' = @{ Spec='CacheCoherence'; Expect='StaleEntryIsAlwaysDoubleWritten' }
}

# ---------------------------------------------------------------------------
# Run
# ---------------------------------------------------------------------------
$results = New-Object System.Collections.Generic.List[object]
$failures = 0

$configs = if ($Config) { @("$Config.cfg") }
           elseif ($Spec) { $Expected.Keys | Where-Object { $Expected[$_].Spec -eq $Spec } }
           else { $Expected.Keys }

foreach ($cfg in $configs) {
    if (-not $Expected.Contains($cfg)) { throw "Unknown config '$cfg' -- add it to `$Expected with its intended outcome." }
    $specName = $Expected[$cfg].Spec
    $want     = $Expected[$cfg].Expect

    $out = & $javaExe -XX:+UseParallelGC -cp $jarPath tlc2.TLC `
              -config $cfg -deadlock "$specName.tla" 2>&1
    $text = ($out | Out-String) + "`n"

    # Parse only what TLC actually said.
    $verdict = 'ERROR'
    $observed = ''
    if ($text -match 'Model checking completed\.\s*No error has been found') {
        $verdict = 'clean'
    }
    elseif ($text -match 'Invariant (\w+) is violated') {
        $observed = $Matches[1]
        $verdict = $observed
    }
    elseif ($text -match 'Invariant (\w+) is violated\.') {
        $observed = $Matches[1]
        $verdict = $observed
    }
    elseif ($text -match 'Parse Error|Semantic errors|TLC found an error|Exception') {
        $verdict = 'ERROR'
    }

    $states = ''
    if ($text -match '(\d+) states generated, (\d+) distinct states found') {
        $states = "$($Matches[1]) gen / $($Matches[2]) distinct"
    }

    $ok = ($verdict -eq $want)
    if (-not $ok) { $failures++ }

    $cfgName = $cfg -replace '\.cfg$', ''
    $expText = if ($want -eq 'clean') { 'all hold' } else { "violates $want" }
    $obsText = if ($verdict -eq 'clean') { 'all hold' }
               elseif ($verdict -eq 'ERROR') { 'ERROR' }
               else { "violates $verdict" }

    $results.Add([pscustomobject]@{
        Config   = $cfgName
        Expected = $expText
        Observed = $obsText
        States   = $states
        Result   = if ($ok) { 'PASS' } else { 'FAIL' }
    })

    if (-not $KeepTraces) {
        Get-ChildItem -Filter "${specName}_TTrace_*.tla" -ErrorAction SilentlyContinue |
            Remove-Item -Force -ErrorAction SilentlyContinue
    }
}

Write-Host ''
# Console width silently drops trailing columns from Format-Table, and the
# state counts are the evidence that the search actually ran, so they are
# printed with an explicit layout instead.
$fmt = '{0,-38} {1,-38} {2,-38} {3,-22} {4}'
Write-Host ($fmt -f 'CONFIG','EXPECTED','OBSERVED','STATES (gen/distinct)','RESULT')
Write-Host ($fmt -f ('-'*38),('-'*38),('-'*38),('-'*22),('-'*6))
foreach ($r in $results) {
    $line = $fmt -f $r.Config, $r.Expected, $r.Observed, $r.States, $r.Result
    if ($r.Result -eq 'PASS') { Write-Host $line } else { Write-Host $line -ForegroundColor Red }
}

if ($failures -gt 0) {
    Write-Host "$failures config(s) produced an unexpected outcome." -ForegroundColor Red
    Write-Host "An unexpected PASS is as much a bug as an unexpected violation: it means the"
    Write-Host "spec stopped exercising the thing its config claims to exercise."
    exit 1
}
Write-Host "All $($results.Count) configs produced their expected outcome." -ForegroundColor Green
exit 0

}
finally { Pop-Location }
