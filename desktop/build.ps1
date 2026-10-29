param([switch]$Release)

$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    $env:PATH = "$env:USERPROFILE\.cargo\bin;$env:PATH"
    $mode = if ($Release) { @() } else { @("--debug") }
    npx tauri build @mode --no-bundle
    $profile = if ($Release) { "release" } else { "debug" }
    $exe = Join-Path $PSScriptRoot "src-tauri\target\$profile\reassay-desktop.exe"

    # DSH 的工作区被标成 Low 完整性；Low 进程创建 WebView2 会 E_ACCESSDENIED。
    # 这不是应用逻辑问题，给二进制改成 Medium 即可。
    icacls $exe /setintegritylevel Medium | Out-Null

    Write-Host "built: $exe"
} finally {
    Pop-Location
}
