param([switch]$Release)

$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    $env:PATH = "$env:USERPROFILE\.cargo\bin;$env:PATH"
    # 注意：`@("--debug")` 经 if 输出会被展开成 String，@mode 会按字符拆参数。
    # 用 += 保持数组，别写成 `$mode = if (...) { @(...) }`。
    $mode = @()
    if (-not $Release) { $mode += "--debug" }
    npx tauri build @mode --no-bundle
    if ($LASTEXITCODE -ne 0) {
        throw "tauri build 失败（exit $LASTEXITCODE）；没有生成安装产物。"
    }
    $profile = if ($Release) { "release" } else { "debug" }
    $exe = Join-Path $PSScriptRoot "src-tauri\target\$profile\reassay-desktop.exe"

    # DSH 的工作区被标成 Low 完整性；Low 进程创建 WebView2 会 E_ACCESSDENIED。
    # 这不是应用逻辑问题，给二进制改成 Medium 即可。
    icacls $exe /setintegritylevel Medium | Out-Null

    Write-Host "built: $exe"
} finally {
    Pop-Location
}
