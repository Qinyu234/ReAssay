# 跑界面不变量检查（core/GUI.md §8）：造种子数据 → 构建 hostserver → 起服务 →
# 无头 Edge --dump-dom → 从 #check-report 里抠 PASS/FAIL → 退出码。
#
#   .\ui-check.ps1 [-Root .tmp\demo] [-Db .tmp\demo.db] [-Port 8802] [-Selftest] [-NoSeed]
#
# 检查必须有真数据：空世界里的「通过」只证明空状态不丑。默认每次重建种子，
# 要对着已有世界抽查就用 -NoSeed。
#
# V14 在同一页里临时切 body[data-density] 三次，量正文/时间线行/图节点三档；
# V15 量可见 .gnode 盒子是否相交、每条 .gedge 的端点是否贴在节点盒子边上。
#
# 退出码：全 PASS 为 0；任一 FAIL、SELFTEST FAIL、报告缺失或 V1–V15 不全为 1。
# 检查器只读渲染结果，不改界面；本脚本只负责造数据、起停服务与转发结果。

param(
    [string]$Root = '.tmp\demo',
    [string]$Db = '.tmp\demo.db',
    [int]$Port = 8802,
    [switch]$Selftest,
    [switch]$NoSeed
)

$ErrorActionPreference = 'Stop'

# 任何终止性错误都收敛成一行 RESULT: FAIL 与退出码 1（finally 仍会杀 hostserver）。
trap {
    Write-Output "RESULT: FAIL $($_.Exception.Message)"
    exit 1
}

$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$edge = 'C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe'
if (-not (Test-Path $edge)) { throw "找不到 Edge: $edge" }

function Resolve-FromRepo([string]$path) {
    if ([System.IO.Path]::IsPathRooted($path)) { return [System.IO.Path]::GetFullPath($path) }
    return [System.IO.Path]::GetFullPath((Join-Path $repo $path))
}

$rootAbs = Resolve-FromRepo $Root
$dbAbs = Resolve-FromRepo $Db
$hostserver = Join-Path $repo '.tools\hostserver.exe'
$shots = Join-Path $repo '.tmp\shots'
$domPath = Join-Path $shots 'check-dom.html'
$outLog = Join-Path $shots 'hostserver.out.log'
$errLog = Join-Path $shots 'hostserver.err.log'

New-Item -ItemType Directory -Force -Path (Join-Path $repo '.tools') | Out-Null
New-Item -ItemType Directory -Force -Path $shots | Out-Null
$dbDir = Split-Path -Parent $dbAbs
if ($dbDir -and -not (Test-Path $dbDir)) { New-Item -ItemType Directory -Force -Path $dbDir | Out-Null }

# --- 1. 种子数据 ----------------------------------------------------------

# 空世界跑出来的 PASS 没有意义：不变量要在有文件、有会话、有链记录、也有
# 「声称了但链里没有」的真实快照上成立。
if (-not $NoSeed) {
    Write-Output "== seed: go run ./cmd/seed -root $rootAbs -db $dbAbs"
    $ErrorActionPreference = 'Continue'
    Push-Location (Join-Path $repo 'go')
    try {
        $seedOutput = & go run '.\cmd\seed' -root $rootAbs -db $dbAbs 2>&1
        $seedCode = $LASTEXITCODE
    } finally {
        Pop-Location
        $ErrorActionPreference = 'Stop'
    }
    if ($seedCode -ne 0) {
        $seedOutput | ForEach-Object { Write-Output $_ }
        throw "种子数据失败（exit $seedCode）"
    }
}

# --- 2. 构建 --------------------------------------------------------------

Write-Output "== build: go build -o $hostserver .\cmd\hostserver"
$buildOutput = $null
$ErrorActionPreference = 'Continue'
Push-Location (Join-Path $repo 'go')
try {
    $buildOutput = & go build -o $hostserver '.\cmd\hostserver' 2>&1
    $buildCode = $LASTEXITCODE
} finally {
    Pop-Location
    $ErrorActionPreference = 'Stop'
}
if ($buildCode -ne 0) {
    $buildOutput | ForEach-Object { Write-Output $_ }
    throw "go build 失败（exit $buildCode）"
}

# --- 3. 起 hostserver ----------------------------------------------------------

Write-Output "== hostserver: root=$rootAbs db=$dbAbs addr=127.0.0.1:$Port"
$proc = $null
$profile = $null
try {
    $proc = Start-Process -FilePath $hostserver `
        -ArgumentList @('-root', $rootAbs, '-db', $dbAbs, '-addr', "127.0.0.1:$Port") `
        -PassThru -WindowStyle Hidden -RedirectStandardOutput $outLog -RedirectStandardError $errLog

    $base = "http://127.0.0.1:$Port"
    $ready = $false
    $deadline = (Get-Date).AddSeconds(20)
    while ((Get-Date) -lt $deadline) {
        $proc.Refresh()
        if ($proc.HasExited) {
            $proc.WaitForExit()
            $tail = (Get-Content $errLog -Raw -ErrorAction SilentlyContinue)
            throw "hostserver 提前退出（exit $($proc.ExitCode)）：`n$tail"
        }
        try {
            $response = Invoke-WebRequest -UseBasicParsing -Uri "$base/api/workspace" -TimeoutSec 1
            if ($response.StatusCode -eq 200) { $ready = $true; break }
        } catch {
            Start-Sleep -Milliseconds 200
        }
    }
    if (-not $ready) { throw "hostserver 未在 20s 内让 /api/workspace 可用（端口 $Port）" }

    # --- 4. 无头 Edge 抓 DOM ----------------------------------------------

    $url = "$base/?check=1"
    if ($Selftest) { $url += '&selftest=1' }
    Write-Output "== edge: --headless=old --dump-dom $url"

    # --headless=new 实测不产出 --dump-dom（LEN=0）；old 模式正常。
    # 超时保护：SSE 或别的长连接会让 dump-dom 永远不返回，不能无声挂住。
    $profile = Join-Path $env:TEMP ('edge-ui-check-' + [guid]::NewGuid().ToString('N'))
    $edgeErr = Join-Path $shots 'edge.err.log'
    $ep = $null
    try {
        $ep = Start-Process -FilePath $edge `
            -ArgumentList @(
                '--headless=old', '--disable-gpu', '--no-sandbox', '--hide-scrollbars',
                "--user-data-dir=$profile", '--window-size=1600,1000',
                '--virtual-time-budget=8000', '--dump-dom', $url
            ) -PassThru -WindowStyle Hidden `
            -RedirectStandardOutput $domPath -RedirectStandardError $edgeErr
        if (-not $ep.WaitForExit(60000)) {
            Stop-Process -Id $ep.Id -Force -ErrorAction SilentlyContinue
            throw "edge 超时（60s）：--dump-dom 没有返回，半成品 DOM 可能在 $domPath"
        }
    } finally {
        # 只清掉本 profile 的 Edge 子进程，不碰用户自己的浏览器。
        Get-CimInstance Win32_Process -Filter "Name='msedge.exe'" |
            Where-Object { $_.CommandLine -match [regex]::Escape($profile) } |
            ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
        Remove-Item -Recurse -Force $profile -ErrorAction SilentlyContinue
        $profile = $null
    }
    if (-not (Test-Path $domPath)) { throw '--dump-dom 没有产出 DOM 文件' }
    $dom = Get-Content -Path $domPath -Raw -Encoding UTF8
    if (-not $dom -or $dom.Trim().Length -eq 0) {
        $tail = Get-Content $edgeErr -Raw -ErrorAction SilentlyContinue
        throw "--dump-dom 没有输出（exit $($ep.ExitCode)）：`n$tail"
    }
    Write-Output "== dom: $domPath ($($dom.Length) chars)"

    # --- 5. 抠 #check-report ----------------------------------------------

    $match = [regex]::Match($dom, '(?s)<div id="check-report"[^>]*>(.*?)</div>')
    if (-not $match.Success) {
        Write-Output 'NO #check-report：app.js 没有在 ?check=1 时载入 checks.js，或检查器没跑完。'
        exit 1
    }
    $inner = $match.Groups[1].Value -replace '<[^>]+>', ''
    $text = [System.Net.WebUtility]::HtmlDecode($inner)
    $lines = @($text -split "`r?`n" | ForEach-Object { $_.Trim() } | Where-Object { $_ })

    Write-Output '--- check report ---'
    foreach ($line in $lines) { Write-Output $line }

    $attr = [regex]::Match($dom, '<html[^>]*data-check="([^"]+)"')
    $dataCheck = if ($attr.Success) { $attr.Groups[1].Value } else { '(missing)' }
    Write-Output "data-check: $dataCheck"

    $failed = @($lines | Where-Object { $_ -match 'FAIL' })
    $missing = @(1..15 | Where-Object {
            $id = "V$_"
            -not ($lines | Where-Object { $_ -match "^$id\s+(PASS|FAIL)" })
        })

    if ($failed.Count -gt 0 -or $missing.Count -gt 0 -or $dataCheck -ne 'pass') {
        if ($failed.Count -gt 0) { Write-Output "RESULT: FAIL（$($failed.Count) 条失败）" }
        if ($missing.Count -gt 0) {
            Write-Output ("RESULT: FAIL（报告缺少 {0}）" -f (($missing | ForEach-Object { "V$_" }) -join ', '))
        }
        if ($dataCheck -ne 'pass') { Write-Output "RESULT: FAIL（html data-check=$dataCheck）" }
        exit 1
    }

    Write-Output 'RESULT: PASS'
    exit 0
}
finally {
    if ($proc) {
        $proc.Refresh()
        if (-not $proc.HasExited) {
            Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
            try { $proc.WaitForExit(3000) | Out-Null } catch { }
        }
    }
    if ($profile) { Remove-Item -Recurse -Force $profile -ErrorAction SilentlyContinue }
}
