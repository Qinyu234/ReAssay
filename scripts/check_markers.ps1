# check_markers.ps1 — style.md §4/§7: markers-only comments + CLEANUP expiry.
# Exit 1 on any violation. Scans .go/.ts/.tsx under backend/, app/ (excluding generated/vendor/fixtures).
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$markerOk = '^\s*(//|/\*)\s*(CLEANUP|TODO|FIXME|HACK|SAFETY)(\(|:)'
$goDirective = '^\s*//go:[a-z]'
$generated = 'Code generated .* DO NOT EDIT'
$violations = @()
$expired = @()
$deadline = (Get-Date).AddDays(-60)

$files = Get-ChildItem -Recurse -File -Include *.go,*.ts,*.tsx -Path "$root/backend","$root/app" -ErrorAction SilentlyContinue
$filtered = @()
foreach ($f in $files) {
  if ($f.FullName -notmatch 'node_modules|_generated\.go|\.pb\.go|dist[\\/]|[\\/]fixtures[\\/]|testdata[\\/]') {
    $filtered += $f
  }
}

foreach ($f in $filtered) {
  $isGenerated = $false
  $lineNo = 0
  foreach ($line in Get-Content $f.FullName -ErrorAction SilentlyContinue) {
    $lineNo++
    if ($lineNo -le 3 -and $line -match $generated) { $isGenerated = $true }
    if ($isGenerated) { continue }
    if ($line -match '^\s*//' -or $line -match '^\s*/\*') {
      if ($line -match $goDirective) { continue }
      if ($line -notmatch $markerOk) {
        $violations += "$($f.FullName):$lineNo narrative comment banned: $($line.Trim().Substring(0, [Math]::Min(60, $line.Trim().Length)))"
      }
    }
    if ($line -match '//\s*CLEANUP\([^,]+,\s*(\d{4}-\d{2}-\d{2})\)') {
      $d = [datetime]::ParseExact($Matches[1], 'yyyy-MM-dd', $null)
      if ($d -lt $deadline) { $expired += "$($f.FullName):$lineNo CLEANUP expired (>60d): $($Matches[1])" }
    }
    if ($line -match '//\s*(TODO|FIXME|HACK)\(' -and $line -notmatch '\(\S+,\s*\d{4}-\d{2}-\d{2}\)') {
      $violations += "$($f.FullName):$lineNo marker missing owner+date: $($line.Trim().Substring(0, [Math]::Min(60, $line.Trim().Length)))"
    }
  }
}

if ($violations.Count -or $expired.Count) {
  $all = $violations + $expired
  foreach ($item in $all) { Write-Host $item }
  Write-Host "MARKER GATE FAILED: $($violations.Count) banned comments/markers, $($expired.Count) expired CLEANUPs"
  exit 1
}
Write-Host "marker gate OK ($($filtered.Count) files)"
