#!/usr/bin/env pwsh
# spec/verify.ps1 —— 一条命令跑完本目录全部 Dafny 证明。
#
#   pwsh -File spec/verify.ps1
#
# 退出码 0 = 全绿；非 0 = 有文件没证出来（或工具没装好）。
# Dafny 的安装方式见 README.md；z3 的查找顺序也见 README。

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

# z3 不在 dotnet tool 包里，得单独找：
#   1. 环境变量 DAFNY_Z3
#   2. 本机放 Dafny release zip 的位置（安装脚本 extract 到的那里）
#   3. PATH
#   4. dafny 可执行文件旁边的 z3/bin/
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

# 每个 .dfy 单独跑一次。include 的文件会被一起带上，所以 World.dfy 会被重复
# 验证几次 —— 代价是几秒，换来的是「每个文件都能自己站住」。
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
