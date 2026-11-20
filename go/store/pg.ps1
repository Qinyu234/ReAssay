# 本地 PostgreSQL 的起停与测试入口。
#
# 为什么需要它：`go/store` 里针对 PostgreSQL 的测试在没设 REASSAY_TEST_PG 时
# 全部 skip，所以「go test ./... 全绿」并不包含 PG 路径。这个脚本把集群起起来、
# 把环境变量设好，让那组测试真的跑一次。
#
#   .\pg.ps1 test   # 起集群（如未运行）并跑全部测试
#   .\pg.ps1 up
#   .\pg.ps1 down
param([ValidateSet('up', 'down', 'test')][string]$Action = 'test')

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$data = Join-Path $root '.scratch\pgdata'
$port = 55432
$url = "postgres://reassay_test:reassay_test@127.0.0.1:$port/reassay_test?sslmode=disable"

$pgBin = Get-ChildItem 'C:\Program Files\PostgreSQL' -Directory -ErrorAction SilentlyContinue |
    Sort-Object Name -Descending |
    ForEach-Object { Join-Path $_.FullName 'bin' } |
    Where-Object { Test-Path (Join-Path $_ 'pg_ctl.exe') } |
    Select-Object -First 1
if (-not $pgBin) { throw '找不到 PostgreSQL 的 bin 目录' }
if (-not (Test-Path $data)) { throw "找不到数据目录 $data（先 initdb 一次）" }

function Test-Running {
    $null -ne (Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue)
}

function Start-Cluster {
    if (Test-Running) { Write-Host "已在运行：127.0.0.1:$port"; return }
    & (Join-Path $pgBin 'pg_ctl.exe') -D $data -o "-p $port" -l (Join-Path $root '.scratch\pg.log') -w start | Out-Null
    Write-Host "已启动：127.0.0.1:$port"
}

function Stop-Cluster {
    if (-not (Test-Running)) { Write-Host '未运行'; return }
    & (Join-Path $pgBin 'pg_ctl.exe') -D $data -m fast -w stop | Out-Null
    Write-Host '已停止'
}

switch ($Action) {
    'up' { Start-Cluster }
    'down' { Stop-Cluster }
    'test' {
        Start-Cluster
        $env:REASSAY_TEST_PG = $url
        Push-Location (Split-Path -Parent $PSScriptRoot)
        try {
            go test ./... -count=1
            if ($LASTEXITCODE -ne 0) { throw "go test 失败（含 PG 路径）" }
        }
        finally { Pop-Location }
    }
}
