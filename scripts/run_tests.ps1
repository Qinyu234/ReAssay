# 跑测试的入口：先把 TMP/TEMP 指到仓库内一个受管的临时区，再交给 pytest，
# 跑完把临时区整个删掉。
#
# ## 为什么需要它
#
# 这台机器的系统 TEMP **建不了目录**：`%LOCALAPPDATA%\Temp`、`C:\WINDOWS\Temp`、
# `C:\ProgramData`、用户目录（含 `.cache`）在 `Directory.CreateDirectory` 下
# 一律 `PermissionError: [WinError 5]`。`tempfile` 的候选表在前八个全不可写时
# 退到「当前工作目录」= 仓库根，于是 `tmp_path` 把状态目录堆在根下：
# 2026-11-05 清掉了 1,261 个 `tmp<8位>` + `pytest-of-Administrator`，共 60 MB。
#
# 本机唯一可写的地方在仓库里，所以临时区放 `myagi-tmp-<user>/`（已 gitignore）。
#
# ## 为什么清理在这里而不是交给 pytest
#
# `tmp_path_retention_policy = "none"` 只删**每个用例的目录**，`pytest-<n>/` 这一层
# 会留下来（实测：跑完还剩 `pytest-of-Administrator\pytest-0\` 一堆空壳）。
# pytest 自己的清理还有一个硬伤：Windows 上删带只读文件的目录要先改属性，而
# pytest 的 `onerror` 兜底在某些情况下不生效。与其修它的删除路径，不如整个删掉。
#
# 用法：
#   powershell -File scripts\run_tests.ps1                       # 全量
#   powershell -File scripts\run_tests.ps1 tests\test_kernel_tasks.py -q
param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$PytestArgs = @()
)

$ErrorActionPreference = "Stop"

$repo = Split-Path -Parent $PSScriptRoot
$temp = Join-Path $repo ("myagi-tmp-" + $env:USERNAME)

function Remove-TempArea {
    param([string]$Path)
    if (-not (Test-Path $Path)) { return }
    # 只读属性会让 Remove-Item 半途失败，先全部改回 Normal。
    Get-ChildItem $Path -Recurse -Force -File -ErrorAction SilentlyContinue |
        ForEach-Object { $_.Attributes = "Normal" }
    # Windows 上 SQLite 的 -wal/-shm 可能还被上一个进程短暂持有，重试几次。
    foreach ($attempt in 1..5) {
        Remove-Item $Path -Recurse -Force -ErrorAction SilentlyContinue
        if (-not (Test-Path $Path)) { return }
        Start-Sleep -Milliseconds 300
    }
    if (Test-Path $Path) {
        Write-Warning "临时区没删干净：$Path（下次跑之前会再删一次）"
    }
}

Remove-TempArea -Path $temp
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
    # 无论成败都清：临时区不该跨次留存。
    Remove-TempArea -Path $temp
}

exit $code
