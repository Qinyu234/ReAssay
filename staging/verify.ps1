[CmdletBinding()]
param()

$ErrorActionPreference = 'Continue'
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
Set-Location -LiteralPath $repoRoot

$script:checks = @()

function Add-Check {
    param(
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][ValidateSet('PASS', 'FAIL', 'BLOCKED', 'SKIP')][string]$Status,
        [Parameter(Mandatory = $true)][AllowEmptyString()][string]$Detail
    )
    $script:checks += [ordered]@{
        name   = $Name
        status = $Status
        detail = $Detail
    }
    Write-Host ("[{0}] {1}: {2}" -f $Status, $Name, $Detail)
}

function Invoke-GoCheck {
    param(
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string[]]$Arguments
    )
    $output = & go @Arguments 2>&1
    $code = $LASTEXITCODE
    $text = (($output | ForEach-Object { $_.ToString() }) -join "`n").Trim()
    if ($text -eq '') { $text = 'no output' }
    if ($code -eq 0) {
        Add-Check -Name $Name -Status 'PASS' -Detail $text
    } else {
        Add-Check -Name $Name -Status 'FAIL' -Detail $text
    }
}

function Invoke-ScriptCheck {
    param(
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Path,
        [string[]]$Arguments = @()
    )
    $output = & powershell -NoProfile -ExecutionPolicy Bypass -File $Path @Arguments 2>&1
    $code = $LASTEXITCODE
    $text = (($output | ForEach-Object { $_.ToString() }) -join "`n").Trim()
    if ($text -eq '') { $text = 'no output' }
    if ($code -eq 0) {
        Add-Check -Name $Name -Status 'PASS' -Detail $text
    } else {
        Add-Check -Name $Name -Status 'FAIL' -Detail $text
    }
}

function Invoke-FrontendCheck {
    $compiler = Get-Command tsc -ErrorAction SilentlyContinue
    if ($null -eq $compiler) {
        Add-Check -Name 'frontend_typecheck' -Status 'BLOCKED' -Detail 'TypeScript compiler unavailable. No toolchain installation or manual JavaScript fallback is permitted.'
        return
    }
    $output = & tsc -p (Join-Path $repoRoot 'web\tsconfig.json') 2>&1
    $code = $LASTEXITCODE
    $text = (($output | ForEach-Object { $_.ToString() }) -join "`n").Trim()
    if ($text -eq '') { $text = 'no output' }
    if ($code -eq 0) {
        Add-Check -Name 'frontend_typecheck' -Status 'PASS' -Detail $text
    } else {
        Add-Check -Name 'frontend_typecheck' -Status 'FAIL' -Detail $text
    }
}

function Get-OverallStatus {
    if ($script:checks | Where-Object { $_.status -eq 'FAIL' }) { return 'FAIL' }
    if ($script:checks | Where-Object { $_.status -eq 'BLOCKED' }) { return 'BLOCKED' }
    return 'PASS'
}

$now = Get-Date
$goVersion = (& go version 2>&1).ToString()
$goos = (& go env GOOS 2>&1).ToString()
$goarch = (& go env GOARCH 2>&1).ToString()
$cgo = (& go env CGO_ENABLED 2>&1).ToString()
Add-Check -Name 'toolchain' -Status 'PASS' -Detail "$goVersion; GOOS=$goos; GOARCH=$goarch; CGO_ENABLED=$cgo"
Invoke-GoCheck -Name 'lint' -Arguments @('run', './test/lint')
Invoke-FrontendCheck

function Get-SourceFiles {
    param([Parameter(Mandatory = $true)][string]$Root)

    $skipped = '^(\.git|\.scratch|\.tmp|\.tools|\.vscode|staging|%TEMP%)$'
    $found = @()
    $stack = New-Object System.Collections.Stack
    $stack.Push($Root)
    while ($stack.Count -gt 0) {
        $directory = $stack.Pop()
        foreach ($child in (Get-ChildItem -LiteralPath $directory -Force -ErrorAction SilentlyContinue)) {
            if ($child.PSIsContainer) {
                if ($child.Name -notmatch $skipped -and $child.FullName -ne (Join-Path $repoRoot 'test\src')) {
                $stack.Push($child.FullName)
            }
                continue
            }
            if ($child.Extension -eq '.go') { $found += $child.FullName }
        }
    }
    return $found
}

$goFiles = @(Get-SourceFiles -Root $repoRoot)

if ($goFiles.Count -eq 0) {
    Add-Check -Name 'gofmt' -Status 'FAIL' -Detail 'No Go source files found.'
} else {
    $formatOutput = & gofmt -l @goFiles 2>&1
    $formatCode = $LASTEXITCODE
    if ($formatCode -ne 0) {
        Add-Check -Name 'gofmt' -Status 'FAIL' -Detail (($formatOutput | ForEach-Object { $_.ToString() }) -join "`n")
    } elseif ($formatOutput.Count -gt 0 -and ($formatOutput -join '').Trim() -ne '') {
        Add-Check -Name 'gofmt' -Status 'FAIL' -Detail "Files need formatting:`n$($formatOutput -join "`n")"
    } else {
        Add-Check -Name 'gofmt' -Status 'PASS' -Detail "$($goFiles.Count) Go files checked."
    }
}

Invoke-GoCheck -Name 'go_vet' -Arguments @('vet', './internal/...', './test/lint')
Invoke-ScriptCheck -Name 'go_test' -Path (Join-Path $repoRoot 'test\run.ps1')

$compiler = Get-Command gcc, clang, cl -ErrorAction SilentlyContinue | Select-Object -First 1
if ($cgo -ne '1' -or $null -eq $compiler) {
    Add-Check -Name 'go_test_race' -Status 'BLOCKED' -Detail "Native race detector unavailable: CGO_ENABLED=$cgo; compiler=$(if ($null -eq $compiler) { 'none' } else { $compiler.Name }). Not substituted."
} else {
    Invoke-ScriptCheck -Name 'go_test_race' -Path (Join-Path $repoRoot 'test\run.ps1') -Arguments @('-Race')
}

Add-Check -Name 'manual_gates' -Status 'BLOCKED' -Detail 'Architecture audit, browser review, memory workload, and CLI/API end-to-end checks are not executed by this script. See docs/architecture/ACCEPTANCE.md.'

$overall = Get-OverallStatus
$report = [ordered]@{
    generated_at = $now.ToString('o')
    repository   = $repoRoot
    overall      = $overall
    checks       = $script:checks
}

$reportDir = Join-Path $repoRoot 'staging\reports'
if (-not (Test-Path -LiteralPath $reportDir)) {
    New-Item -ItemType Directory -Path $reportDir -Force | Out-Null
}
$json = $report | ConvertTo-Json -Depth 8
$json | Set-Content -LiteralPath (Join-Path $reportDir 'latest.json') -Encoding UTF8
$json | Set-Content -LiteralPath (Join-Path $reportDir ("verify-" + $now.ToString('yyyyMMdd-HHmmss') + ".json")) -Encoding UTF8

Write-Host "Overall: $overall"
if ($overall -eq 'FAIL') { exit 1 }
if ($overall -eq 'BLOCKED') { exit 2 }
exit 0
