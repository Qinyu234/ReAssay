#Requires -Version 5.1
<#
.SYNOPSIS
    Run the CRAP (Change Risk Anti-Patterns) quality gate.

.DESCRIPTION
    CRAP(m) = CC(m)^2 * (1 - coverage(m))^3 + CC(m)

    Joins two measurements that are useless apart:

      * cyclomatic complexity per function, computed in-process over go/ast by
        cmd/crap (no third-party dependency, works offline), and
      * statement coverage per function, from `go test -coverprofile`.

    The policy is pinned in backend/README.md:

      security-boundary packages (securepath, hlc)   CRAP <= 8
      everything else                                CRAP <= 30

    Any function above its threshold makes this script exit non-zero, so the
    gate -- not a human reading a report -- decides whether the code lands.

.PARAMETER Packages
    Comma-separated package paths to measure coverage for. Default is the two
    security-boundary packages; pass './...' for the whole module.

.PARAMETER SecurityPackages
    Comma-separated path suffixes that get the strict threshold. Default
    'internal/securepath,internal/hlc'.

.PARAMETER OnlyPackages
    Comma-separated path suffixes passed to cmd/crap `-only` so the gate scores
    only in-scope functions. Defaults to SecurityPackages — without `-only`, a
    narrow coverage profile makes every other module function look 0% covered.

.PARAMETER SecurityThreshold
    CRAP ceiling for security-boundary packages. Default 8.

.PARAMETER Threshold
    CRAP ceiling for all other packages. Default 30.

.PARAMETER Json
    Also write a machine-readable report here.

.PARAMETER Quiet
    Print only the summary and the violations.

.EXAMPLE
    pwsh -File scripts/crap.ps1
    pwsh -File scripts/crap.ps1 -Packages './...' -Json crap.json
    pwsh -File scripts/crap.ps1 -SecurityThreshold 6
#>
[CmdletBinding()]
param(
    [string]$Packages = './internal/securepath/,./internal/hlc/',
    [string]$SecurityPackages = 'internal/securepath,internal/hlc',
    [string]$OnlyPackages = '',
    [double]$SecurityThreshold = 8,
    [double]$Threshold = 30,
    [string]$Json = '',
    [switch]$Quiet
)

. "$PSScriptRoot/common.ps1"

Push-Location (Get-BackendRoot)
try {
    Write-Step 'CRAP analysis'

    # Measure coverage only for the packages in scope. `-coverpkg` is
    # deliberately NOT set to ./... -- doing so instruments every package once
    # per test binary and (as this repository discovered the hard way) makes a
    # fully covered file report ~50% unless duplicates are merged. Narrowing
    # coverage to the packages under test keeps the profile unambiguous.
    $pkgList = @($Packages -split ',' | ForEach-Object { $_.Trim() } | Where-Object { $_ })
    if ($pkgList.Count -eq 0) { throw 'no packages given' }

    $profile = Join-Path (Get-Location) 'coverage.out'

    Write-Step "Coverage profile for: $($pkgList -join ', ')"
    $coverArgs = @('test', '-covermode=atomic', "-coverprofile=$profile") + $pkgList
    & $script:GoBinary @coverArgs 2>&1 | ForEach-Object { Write-Host "    $_" }
    if ($LASTEXITCODE -ne 0) {
        Write-Fail 'coverage run failed; cannot compute CRAP from a red test suite'
        exit 1
    }

    if (-not $OnlyPackages) { $OnlyPackages = $SecurityPackages }

    $crapArgs = @(
        'run', './cmd/crap',
        '-root', '.',
        '-coverprofile', $profile,
        '-no-run',
        '-only', $OnlyPackages,
        '-security-pkgs', $SecurityPackages,
        '-security-threshold', $SecurityThreshold,
        '-threshold', $Threshold
    )
    if ($Json) { $crapArgs += @('-json', $Json) }
    if ($Quiet) { $crapArgs += '-quiet' }

    & $script:GoBinary @crapArgs 2>&1 | ForEach-Object { Write-Host $_ }
    $exit = $LASTEXITCODE

    if ($exit -ne 0) {
        Write-Fail 'CRAP gate failed'
        exit 1
    }
    Write-Ok 'CRAP gate passed'
}
finally {
    Pop-Location
}
