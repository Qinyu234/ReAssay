








param(
    [Parameter(Mandatory = $true)][string]$Url,
    [Parameter(Mandatory = $true)][string]$Out,
    [int]$Width = 1600,
    [int]$Height = 1000,
    [int]$WaitMs = 6000
)

$ErrorActionPreference = 'Stop'
$edge = 'C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe'
if (-not (Test-Path $edge)) { throw "找不到 Edge: $edge" }

$dir = Split-Path -Parent $Out
if ($dir) { New-Item -ItemType Directory -Force -Path $dir | Out-Null }
$abs = [System.IO.Path]::GetFullPath((Join-Path (Get-Location) $Out))


$profile = Join-Path $env:TEMP ("edge-shot-" + [guid]::NewGuid().ToString('N'))
try {
    
    $proc = Start-Process -FilePath $edge -PassThru -WindowStyle Hidden -ArgumentList @(
        '--headless=old', '--disable-gpu', '--no-sandbox', '--hide-scrollbars',
        "--user-data-dir=$profile", "--window-size=$Width,$Height",
        "--virtual-time-budget=$WaitMs", "--screenshot=$abs", $Url
    )
    if (-not $proc.WaitForExit(60000)) {
        $proc.Kill()
        Write-Output "failed $abs（edge 超时 60s）"
        exit 1
    }
}
finally {
    Remove-Item -Recurse -Force $profile -ErrorAction SilentlyContinue
}

if (Test-Path $abs) {
    $size = (Get-Item $abs).Length
    Write-Output "ok $abs ($size bytes)"
}
else {
    Write-Output "failed $abs"
    exit 1
}
