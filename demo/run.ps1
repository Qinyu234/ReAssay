#!/usr/bin/env pwsh
$ErrorActionPreference = "Stop"

$repo = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot ".."))
$worldRoot = [System.IO.Path]::GetFullPath((Join-Path $repo ".tmp\langdemo\world"))
$tmpRoot = [System.IO.Path]::GetFullPath((Join-Path $repo ".tmp"))
$tmpPrefix = $tmpRoot.TrimEnd([System.IO.Path]::DirectorySeparatorChar) + [System.IO.Path]::DirectorySeparatorChar
if (-not $worldRoot.StartsWith($tmpPrefix, [System.StringComparison]::OrdinalIgnoreCase)) {
    throw "world path escapes repo .tmp: $worldRoot"
}
if ([System.IO.Path]::GetFileName($worldRoot) -ne "world") {
    throw "unexpected world leaf: $worldRoot"
}

$vcvars = "C:\Program Files (x86)\Microsoft Visual Studio\2022\BuildTools\VC\Auxiliary\Build\vcvars64.bat"
if (-not (Test-Path -LiteralPath $vcvars)) {
    throw "vcvars64.bat not found: $vcvars"
}
$envLines = & cmd.exe /d /c "call `"$vcvars`" >nul 2>&1 && set"
if ($LASTEXITCODE -ne 0) {
    throw "failed to import MSVC environment"
}
foreach ($line in $envLines) {
    $parts = $line -split "=", 2
    if ($parts.Count -eq 2 -and $parts[0] -ne "") {
        [System.Environment]::SetEnvironmentVariable($parts[0], $parts[1], "Process")
    }
}
if (-not (Get-Command cl.exe -ErrorAction SilentlyContinue)) {
    throw "cl.exe is not available after importing MSVC environment"
}
if (-not (Get-Command uv.exe -ErrorAction SilentlyContinue)) {
    throw "uv.exe is not available"
}
$python312 = (& uv.exe python find 3.12 2>$null | Select-Object -First 1)
if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($python312)) {
    throw "Python 3.12 is not available through uv"
}
$env:UV_PYTHON = $python312.Trim()
$env:UV_CACHE_DIR = Join-Path $repo ".tmp\langdemo\uv-cache"

if (Test-Path -LiteralPath $worldRoot) {
    Remove-Item -LiteralPath $worldRoot -Recurse -Force
}
New-Item -ItemType Directory -Path $worldRoot -Force | Out-Null

$goRoot = Join-Path $repo "go"
$code = 1
Push-Location $goRoot
try {
    & go build -o .tmp/langdemo/langdemo.exe ./.tmp/langdemo
    if ($LASTEXITCODE -eq 0) {
        & .\.tmp\langdemo\langdemo.exe -world ..\.tmp\langdemo\world -out ..\demo
        $code = $LASTEXITCODE
    }
}
finally {
    Pop-Location
}
if ($code -ne 0) {
    exit $code
}

$languageRoot = Join-Path $repo "demo\languages"
if (Test-Path -LiteralPath $languageRoot) {
    Remove-Item -LiteralPath $languageRoot -Recurse -Force
}
New-Item -ItemType Directory -Path $languageRoot -Force | Out-Null
$languageFiles = @{
    "go" = @("go.mod", "wordcount.go", "wordcount_test.go", "main.go")
    "ts" = @("app.ts")
    "rust" = @("main.rs")
    "java" = @("Main.java")
    "python" = @("app.py")
    "c" = @("app.c")
}
foreach ($lang in @("go", "ts", "rust", "java", "python", "c")) {
    $destination = Join-Path $languageRoot $lang
    New-Item -ItemType Directory -Path $destination -Force | Out-Null
    foreach ($name in $languageFiles[$lang]) {
        $source = Join-Path $worldRoot (Join-Path $lang $name)
        if (-not (Test-Path -LiteralPath $source)) {
            throw "missing generated source: $source"
        }
        Copy-Item -LiteralPath $source -Destination (Join-Path $destination $name)
    }
}

Write-Output "demo completed: $worldRoot"
exit 0
