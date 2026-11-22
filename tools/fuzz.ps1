#requires -Version 7.0
<#
.SYNOPSIS
    跑 Go 原生 fuzz（回归用短跑，不是证明）。
.DESCRIPTION
    从仓库根运行：
        pwsh -File tools/fuzz.ps1
        pwsh -File tools/fuzz.ps1 -Fuzztime 30s
        pwsh -File tools/fuzz.ps1 -Target FuzzParseScript -Fuzztime 60s
    每个目标单独跑 `go test ./<pkg> -run '^$' -fuzz '^<name>$' -fuzztime ...`；
    任一失败立即退出 1。成功的短跑不写语料；失败语料由 Go 自己落到 testdata/fuzz。
#>
param(
    [string[]]$Target = @(),
    [string]$Fuzztime = "20s"
)

$ErrorActionPreference = 'Stop'

$repo = $PSScriptRoot
for ($i = 0; $i -lt 8; $i++) {
    if (Test-Path -LiteralPath (Join-Path $repo 'go\go.mod')) { break }
    $parent = Split-Path -Parent $repo
    if (-not $parent -or $parent -eq $repo) { throw "找不到仓库根（从 $PSScriptRoot 向上没有 go/go.mod）" }
    $repo = $parent
}
$go = Join-Path $repo 'go'

$targets = @(
    @{ Name = 'FuzzParseScript'; Pkg = './bash' },
    @{ Name = 'FuzzResolvePath'; Pkg = './world' },
    @{ Name = 'FuzzSpliceOp';    Pkg = './world' },
    @{ Name = 'FuzzWireDecode';  Pkg = './llm' }
)
if ($Target.Count -gt 0) {
    $wanted = @($Target)
    $targets = @($targets | Where-Object { $wanted -contains $_.Name })
    if ($targets.Count -ne $wanted.Count) {
        throw "未知 fuzz 目标：$($wanted -join ', ')。可选：FuzzParseScript / FuzzResolvePath / FuzzSpliceOp / FuzzWireDecode"
    }
}

Push-Location $go
try {
    $failed = @()
    foreach ($item in $targets) {
        Write-Output "== $($item.Name) ($($item.Pkg), $Fuzztime)"
        & go test $item.Pkg -run '^$' -fuzz "^$($item.Name)$" -fuzztime $Fuzztime
        if ($LASTEXITCODE -ne 0) { $failed += $item.Name }
    }
} finally {
    Pop-Location
}

if ($failed.Count -gt 0) {
    Write-Output "FUZZ: FAIL $($failed -join ', ')"
    exit 1
}
Write-Output "FUZZ: PASS（$($targets.Count) 个目标，每个 $Fuzztime；这只说明运行期内没崩，不证明正确）"
exit 0
