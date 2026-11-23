#!/usr/bin/env pwsh

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path

function Find-Dafny {
    $cmd = Get-Command dafny -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    $guess = Join-Path $env:USERPROFILE '.dotnet/tools/dafny.exe'
    if (Test-Path $guess) { return $guess }
    throw "找不到 dafny。装法：dotnet tool install --global dafny（见 spec/README.md）"
}

function Find-Z3 {
    if ($env:DAFNY_Z3 -and (Test-Path $env:DAFNY_Z3)) { return $env:DAFNY_Z3 }
    $candidates = @(
        (Join-Path $env:LOCALAPPDATA 'ReAssay/dafny-4.11.0/dafny/z3/bin/z3-4.12.1.exe'),
        (Join-Path $env:LOCALAPPDATA 'ReAssay/dafny-4.11.0/dafny/z3/bin/z3-4.14.1.exe')
    )
    foreach ($c in $candidates) { if (Test-Path $c) { return $c } }
    $cmd = Get-Command z3 -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    $dafnyDir = Split-Path -Parent (Find-Dafny)
    $found = Get-ChildItem (Join-Path $dafnyDir 'z3/bin') -Filter 'z3*.exe' -ErrorAction SilentlyContinue |
             Sort-Object Name | Select-Object -First 1
    if ($found) { return $found.FullName }
    throw "找不到 z3。见 spec/README.md 的「装 Dafny」一节（Dafny 的 release zip 里带 z3）。"
}

$dafny = Find-Dafny
$z3 = Find-Z3

Write-Host "dafny : $dafny"
Write-Host ("dafny : " + (& $dafny --version 2>&1 | Select-Object -First 1))
Write-Host "z3    : $z3"
Write-Host ""

$files = Get-ChildItem $here -Filter '*.dfy' -File | Sort-Object Name
if (-not $files) { throw "spec/ 下没有 .dfy 文件" }

$failed = @()
foreach ($file in $files) {
    Write-Host ("=== " + $file.Name + " " + ("=" * (60 - $file.Name.Length)))
    $output = & $dafny verify $file.FullName --solver-path $z3 --show-snippets:false 2>&1
    $output | ForEach-Object { Write-Host $_ }
    if ($LASTEXITCODE -ne 0) { $failed += $file.Name }
    Write-Host ""
}

if ($failed.Count -gt 0) {
    Write-Host ("没证出来的文件: " + ($failed -join ', ')) -ForegroundColor Red
    exit 1
}
Write-Host "全部通过。" -ForegroundColor Green
exit 0
