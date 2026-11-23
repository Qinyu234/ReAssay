[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'

$PinnedCommit = 'cf0f913cc15c41705e803593297e89cd6056b839'
$RepoRoot     = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$ElectronDir  = Join-Path $RepoRoot '.tools\fret\fret-electron'
$CliBundle    = Join-Path $ElectronDir 'app\cli\fretCLI.main.js'
$Logic        = 'ft-fin'

function Fail { param([string]$m) Write-Host "[FAIL] $m" -ForegroundColor Red; exit 1 }

if (-not (Test-Path $CliBundle)) {
    Fail "找不到 FRET CLI（$CliBundle）。请先运行：pwsh -File spec/cnl/setup.ps1"
}

$fretishFiles = Get-ChildItem -Path $PSScriptRoot -Filter 'P*.fretish' | Sort-Object Name
if ($fretishFiles.Count -eq 0) { Fail "spec/cnl 下没有 P*.fretish。" }

$generated = 0
$skipped   = @()

foreach ($f in $fretishFiles) {
    $base = [System.IO.Path]::GetFileNameWithoutExtension($f.Name)
    $lines = Get-Content -LiteralPath $f.FullName -Encoding utf8

    $reqLine = $lines | Where-Object { $_ -match '^REQ:\s*\S' } | Select-Object -First 1
    if (-not $reqLine) {
        $skipped += $base
        Write-Host "[SKIP] $base —— 无 REQ: 行（判定为写不出）" -ForegroundColor Yellow
        if (Test-Path (Join-Path $PSScriptRoot "$base.ltl")) {
            Write-Host "       注意：$base.ltl 已存在，但本文件现在没有 REQ: 行。" -ForegroundColor Yellow
        }
        continue
    }

    $sentence = ($reqLine -replace '^REQ:\s*', '').Trim()
    if (-not $sentence) { Fail "$base 的 REQ: 行为空。" }

    Push-Location $ElectronDir
    try {
        $stdout = (& node './app/cli/fretCLI.main.js' 'formalize' '-l' $Logic $sentence 2>&1) -join "`n"
        $code = $LASTEXITCODE
    }
    catch {
        Pop-Location
        Fail "$base 运行 CLI 失败：$($_.Exception.Message)"
    }
    Pop-Location

    if ($code -ne 0) { Fail "$base：formalize 退出码 $code，输出：`n$stdout" }

    $formula = $stdout.Trim()
    if (-not $formula) { Fail "$base：formalize 没有输出公式。" }
    if ($formula -match '^\s*Error') { Fail "$base：FRET 报错，未生成公式：`n$formula" }

    $header = @(
        "# 由 spec/cnl/$base.fretish 生成 —— 不要手改（重跑 spec/cnl/generate.ps1）",
        "# FRETish : $sentence",
        "# 命令    : node ./app/cli/fretCLI.main.js formalize -l $Logic `"$sentence`"",
        "# FRET    : NASA-SW-VnV/fret @ $PinnedCommit （CLI v3.0，formalize 子命令）",
        "# 说明    : 公式正文在 --- 行之后，逐字节来自 FRET stdout。",
        "---"
    ) -join "`n"

    $outPath = Join-Path $PSScriptRoot "$base.ltl"
    Set-Content -LiteralPath $outPath -Value ($header + "`n" + $formula) -Encoding utf8 -NoNewline
    Write-Host "[ OK ] $base.ltl <- $formula" -ForegroundColor Green
    $generated++
}

Write-Host ""
Write-Host "生成 $generated 个 .ltl；跳过 $($skipped.Count) 个（写不出）：$($skipped -join ', ')" -ForegroundColor Cyan
