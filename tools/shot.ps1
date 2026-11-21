# 用无头 Edge 给一个 URL 截图。调研用，产物放 .scratch/gui-refs/。
#
#   .\shot.ps1 -Url https://example.com -Out gui-refs/x/y.png
#
# 为什么不用第三方库：Edge 自带 --headless=new --screenshot，Windows 上零依赖。
# 页面里的字体/图片需要时间加载，用 --virtual-time-budget 等到网络空闲附近。
param(
    [Parameter(Mandatory = $true)][string]$Url,
    [Parameter(Mandatory = $true)][string]$Out,
    [int]$Width = 1600,
    [int]$Height = 1000,
    [int]$WaitMs = 4000
)

$ErrorActionPreference = 'Stop'
$edge = 'C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe'
if (-not (Test-Path $edge)) { throw "找不到 Edge: $edge" }

$dir = Split-Path -Parent $Out
if ($dir) { New-Item -ItemType Directory -Force -Path $dir | Out-Null }
$abs = [System.IO.Path]::GetFullPath((Join-Path (Get-Location) $Out))

# 每次用独立 profile：复用默认 profile 会撞锁，headless 直接不产出文件。
$profile = Join-Path $env:TEMP ("edge-shot-" + [guid]::NewGuid().ToString('N'))
try {
    & $edge --headless=new --disable-gpu --no-sandbox --hide-scrollbars `
        "--user-data-dir=$profile" "--window-size=$Width,$Height" `
        "--virtual-time-budget=$WaitMs" "--screenshot=$abs" $Url 2>$null | Out-Null
}
finally {
    Remove-Item -Recurse -Force $profile -ErrorAction SilentlyContinue
}

if (Test-Path $abs) {
    $size = (Get-Item $abs).Length
    Write-Output "ok $abs ($size bytes)"
}
else {
    Write-Output "failed $abs"
    exit 1
}
