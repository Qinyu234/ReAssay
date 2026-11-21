# 用无头 Edge 给一个 URL 截图。调研与回归用，产物放 .tmp/shots/。
#
#   .\tools\shot.ps1 -Url http://127.0.0.1:8787/?check=1#edit -Out .tmp/shots/edit.png
#
# 为什么不用第三方库：Edge 自带 --screenshot，Windows 上零依赖。
# 为什么是 --headless=old：new 模式不输出 --dump-dom，而且页面开着 SSE 时
# 它等不到「网络空闲」，会一直不返回（实测能挂住两分钟以上）。old 模式在
# 预算用完就落盘。截带事件流的页面时更稳的做法是用 `?check=1` 的 URL——
# 那个模式本来就不连 SSE。
param(
    [Parameter(Mandatory = $true)][string]$Url,
    [Parameter(Mandatory = $true)][string]$Out,
    [int]$Width = 1600,
    [int]$Height = 1000,
    [int]$WaitMs = 6000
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
    # Start-Process + 硬超时：真挂住时也要能退出，不能无声地卡在这里。
    $proc = Start-Process -FilePath $edge -PassThru -WindowStyle Hidden -ArgumentList @(
        '--headless=old', '--disable-gpu', '--no-sandbox', '--hide-scrollbars',
        "--user-data-dir=$profile", "--window-size=$Width,$Height",
        "--virtual-time-budget=$WaitMs", "--screenshot=$abs", $Url
    )
    if (-not $proc.WaitForExit(60000)) {
        $proc.Kill()
        Write-Output "failed $abs（edge 超时 60s）"
        exit 1
    }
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
