# 跑测试的入口：先把 TMP/TEMP 指到仓库内一个受管的临时区，再交给 pytest。
#
# ## 为什么需要它
#
# 这台机器的系统 TEMP **建不了目录**：`%LOCALAPPDATA%\Temp`、`C:\WINDOWS\Temp`、
# `C:\ProgramData`、用户目录（含 `.cache`）在 `.NET Directory.CreateDirectory` 下
# 一律 `PermissionError: [WinError 5]`。`tempfile` 的候选表在前八个全不可写时，
# 会退到「当前工作目录」——也就是仓库根，于是 `tmp_path` 把状态目录堆在根下：
# 2026-11-05 清掉了 1,261 个 `tmp<8位>` + `pytest-of-Administrator`，共 60 MB。
#
# 解法只有一个：**base temp 必须是可写目录**。本机唯一可写的地方在仓库里，
# 所以把临时区放在仓库内的 `myagi-tmp-<user>/`，每次跑完删掉。
# 它已经在 `.gitignore` 里，且 `tmp_path_retention_policy = "none"` 让 pytest
# 用完即删。
#
# 用法：
#   powershell -File scripts\run_tests.ps1                 # 全量
#   powershell -File scripts\run_tests.ps1 tests\test_kernel_tasks.py -q
param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$PytestArgs = @()
)

$ErrorActionPreference = "Stop"

$repo = Split-Path -Parent $PSScriptRoot
$temp = Join-Path $repo ("myagi-tmp-" + $env:USERNAME)

# 上一次跑剩下没删干净的，先清掉再跑，否则会一直攒。
if (Test-Path $temp) {
    Get-ChildItem $temp -Recurse -Force -File | ForEach-Object { $_.Attributes = "Normal" }
    Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
}
New-Item -ItemType Directory -Force -Path $temp | Out-Null

$env:TMP = $temp
$env:TEMP = $temp

$python = Join-Path $repo ".venv\Scripts\python.exe"
if (-not (Test-Path $python)) {
    throw "找不到 $python"
}

if ($PytestArgs.Count -eq 0) { $PytestArgs = @("tests") }

$code = 0
Push-Location $repo
try {
    & $python -m pytest @PytestArgs
    $code = $LASTEXITCODE
}
finally {
    Pop-Location
    # 无论成败都清：临时区不该留到下一次。
    if (Test-Path $temp) {
        Get-ChildItem $temp -Recurse -Force -File | ForEach-Object { $_.Attributes = "Normal" }
        Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
    }
}

exit $code
