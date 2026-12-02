<#
.SYNOPSIS
  Headless TLC runner for the ReAssay exploratory TLA+ models.

.DESCRIPTION
  Runs every config in spec/ and compares each outcome against its expected
  verdict.  Two configs are EXPECTED to fail: they are counterexample exhibits,
  not regressions.

  Tool resolution order for the JDK and the jar:
    1. -Java / -Jar parameters
    2. $env:JAVA_EXE / $env:TLA2TOOLS_JAR
    3. java.exe on PATH / spec/tools/tla2tools.jar
    4. A portable JDK previously installed by -Bootstrap under
       %LOCALAPPDATA%\ReAssayTools\jdk21

  Use -Bootstrap to download a portable Temurin JDK 21 and tla2tools.jar into
  those locations (no admin rights, nothing added to PATH).

.EXAMPLE
  ./run_tlc.ps1 -Bootstrap
  ./run_tlc.ps1
  ./run_tlc.ps1 -Spec SendReservations
#>
[CmdletBinding()]
param(
    [ValidateSet(
        'SendReservations',
        'SendReservationsPrefix',
        'SendReservationsPrefixDoubleBill',
        'SendReservationsLiveness',
        'OccCommit',
        'OccCommitNoValidation',
        'OccCommitLiveness',
        'OccCommitProgress',
        'All'
    )]
    [string]$Spec = 'All',

    [switch]$Bootstrap,

    [string]$Java,
    [string]$Jar,

    [int]$MaxStates = 2000000,
    [string]$Workers = '1'
)

$ErrorActionPreference = 'Stop'
$ProgressPreference    = 'SilentlyContinue'

$SpecDir  = Split-Path -Parent $MyInvocation.MyCommand.Path
$ToolDir  = Join-Path $SpecDir 'tools'
$OutDir   = Join-Path $SpecDir 'out'
$Portable = Join-Path $env:LOCALAPPDATA 'ReAssayTools\jdk21'
$TlaJar   = Join-Path $ToolDir 'tla2tools.jar'

$JdkUrl = 'https://api.adoptium.net/v3/binary/latest/21/ga/windows/x64/jdk/hotspot/normal/eclipse'
$JarUrl = 'https://github.com/tlaplus/tlaplus/releases/download/v1.8.0/tla2tools.jar'

function Resolve-Java {
    if ($script:Java)           { return $script:Java }
    if ($env:JAVA_EXE)          { return $env:JAVA_EXE }
    $onPath = Get-Command java -ErrorAction SilentlyContinue
    if ($onPath)                { return $onPath.Source }
    $portableExe = Join-Path $Portable 'bin\java.exe'
    if (Test-Path $portableExe) { return $portableExe }
    return $null
}

function Resolve-Jar {
    if ($script:Jar)        { return $script:Jar }
    if ($env:TLA2TOOLS_JAR) { return $env:TLA2TOOLS_JAR }
    if (Test-Path $TlaJar)  { return $TlaJar }
    return $null
}

if ($Bootstrap) {
    New-Item -ItemType Directory -Force -Path $ToolDir | Out-Null

    if (-not (Test-Path (Join-Path $Portable 'bin\java.exe'))) {
        Write-Host '==> Downloading portable Temurin JDK 21 ...' -ForegroundColor Cyan
        $zip = Join-Path $env:TEMP 'reassay-jdk21.zip'
        Invoke-WebRequest -Uri $JdkUrl -OutFile $zip -UseBasicParsing
        $x = Join-Path $env:TEMP 'reassay-jdk21'
        if (Test-Path $x) { Remove-Item $x -Recurse -Force }
        Expand-Archive -Path $zip -DestinationPath $x -Force
        $inner = Get-ChildItem $x -Directory | Select-Object -First 1
        New-Item -ItemType Directory -Force -Path (Split-Path $Portable -Parent) | Out-Null
        Move-Item $inner.FullName $Portable
        Remove-Item $zip, $x -Recurse -Force -ErrorAction SilentlyContinue
        Write-Host "    JDK -> $Portable" -ForegroundColor Green
    } else {
        Write-Host "==> Portable JDK already present: $Portable" -ForegroundColor DarkGray
    }

    if (-not (Test-Path $TlaJar)) {
        Write-Host '==> Downloading tla2tools.jar (v1.8.0) ...' -ForegroundColor Cyan
        Invoke-WebRequest -Uri $JarUrl -OutFile $TlaJar -UseBasicParsing
        Write-Host "    jar -> $TlaJar" -ForegroundColor Green
    } else {
        Write-Host "==> tla2tools.jar already present: $TlaJar" -ForegroundColor DarkGray
    }
}

$javaExe = Resolve-Java
$jarPath = Resolve-Jar
if (-not $javaExe) { throw 'No java(.exe) found. Re-run with -Bootstrap.' }
if (-not $jarPath) { throw 'tla2tools.jar not found. Re-run with -Bootstrap.' }

Write-Host "java : $javaExe" -ForegroundColor DarkGray
Write-Host "jar  : $jarPath" -ForegroundColor DarkGray

# config -> expected outcome.  'pass' = no violation; 'violate:<Inv>' = must fail
# on exactly that invariant (or temporal property).
$plan = [ordered]@{
    'SendReservations'               = @{ Tla = 'SendReservations'; Expect = 'pass'
                                          Why = 'post-fix DDL: no double-bill' }
    'SendReservationsPrefix'         = @{ Tla = 'SendReservations'; Expect = 'violate:NonDoubleEgress'
                                          Why = 'pre-fix DDL: two live claims (bug exhibit)' }
    'SendReservationsPrefixDoubleBill' = @{ Tla = 'SendReservations'; Expect = 'violate:AtMostOneCommitted'
                                          Why = 'pre-fix DDL: two billed sends (bug exhibit)' }
    'SendReservationsLiveness'       = @{ Tla = 'SendReservations'; Expect = 'pass'
                                          Why = 'retry progress under fairness' }
    'OccCommit'                      = @{ Tla = 'OccCommit'; Expect = 'pass'
                                          Why = 'two-phase OCC safety' }
    'OccCommitNoValidation'          = @{ Tla = 'OccCommit'; Expect = 'violate:SerializableWrtPathConflicts'
                                          Why = 'validation off: proves invariants non-vacuous' }
    'OccCommitLiveness'              = @{ Tla = 'OccCommit'; Expect = 'violate:ScopedHaltWitness'
                                          Why = 'negated invariant: reachability witness for scoped halt' }
    'OccCommitProgress'              = @{ Tla = 'OccCommit'; Expect = 'pass'
                                          Why = 'no permanent wedge under fairness' }
}

$targets = if ($Spec -eq 'All') { @($plan.Keys) } else { @($Spec) }

New-Item -ItemType Directory -Force -Path $OutDir | Out-Null

$results = @()
foreach ($name in $targets) {
    $entry  = $plan[$name]
    $cfg    = Join-Path $SpecDir "$name.cfg"
    $tla    = Join-Path $SpecDir "$($entry.Tla).tla"
    $log    = Join-Path $OutDir "$name.log"
    if (-not (Test-Path $cfg)) { throw "Missing config: $cfg" }

    Write-Host ''
    Write-Host ('=' * 78) -ForegroundColor Cyan
    Write-Host " TLC: $name  ($($entry.Why))" -ForegroundColor Cyan
    Write-Host ('=' * 78) -ForegroundColor Cyan

    # -cleanup removes the intermediate states/ dir; the metadir is per-run so
    # successive configs never share fingerprints.
    Push-Location $SpecDir
    try {
        & $javaExe -XX:+UseParallelGC -Xmx4g `
            -cp $jarPath tlc2.TLC `
            -config $cfg -workers $Workers -maxSetSize 2000000 -cleanup `
            $tla *> $log
        $code = $LASTEXITCODE
    } finally {
        Pop-Location
    }

    $text     = Get-Content $log -Raw
    $violated = @()
    foreach ($m in [regex]::Matches($text, '(?:Invariant|Temporal property|Property) (\w+) is violated')) {
        $violated += $m.Groups[1].Value
    }
    $states = $null
    $sm = [regex]::Match($text, '(\d+) states generated, (\d+) distinct states found')
    if ($sm.Success) { $states = "$($sm.Groups[1].Value) gen / $($sm.Groups[2].Value) distinct" }

    $ok = if ($entry.Expect -eq 'pass') {
        $code -eq 0 -and $violated.Count -eq 0
    } else {
        $want = $entry.Expect.Split(':')[1]
        $violated -contains $want
    }

    $results += [pscustomobject]@{
        Config   = $name
        Expect   = $entry.Expect
        Actual   = if ($violated.Count) { $violated -join ',' } else { 'no violation' }
        States   = $states
        Verdict  = if ($ok) { 'OK' } else { 'MISMATCH' }
    }
}

Write-Host ''
Write-Host ('=' * 78) -ForegroundColor Cyan
Write-Host ' Summary' -ForegroundColor Cyan
Write-Host ('=' * 78) -ForegroundColor Cyan
$results | Format-Table -AutoSize Config, Verdict, Expect, Actual, States | Out-String | Write-Host
Write-Host "Logs: $OutDir" -ForegroundColor DarkGray

$bad = @($results | Where-Object { $_.Verdict -ne 'OK' })
if ($bad.Count -gt 0) {
    Write-Host 'At least one run did not match its expected outcome.' -ForegroundColor Red
    exit 1
}
Write-Host 'All runs matched their expected outcome.' -ForegroundColor Green
exit 0
