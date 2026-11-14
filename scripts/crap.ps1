# Per-function CRAP from llvm-cov regions + source complexity.
#
#   CRAP(fn) = C^2 * (1-cov)^3 + C
#   Risk(fn) = C^2 * (1-cov)^3        <- 排序用：哪几个函数最该补测试
#
# 门槛判的是另一条不变量：**没有「又复杂又几乎没测」的函数**——
# `C >= MinComplexity` 且 `cov < MinCoverage` 才红。为什么不用 Risk 直接卡：
# Risk 是三次方，一个 500 行的分派表 C=130、覆盖 87% 也永远红，而它不是没测，
# 是长；把 Risk 卡死只会逼人拆文件或改阈值，两条都不涨质量。覆盖率先兜住
# 「有没有测」，CRAP 排序兜住「先补哪一个」。
#
# 函数级，不是文件级。文件级在这份代码上更没意义：`machine.rs` 复杂度总和 500+，
# 要让它低于 25 得把覆盖率做到 95.5%。
#
# 数据源：`cargo llvm-cov --json`（不是 `--summary-only`，那个不带 functions）。
# 复杂度：对函数体所在行数做 `if/match/for/while/loop/&&/||/?` 计数——近似，
# 但对「这个函数有多少条路」足够；闭包算自己的函数，父子各记一次。
#
#   pwsh -File scripts/crap.ps1                          # 自己跑一遍覆盖率再算
#   pwsh -File scripts/crap.ps1 -JsonPath cover.json     # 用已有的 json

param(
    [int]$MinComplexity = 6,
    [double]$MinCoverage = 0.5,
    [int]$Top = 15,
    [string]$JsonPath = "",
    # 默认只排序、不判死（文档 04b §22：CRAP 是排序工具，不是通过条件）。
    # 本地想当门用就加 -Fail。
    [switch]$Fail
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

if (-not $JsonPath) {
    $JsonPath = Join-Path $root "cover.json"
    & cargo llvm-cov -p reassay --lib --json --output-path $JsonPath --quiet
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

$json = Get-Content -Raw -LiteralPath $JsonPath | ConvertFrom-Json
$data = @($json.data)[0]
if (-not $data.functions) {
    Write-Host "crap: $JsonPath has no functions (was it made with --summary-only?)" -ForegroundColor Red
    exit 1
}

$sourceCache = @{}
function Get-SourceLines([string]$Path) {
    if (-not $sourceCache.ContainsKey($Path)) {
        $sourceCache[$Path] = @(Get-Content -LiteralPath $Path)
    }
    return , $sourceCache[$Path]
}

# `#[cfg(test)] mod … { … }` 的行区间：测试函数不是被测对象。
# 花括号按朴素计数匹配（源码里没有字符字面量里的花括号，够用）。
function Get-TestRanges([string]$Text) {
    $ranges = @()
    $lines = $Text -split "`n"
    $i = 0
    while ($i -lt $lines.Length) {
        if ($lines[$i] -match '^#\[cfg\(test\)\]') {
            $start = $i + 1
            $depth = 0
            $opened = $false
            $j = $i
            while ($j -lt $lines.Length) {
                foreach ($ch in $lines[$j].ToCharArray()) {
                    if ($ch -eq '{') { $depth++; $opened = $true }
                    elseif ($ch -eq '}') { $depth-- }
                }
                if ($opened -and $depth -le 0) { break }
                $j++
            }
            $ranges += , @($start, ($j + 1))
            $i = $j + 1
        } else {
            $i++
        }
    }
    return , $ranges
}

function Get-Complexity([string[]]$Lines, [int]$From, [int]$To) {
    $c = 1
    $slice = $Lines[($From - 1)..([Math]::Min($To, $Lines.Length) - 1)] -join "`n"
    foreach ($pat in @('\bif\b', '\bmatch\b', '\bfor\b', '\bwhile\b', '\bloop\b', '&&', '\|\|', '\?')) {
        $c += ([regex]::Matches($slice, $pat)).Count
    }
    return $c
}

$rows = @()
foreach ($fn in @($data.functions)) {
    $file = @($fn.filenames)[0]
    if (-not $file) { continue }
    $norm = $file -replace '\\', '/'
    if ($norm -notmatch '/src/') { continue }
    if (-not (Test-Path -LiteralPath $file)) { continue }

    $regions = @($fn.regions)
    if ($regions.Count -eq 0) { continue }
    # 只算本文件的区域（内联进来的别人的区域不算这个函数的账）。
    $own = @($regions | Where-Object { $_[5] -eq 0 -and $_[7] -eq 0 })
    if ($own.Count -eq 0) { continue }
    $start = ($own | ForEach-Object { $_[0] } | Measure-Object -Minimum).Minimum
    $end = ($own | ForEach-Object { $_[2] } | Measure-Object -Maximum).Maximum
    $covered = @($own | Where-Object { $_[4] -gt 0 }).Count
    $cov = $covered / $own.Count

    $text = Get-Content -Raw -LiteralPath $file
    $ranges = Get-TestRanges $text
    $inTest = $false
    foreach ($r in $ranges) {
        if ($start -ge $r[0] -and $start -le $r[1]) { $inTest = $true; break }
    }
    if ($inTest) { continue }

    $lines = Get-SourceLines $file
    $c = Get-Complexity $lines $start $end
    $risk = [math]::Pow($c, 2) * [math]::Pow(1.0 - $cov, 3)
    $rows += [pscustomobject]@{
        File = Split-Path -Leaf $file
        Line = $start
        C    = $c
        Cov  = [math]::Round($cov, 2)
        Risk = [math]::Round($risk, 2)
    }
}

# 泛型函数会被实例化多次（同文件、同起始行、不同实例）：取覆盖最好的那份，
# 否则没被调用的那份会把一个测过的函数报成 0%。
$merged = @{}
foreach ($row in $rows) {
    # 泛型实例化的同名函数起点也在同一行：按文件+起始行合并。
    $key = "$($row.File)|$($row.Line)"
    if (-not $merged.ContainsKey($key) -or $row.Cov -gt $merged[$key].Cov) {
        $merged[$key] = $row
    }
}
$rows = @($merged.Values)

$bad = @($rows | Where-Object { $_.C -ge $MinComplexity -and $_.Cov -lt $MinCoverage })
$rows | Sort-Object Risk -Descending | Select-Object -First $Top | Format-Table -AutoSize |
    Out-String | Write-Host
Write-Host ("crap functions={0} min_complexity={1} min_coverage={2} below_floor={3}" -f `
        $rows.Count, $MinComplexity, $MinCoverage, $bad.Count)
if ($bad.Count -gt 0) {
    Write-Host "complex and barely covered (add tests or split the function):" -ForegroundColor Yellow
    $bad | Sort-Object Risk -Descending | Format-Table -AutoSize | Out-String | Write-Host
}
if ($Fail -and $bad.Count -gt 0) { exit 1 }
exit 0
