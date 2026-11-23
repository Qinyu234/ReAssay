













param(
    [string]$Root = '.tmp\demo',
    [string]$Db = '.tmp\demo.db',
    [int]$Port = 8802,
    [switch]$Selftest,
    [switch]$NoSeed
)

$ErrorActionPreference = 'Stop'
$suite = 'V1–V16'
Write-Output "== $suite =="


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
$setupAbs = Resolve-FromRepo '.tmp\ui-setup'
$hostserver = Join-Path $repo '.tools\hostserver.exe'
$shots = Join-Path $repo '.tmp\shots'
$domPath = Join-Path $shots 'check-dom.html'
$outLog = Join-Path $shots 'hostserver.out.log'
$errLog = Join-Path $shots 'hostserver.err.log'

New-Item -ItemType Directory -Force -Path (Join-Path $repo '.tools') | Out-Null
New-Item -ItemType Directory -Force -Path $shots | Out-Null
$dbDir = Split-Path -Parent $dbAbs
if ($dbDir -and -not (Test-Path $dbDir)) { New-Item -ItemType Directory -Force -Path $dbDir | Out-Null }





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



Write-Output "== hostserver: root=$rootAbs db=$dbAbs addr=127.0.0.1:$Port"
$proc = $null
$profile = $null
try {
    $proc = Start-Process -FilePath $hostserver `
        -ArgumentList @(
            '-root', $rootAbs, '-db', $dbAbs, '-setup', $setupAbs,
            '-addr', "127.0.0.1:$Port"
        ) `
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

    $mutationHeaders = @{ 'X-Reassay' = '1' }
    $profileBody = @{
        name = 'UI Check'; owner = 'ui'; project = 'check'; workspace = $rootAbs
    } | ConvertTo-Json
    try {
        Invoke-WebRequest -UseBasicParsing -Method Post -Uri "$base/api/setup/profile" `
            -Headers $mutationHeaders -ContentType 'application/json; charset=utf-8' `
            -Body $profileBody | Out-Null
    } catch {
        throw "本地注册失败：$($_.Exception.Message)"
    }

    try {
        $list = Invoke-RestMethod -Uri "$base/api/configurations" -TimeoutSec 5
        $configurations = @($list.configurations)
    } catch {
        throw "GET /api/configurations 不可用：$($_.Exception.Message)"
    }
    if ($configurations.Count -eq 0) {
        $payload = @{
            name = '默认配置'
            provider = 'openai'
            model = 'gpt-5.2'
            persona = '严谨的评审者，先读再改。'
            instructions = @('保持变更最小，只改被要求的文件。', '每次修改后说明可逆性。')
            components = @(
                @{ kind = 'mcp'; id = 'filesystem'; version = '1' },
                @{ kind = 'skill'; id = 'review'; version = '2' }
            )
            budget = @{ contextTokens = 128000; maxSteps = 24; concurrency = 2 }
            params = @{ temperature = 0.2; maxOutput = 4096; thinking = 'medium' }
        } | ConvertTo-Json -Depth 8
        try {
            Invoke-WebRequest -UseBasicParsing -Method Post -Uri "$base/api/configurations" `
                -Headers $mutationHeaders -ContentType 'application/json; charset=utf-8' `
                -Body $payload | Out-Null
        } catch {
            throw "创建检查用 Configuration 失败：$($_.Exception.Message)"
        }
    }

    $url = "$base/?check=1"
    if ($Selftest) { $url += '&selftest=1' }
    Write-Output "== edge: --headless=old --dump-dom $url"

    
    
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
    $missing = @(1..16 | Where-Object {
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
