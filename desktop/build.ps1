param([switch]$InstallOnly)

$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    if (-not (Test-Path (Join-Path $PSScriptRoot "node_modules\electron"))) {
        Write-Host "npm install (desktop deps missing)"
        npm install --no-fund --no-audit
        if ($LASTEXITCODE -ne 0) {
            throw "npm install failed (exit $LASTEXITCODE)."
        }
    }
    # npm may block electron's postinstall; fetch the binary if missing.
    $electronExe = Join-Path $PSScriptRoot "node_modules\electron\dist\electron.exe"
    $electronInstall = Join-Path $PSScriptRoot "node_modules\electron\install.js"
    if (-not (Test-Path $electronExe)) {
        if (-not (Test-Path $electronInstall)) {
            throw "electron package missing; run npm install in desktop/."
        }
        Write-Host "fetching Electron binary"
        node $electronInstall
        if ($LASTEXITCODE -ne 0 -or -not (Test-Path $electronExe)) {
            throw "electron binary download failed."
        }
    }
    if ($InstallOnly) {
        Write-Host "deps ready"
        return
    }
    npm start
    if ($LASTEXITCODE -ne 0) {
        throw "electron start failed (exit $LASTEXITCODE)."
    }
} finally {
    Pop-Location
}
