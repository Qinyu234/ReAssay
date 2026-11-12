# Build Windows NSIS installer (D3). Requires: WebView2, VS Build Tools, tauri-cli v2.
# Usage: powershell -File ./scripts/desktop-bundle.ps1

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

$tmp = Join-Path $root ".tmp"
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
$env:TEMP = $tmp
$env:TMP = $tmp

Write-Host "Release-building reassay-model sidecar..."
Remove-Item Env:CARGO_TARGET_DIR -ErrorAction SilentlyContinue
cargo build -p reassay-model --release
$src = Join-Path $root "target\release\reassay-model.exe"
$destDir = Join-Path $root "desktop\src-tauri\binaries"
New-Item -ItemType Directory -Force -Path $destDir | Out-Null
$triple = (rustc -vV | Select-String "host:").ToString().Split()[-1]
$dest = Join-Path $destDir "reassay-model-$triple.exe"
Copy-Item $src $dest -Force
Write-Host "Sidecar -> $dest"

if (-not (Get-Command cargo-tauri -ErrorAction SilentlyContinue)) {
    Write-Host "Installing tauri-cli ^2..."
    cargo install tauri-cli --version "^2" --locked
}

$desktop = Join-Path $root "desktop\src-tauri"
$env:CARGO_TARGET_DIR = Join-Path $desktop "target"
Set-Location $desktop
# Merge sidecar into config only for bundle (dev builds omit externalBin).
$env:TAURI_CONFIG = '{"bundle":{"externalBin":["binaries/reassay-model"]}}'
Write-Host "tauri build (nsis)..."
cargo tauri build --features tauri-shell
Write-Host "Artifacts under desktop\src-tauri\target\release\bundle\nsis\"
Write-Host "Sidecar is expected beside the installed app as reassay-model.exe (externalBin)."
