





[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'


$root = $PSScriptRoot
while ($null -ne $root) {
    if (Test-Path -LiteralPath (Join-Path $root 'go/go.mod') -PathType Leaf) {
        break
    }
    $parent = Split-Path -Parent $root
    if ([string]::IsNullOrEmpty($parent) -or $parent -eq $root) {
        $root = $null
        break
    }
    $root = $parent
}

if ($null -eq $root) {
    Write-Host '一致性检查：FAIL'
    Write-Host '    找不到仓库根：从脚本位置向上没有包含 go/go.mod 的目录。'
    exit 1
}

$goDir = Join-Path $root 'go'
$exitCode = 1
Push-Location -LiteralPath $goDir
try {
    & go test ./gate -count=1
    $exitCode = $LASTEXITCODE
}
finally {
    Pop-Location
}

if ($exitCode -eq 0) {
    Write-Host '一致性检查：PASS'
    exit 0
}

Write-Host '一致性检查：FAIL'
Write-Host '    详见上方 go test 的输出（每条失败都带 文件 / 期望 / 实际 / 怎么修）。'
exit $exitCode
