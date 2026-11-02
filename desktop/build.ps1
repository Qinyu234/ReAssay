param([switch]$Release)

$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    $env:PATH = "$env:USERPROFILE\.cargo\bin;$env:PATH"

    # node_modules is gitignored; first build must install @tauri-apps/cli.
    if (-not (Test-Path (Join-Path $PSScriptRoot "node_modules\@tauri-apps\cli"))) {
        Write-Host "npm install (desktop deps missing)"
        npm install --no-fund --no-audit
        if ($LASTEXITCODE -ne 0) {
            throw "npm install failed (exit $LASTEXITCODE)."
        }
    }

    # Keep $mode as an array: `if { @("--debug") }` collapses to a String and
    # splat would split it character-by-character.
    $mode = @()
    if (-not $Release) { $mode += "--debug" }
    npx tauri build @mode --no-bundle
    if ($LASTEXITCODE -ne 0) {
        throw "tauri build failed (exit $LASTEXITCODE); no bundle produced."
    }
    # Do not name this $profile -- that shadows PowerShell's automatic $PROFILE.
    $buildProfile = if ($Release) { "release" } else { "debug" }
    $exe = Join-Path $PSScriptRoot "src-tauri\target\$buildProfile\reassay-desktop.exe"
    if (-not (Test-Path -LiteralPath $exe)) {
        throw "tauri reported success but exe missing: $exe"
    }

    # Workspace may be Low IL (DSH); Low processes cannot create WebView2
    # (E_ACCESSDENIED). Relabel the exe to Medium -- not an app-logic fix.
    icacls $exe /setintegritylevel Medium
    if ($LASTEXITCODE -ne 0) {
        Write-Warning "icacls Medium failed (exit $LASTEXITCODE); WebView2 may E_ACCESSDENIED under Low IL. Run elevated or from a Medium shell: icacls `"$exe`" /setintegritylevel Medium"
    }

    Write-Host "built: $exe"
} finally {
    Pop-Location
}
