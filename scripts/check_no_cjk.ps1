# check_no_cjk.ps1 — ban Chinese/CJK text repo-wide. Sole exemption: README_zh.md.
# Scans git-tracked + untracked non-ignored files; skips noise dirs. ASCII `\uXXXX` escapes are OK.
param([string]$Root = (Split-Path $PSScriptRoot -Parent))

$cjk = '[\u3400-\u4DBF\u4E00-\u9FFF\uF900-\uFAFF\u3000-\u303F\uFF00-\uFFEF]'
$noise = @('.git', '.tmp', 'node_modules', 'dist', '.tools', 'test-results', 'coverage', 'bin', 'obj')

$files = @(git -C $Root ls-files --cached --others --exclude-standard 2>$null)
if ($LASTEXITCODE -ne 0) { Write-Host "no-cjk: git ls-files failed"; exit 1 }

$bad = @()
foreach ($rel in $files) {
  $norm = ($rel -replace '\\', '/')
  if ([string]::IsNullOrWhiteSpace($norm)) { continue }
  if ([System.IO.Path]::GetFileName($norm) -eq 'README_zh.md') { continue }

  $skip = $false
  foreach ($n in $noise) {
    if ($norm -eq $n -or $norm.StartsWith("$n/") -or $norm.Contains("/$n/") -or $norm.EndsWith("/$n")) { $skip = $true; break }
  }
  if ($skip) { continue }

  $path = Join-Path $Root $norm
  if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { continue }

  $text = $null
  try { $text = [System.IO.File]::ReadAllText($path) } catch { continue }
  if ($text -match $cjk) { $bad += $norm }
}

if ($bad.Count -gt 0) {
  Write-Host "no-cjk: CJK found in:"
  foreach ($b in $bad) { Write-Host $b }
  exit 1
}
Write-Host "no-cjk: clean"
exit 0
