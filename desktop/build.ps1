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
    $built = Join-Path $PSScriptRoot "src-tauri\target\$buildProfile\reassay-desktop.exe"
    if (-not (Test-Path -LiteralPath $built)) {
        throw "tauri reported success but exe missing: $built"
    }

    # DSH marks the repo Low IL (OI)(CI). icacls cannot raise a file that still
    # lives under that tree. Stage a copy under LocalAppData (normal Medium
    # location), then relabel -- WebView2 needs Medium or it E_ACCESSDENIED.
    $stageDir = Join-Path $env:LOCALAPPDATA "Reassay\bin"
    New-Item -ItemType Directory -Force -Path $stageDir | Out-Null
    $exe = Join-Path $stageDir "reassay-desktop.exe"
    Copy-Item -Force -LiteralPath $built -Destination $exe
    icacls $exe /setintegritylevel Medium | Out-Null
    if ($LASTEXITCODE -ne 0) {
        throw @"
icacls Medium failed (exit $LASTEXITCODE) on staged copy:
  $exe
Open a normal (non-DSH) PowerShell and run:
  icacls `"$exe`" /setintegritylevel Medium
"@
    }

    # Staged exe lives outside the repo; pin the root for find_root / run.cmd.
    $repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
    Set-Content -Encoding Ascii -Path (Join-Path $stageDir "reassay-root.txt") -Value $repoRoot
    $runCmd = Join-Path $stageDir "run.cmd"
    @(
        "@echo off"
        "set `"REASSAY_ROOT=$repoRoot`""
        "if not defined REASSAY_STATE set `"REASSAY_STATE=%REASSAY_ROOT%\.reassay`""
        "if not defined REASSAY_PATHS set `"REASSAY_PATHS=docs`""
        "start `"`" `"$exe`""
    ) | Set-Content -Encoding Ascii -Path $runCmd

    Write-Host "built:  $built"
    Write-Host "run:    $runCmd"
    Write-Host "exe:    $exe"
} finally {
    Pop-Location
}
