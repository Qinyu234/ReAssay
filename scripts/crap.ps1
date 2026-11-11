# File-level CRAP from llvm-cov + production-only complexity.
# CRAP = C^2 * (1-cov)^3 + C
# Gate: risk = C^2 * (1-cov)^3  (the uncovered-complexity term). Fail if risk >= RiskLimit.
# Fully covered files have risk≈0 even if C is large (file-level C is coarse).

param(
    [double]$RiskLimit = 25,
    [string]$JsonPath = ""
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

if (-not $JsonPath) {
    $JsonPath = Join-Path $root "cover.json"
    & cargo llvm-cov --json --output-path $JsonPath --summary-only -p reassay --lib
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

$json = Get-Content -Raw -LiteralPath $JsonPath | ConvertFrom-Json
$fileCov = @{}
foreach ($entry in @($json.data)) {
    foreach ($f in @($entry.files)) {
        $path = $f.filename
        if (-not $path) { continue }
        $norm = ($path -replace '\\', '/')
        if ($norm -notmatch '/src/') { continue }
        if ($f.summary -and $f.summary.lines) {
            $fileCov[$norm] = [double]$f.summary.lines.percent / 100.0
        }
    }
}

function Strip-TestModules([string]$Text) {
    # Drop #[cfg(test)] mod … { … } blocks (brace matched).
    $out = New-Object System.Text.StringBuilder
    $i = 0
    while ($i -lt $Text.Length) {
        $idx = $Text.IndexOf('#[cfg(test)]', $i)
        if ($idx -lt 0) {
            [void]$out.Append($Text.Substring($i))
            break
        }
        [void]$out.Append($Text.Substring($i, $idx - $i))
        $brace = $Text.IndexOf('{', $idx)
        if ($brace -lt 0) { break }
        $depth = 0
        $j = $brace
        for (; $j -lt $Text.Length; $j++) {
            if ($Text[$j] -eq '{') { $depth++ }
            elseif ($Text[$j] -eq '}') {
                $depth--
                if ($depth -eq 0) { $j++; break }
            }
        }
        $i = $j
    }
    return $out.ToString()
}

function Get-Complexity([string]$Path) {
    $raw = Get-Content -Raw -LiteralPath $Path
    $text = Strip-TestModules $raw
    $c = 1
    foreach ($pat in @('\bif\b', '\bmatch\b', '\bfor\b', '\bwhile\b', '\bloop\b', '&&', '\|\|', '\?')) {
        $c += ([regex]::Matches($text, $pat)).Count
    }
    return $c
}

$bad = 0
$rows = @()
Get-ChildItem -Path (Join-Path $root "src") -Filter *.rs | ForEach-Object {
    if ($_.Name -eq "main.rs" -or $_.Name -eq "lib.rs") { return }
    $full = $_.FullName
    $cov = 0.0
    $hit = $false
    foreach ($k in $fileCov.Keys) {
        if ($k.EndsWith("/src/$($_.Name)") -or $k.EndsWith("src/$($_.Name)")) {
            $cov = [double]$fileCov[$k]
            $hit = $true
            break
        }
    }
    if (-not $hit) { return }
    $C = Get-Complexity $full
    $gap = 1.0 - $cov
    $risk = [math]::Pow($C, 2) * [math]::Pow($gap, 3)
    $crap = $risk + $C
    $rows += [pscustomobject]@{
        File = $_.Name
        C    = $C
        Cov  = [math]::Round($cov, 3)
        Risk = [math]::Round($risk, 2)
        CRAP = [math]::Round($crap, 2)
    }
    if ($risk -ge $RiskLimit) { $bad++ }
}

$rows | Sort-Object Risk -Descending | Format-Table -AutoSize | Out-String | Write-Host
Write-Host "crap risk_limit=$RiskLimit bad_files=$bad (gate on Risk=C^2*(1-cov)^3)"
if ($bad -gt 0) { exit 1 }
exit 0
