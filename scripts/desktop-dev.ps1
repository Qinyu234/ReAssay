# Start ReAssay desktop (D1/D2): builds model + shell, spawns UI inside the shell.
# Usage: powershell -File ./scripts/desktop-dev.ps1
# External UI: $env:REASSAY_UI_EXTERNAL=1; powershell -File ./scripts/desktop-dev.ps1

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

# Linker/temp often land on C:; keep them on the repo volume when C: is tight.
$tmp = Join-Path $root ".tmp"
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
$env:TEMP = $tmp
$env:TMP = $tmp

Write-Host "Building reassay-model..."
# Keep workspace target separate from the desktop crate target dir.
Remove-Item Env:CARGO_TARGET_DIR -ErrorAction SilentlyContinue
cargo build -p reassay-model
$model = Join-Path $root "target\debug\reassay-model.exe"
if (-not (Test-Path $model)) {
    throw "missing $model (expected workspace target\\debug\\reassay-model.exe)"
}
$env:REASSAY_MODEL_BIN = (Resolve-Path $model).Path

$desktop = Join-Path $root "desktop\src-tauri"
$env:CARGO_TARGET_DIR = Join-Path $desktop "target"
Write-Host "Launching desktop shell (tauri-shell)..."
Set-Location $desktop
cargo run --features tauri-shell
