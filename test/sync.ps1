[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'

$testRoot = (Resolve-Path $PSScriptRoot).Path
$repoRoot = (Resolve-Path (Join-Path $testRoot '..')).Path
$mirror = Join-Path $testRoot 'src'

if (Test-Path -LiteralPath $mirror) {
    Remove-Item -LiteralPath $mirror -Recurse -Force
}
New-Item -ItemType Directory -Path $mirror -Force | Out-Null

foreach ($file in @('go.mod', 'go.sum')) {
    $source = Join-Path $repoRoot $file
    if (Test-Path -LiteralPath $source) {
        Copy-Item -LiteralPath $source -Destination (Join-Path $mirror $file) -Force
    }
}

$sourceInternal = Join-Path $repoRoot 'internal'
if (Test-Path -LiteralPath $sourceInternal) {
    $mirrorInternal = Join-Path $mirror 'internal'
    New-Item -ItemType Directory -Path $mirrorInternal -Force | Out-Null
    Get-ChildItem -LiteralPath $sourceInternal -Recurse -File -Filter '*.go' | ForEach-Object {
        if ($_.Name -like '*_test.go') { return }
        $relative = $_.FullName.Substring($sourceInternal.Length).TrimStart('\', '/')
        $target = Join-Path $mirrorInternal $relative
        $targetDir = Split-Path -Parent $target
        New-Item -ItemType Directory -Path $targetDir -Force | Out-Null
        Copy-Item -LiteralPath $_.FullName -Destination $target -Force
    }
}

$sourceCmd = Join-Path $repoRoot 'cmd'
if (Test-Path -LiteralPath $sourceCmd) {
    $mirrorCmd = Join-Path $mirror 'cmd'
    New-Item -ItemType Directory -Path $mirrorCmd -Force | Out-Null
    Get-ChildItem -LiteralPath $sourceCmd -Recurse -File -Filter '*.go' | ForEach-Object {
        $relative = $_.FullName.Substring($sourceCmd.Length).TrimStart('\', '/')
        $target = Join-Path $mirrorCmd $relative
        $targetDir = Split-Path -Parent $target
        New-Item -ItemType Directory -Path $targetDir -Force | Out-Null
        Copy-Item -LiteralPath $_.FullName -Destination $target -Force
    }
}

$sourceWeb = Join-Path $repoRoot 'web'
if (Test-Path -LiteralPath $sourceWeb) {
    $mirrorWeb = Join-Path $mirror 'web'
    New-Item -ItemType Directory -Path $mirrorWeb -Force | Out-Null
    Get-ChildItem -LiteralPath $sourceWeb -File | ForEach-Object {
        Copy-Item -LiteralPath $_.FullName -Destination (Join-Path $mirrorWeb $_.Name) -Force
    }
}

$unitRoot = Join-Path $testRoot 'unit'
if (Test-Path -LiteralPath $unitRoot) {
    Get-ChildItem -LiteralPath $unitRoot -Recurse -File -Filter '*_test.go' | ForEach-Object {
        $relative = $_.FullName.Substring($unitRoot.Length).TrimStart('\', '/')
        $target = Join-Path (Join-Path $mirror 'internal') $relative
        $targetDir = Split-Path -Parent $target
        New-Item -ItemType Directory -Path $targetDir -Force | Out-Null
        Copy-Item -LiteralPath $_.FullName -Destination $target -Force
    }
}

Write-Host "mirror: $mirror"
