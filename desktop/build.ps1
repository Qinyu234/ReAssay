param([switch]$Release)

$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    $env:PATH = "$env:USERPROFILE\.cargo\bin;$env:PATH"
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

    # Workspace may be Low IL (DSH); Low processes cannot create WebView2
    # (E_ACCESSDENIED). Relabel the exe to Medium -- not an app-logic fix.
    icacls $exe /setintegritylevel Medium | Out-Null

    Write-Host "built: $exe"
} finally {
    Pop-Location
}
