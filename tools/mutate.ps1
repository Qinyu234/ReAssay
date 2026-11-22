#requires -Version 7.0
<#
.SYNOPSIS
    确定性变异测试器（只改 .tmp/mutation/work 下的 go/ 副本）。

.DESCRIPTION
    从仓库根运行：

        pwsh -File tools/mutate.ps1 -MaxMutants 40

    流程：
      1. 把 go/ 复制到 .tmp/mutation/work/go（排除 .reassay / .tmp）；
      2. 在副本里 go build ./... 与基线测试；
      3. 对四个语义关键文件生成确定性变异体（比较、布尔取反、整数常量、return）；
      4. 按文件/算子分层抽样，逐个还原式改副本、跑对应包的定向测试；
      5. 写 .tmp/mutation/report.md 与 report.json，清理副本（保留报告与缓存）。

    绝不修改主工作树的 go/，也不执行任何 git 命令。
#>
[CmdletBinding()]
param(
    # 目标变异体数量。为满足“30-50 个、四类算子齐全”，会夹在 [30,50]。
    [ValidateRange(1, 500)]
    [int]$MaxMutants = 40,

    # 保留副本与日志，便于排查（默认结束后删除 work/）。
    [switch]$KeepWork,

    # 只生成候选并打印统计，不复制、不跑测试。
    [switch]$ListOnly
)

Set-StrictMode -Version 2.0
$ErrorActionPreference = 'Stop'

# ---------------------------------------------------------------------------
# 路径与常量
# ---------------------------------------------------------------------------

function Write-Utf8File {
    param([string]$Path, [string]$Text)
    $parent = [IO.Path]::GetDirectoryName($Path)
    if ($parent -and -not (Test-Path -LiteralPath $parent)) {
        [void][IO.Directory]::CreateDirectory($parent)
    }
    [IO.File]::WriteAllText($Path, $Text, [Text.UTF8Encoding]::new($false))
}

function Find-RepoRoot {
    $dir = $PSScriptRoot
    for ($i = 0; $i -lt 8; $i++) {
        if (Test-Path -LiteralPath (Join-Path $dir 'go\go.mod')) { return $dir }
        $parent = [IO.Path]::GetDirectoryName($dir)
        if (-not $parent -or $parent -eq $dir) { break }
        $dir = $parent
    }
    throw "找不到仓库根（从 $PSScriptRoot 向上没有 go/go.mod）。"
}

$RepoRoot = Find-RepoRoot
$OutputRoot = Join-Path $RepoRoot '.tmp\mutation'
$WorkRoot = Join-Path $OutputRoot 'work'
$GoDir = Join-Path $WorkRoot 'go'
$Gocache = Join-Path $OutputRoot 'gocache'
$LogRoot = Join-Path $WorkRoot 'logs'
$ReportMd = Join-Path $OutputRoot 'report.md'
$ReportJson = Join-Path $OutputRoot 'report.json'

$FileOrder = @(
    'world/instruction.go',
    'world/path.go',
    'kernel/kernel.go',
    'hlc/hlc.go'
)
$OpOrder = @('comparison', 'boolean_negation', 'integer_constant', 'return_value')
$OpHuman = @{
    'comparison'       = '比较运算替换'
    'boolean_negation' = '布尔取反'
    'integer_constant' = '整数常量 ±1'
    'return_value'     = 'return 值替换'
}
$TimeoutSeconds = 120
$TargetMutants = [Math]::Min([Math]::Max($MaxMutants, 30), 50)

$script:Utf8NoBom = [Text.UTF8Encoding]::new($false)
$script:GoExe = (Get-Command go -ErrorAction Stop).Source
$script:Candidates = [Collections.Generic.List[object]]::new()
$script:FileInfo = @{}

# 可选的人工等价性说明：tools/mutate/equivalence-notes.json
$script:Notes = @{}
$notesPath = Join-Path $PSScriptRoot 'mutate\equivalence-notes.json'
if (Test-Path -LiteralPath $notesPath) {
    try {
        $noteObj = Get-Content -LiteralPath $notesPath -Raw -Encoding utf8 | ConvertFrom-Json
        $mutantsProp = $noteObj.PSObject.Properties['mutants']
        if ($mutantsProp) {
            foreach ($p in $mutantsProp.Value.PSObject.Properties) {
                $script:Notes[$p.Name] = $p.Value
            }
        }
    }
    catch {
        Write-Warning "读取 equivalence-notes.json 失败，忽略：$($_.Exception.Message)"
    }
}

function Get-MutationNoteKey {
    param($Mutant)
    return ('{0}|{1}|{2}|{3}>{4}' -f $Mutant.File, $Mutant.Line, $Mutant.Operator,
        $Mutant.Original, $Mutant.Mutated)
}

# ---------------------------------------------------------------------------
# Go 词法遮罩：把字符串、rune、注释替换成等长空格，保留列号
# ---------------------------------------------------------------------------

function Get-MaskedLines {
    param([string[]]$Lines)

    $result = [Collections.Generic.List[string]]::new()
    $inBlock = $false
    $inRaw = $false
    $backtick = [char]96
    $dquote = [char]34
    $squote = [char]39
    $backslash = [char]92

    foreach ($line in $Lines) {
        $n = $line.Length
        $src = $line.ToCharArray()
        $masked = New-Object 'char[]' $n
        [Array]::Copy($src, $masked, $n)
        $i = 0
        while ($i -lt $n) {
            if ($inBlock) {
                if ($i + 1 -lt $n -and $src[$i] -eq '*' -and $src[$i + 1] -eq '/') {
                    $masked[$i] = ' '; $masked[$i + 1] = ' '; $i += 2; $inBlock = $false
                }
                else {
                    $masked[$i] = ' '; $i++
                }
                continue
            }
            if ($inRaw) {
                if ($src[$i] -eq $backtick) { $masked[$i] = ' '; $inRaw = $false }
                else { $masked[$i] = ' ' }
                $i++
                continue
            }

            $c = $src[$i]
            if ($c -eq '/' -and $i + 1 -lt $n -and $src[$i + 1] -eq '/') {
                for ($j = $i; $j -lt $n; $j++) { $masked[$j] = ' ' }
                break
            }
            elseif ($c -eq '/' -and $i + 1 -lt $n -and $src[$i + 1] -eq '*') {
                $masked[$i] = ' '; $masked[$i + 1] = ' '; $i += 2; $inBlock = $true
            }
            elseif ($c -eq $dquote) {
                $masked[$i] = ' '; $i++
                while ($i -lt $n) {
                    if ($src[$i] -eq $backslash) {
                        $masked[$i] = ' '
                        if ($i + 1 -lt $n) { $masked[$i + 1] = ' ' }
                        $i += 2
                    }
                    elseif ($src[$i] -eq $dquote) { $masked[$i] = ' '; $i++; break }
                    else { $masked[$i] = ' '; $i++ }
                }
            }
            elseif ($c -eq $squote) {
                $masked[$i] = ' '; $i++
                while ($i -lt $n) {
                    if ($src[$i] -eq $backslash) {
                        $masked[$i] = ' '
                        if ($i + 1 -lt $n) { $masked[$i + 1] = ' ' }
                        $i += 2
                    }
                    elseif ($src[$i] -eq $squote) { $masked[$i] = ' '; $i++; break }
                    else { $masked[$i] = ' '; $i++ }
                }
            }
            elseif ($c -eq $backtick) {
                $masked[$i] = ' '; $i++; $inRaw = $true
            }
            else { $i++ }
        }
        $result.Add([string]::new($masked))
    }
    return , $result.ToArray()
}

# ---------------------------------------------------------------------------
# 变异体生成
# ---------------------------------------------------------------------------

function Add-MutantCandidate {
    param(
        [string]$File,
        [int]$Line,
        [int]$Col,
        [string]$Operator,
        [string]$Original,
        [string]$Mutated,
        [string]$MutatedLine,
        [int]$DeltaOrder = 0,
        [string]$Context = ''
    )
    $script:Candidates.Add([pscustomobject]@{
            File        = $File
            Line        = $Line
            Column      = $Col
            Operator    = $Operator
            Original    = $Original
            Mutated     = $Mutated
            MutatedLine = $MutatedLine
            DeltaOrder  = $DeltaOrder
            Context     = $Context
        })
}

function Replace-AtText {
    param([string]$Line, [int]$ZeroIndex, [int]$Length, [string]$Replacement)
    return $Line.Substring(0, $ZeroIndex) + $Replacement + $Line.Substring($ZeroIndex + $Length)
}

function Get-ComparisonCandidates {
    param([string]$Rel, [string[]]$Lines, [string[]]$Masked)

    for ($li = 0; $li -lt $Lines.Count; $li++) {
        $line = $Lines[$li]
        $mk = $Masked[$li]
        $n = $mk.Length
        for ($i = 0; $i -lt $n; $i++) {
            $c = $mk[$i]
            $next = if ($i + 1 -lt $n) { $mk[$i + 1] } else { [char]0 }

            if ($c -eq '=' -and $next -eq '=') {
                Add-MutantCandidate -File $Rel -Line ($li + 1) -Col ($i + 1) -Operator 'comparison' `
                    -Original '==' -Mutated '!=' -MutatedLine (Replace-AtText $line $i 2 '!=') `
                    -Context $line.Trim()
                $i++
                continue
            }
            if ($c -eq '!' -and $next -eq '=') {
                Add-MutantCandidate -File $Rel -Line ($li + 1) -Col ($i + 1) -Operator 'comparison' `
                    -Original '!=' -Mutated '==' -MutatedLine (Replace-AtText $line $i 2 '==') `
                    -Context $line.Trim()
                $i++
                continue
            }
            if ($c -eq '<') {
                if ($next -eq '=') {
                    Add-MutantCandidate -File $Rel -Line ($li + 1) -Col ($i + 1) -Operator 'comparison' `
                        -Original '<=' -Mutated '<' -MutatedLine (Replace-AtText $line $i 2 '<') `
                        -Context $line.Trim()
                    $i++
                    continue
                }
                # 跳过 <<、<-、chan<- 等非比较用法
                if ($next -eq '<' -or $next -eq '-' -or $next -eq '=') { continue }
                if ($i -gt 0 -and $mk[$i - 1] -eq '-') { continue }
                Add-MutantCandidate -File $Rel -Line ($li + 1) -Col ($i + 1) -Operator 'comparison' `
                    -Original '<' -Mutated '<=' -MutatedLine (Replace-AtText $line $i 1 '<=') `
                    -Context $line.Trim()
                continue
            }
            if ($c -eq '>') {
                if ($next -eq '=') {
                    Add-MutantCandidate -File $Rel -Line ($li + 1) -Col ($i + 1) -Operator 'comparison' `
                        -Original '>=' -Mutated '>' -MutatedLine (Replace-AtText $line $i 2 '>') `
                        -Context $line.Trim()
                    $i++
                    continue
                }
                if ($next -eq '>' -or $next -eq '=') { continue }
                if ($i -gt 0 -and $mk[$i - 1] -eq '-') { continue }
                Add-MutantCandidate -File $Rel -Line ($li + 1) -Col ($i + 1) -Operator 'comparison' `
                    -Original '>' -Mutated '>=' -MutatedLine (Replace-AtText $line $i 1 '>=') `
                    -Context $line.Trim()
                continue
            }
        }
    }
}

function Get-BooleanNegationCandidates {
    param([string]$Rel, [string[]]$Lines, [string[]]$Masked)

    # 只认单行、以 { 结尾的 if；支持 `} else if`。条件整体包进 !(...)，
    # 避免 &&/|| 优先级把 ! 吃掉；带 ; 的 init 语句直接跳过。
    $rx = [regex]::new('^(\s*(?:\}\s*else\s+)?if)\s+(.+?)\s*\{\s*$')
    for ($li = 0; $li -lt $Lines.Count; $li++) {
        $mk = $Masked[$li]
        $m = $rx.Match($mk)
        if (-not $m.Success) { continue }

        $condMasked = $m.Groups[2].Value
        if ($condMasked.Contains(';') -or $condMasked.Contains('{') -or $condMasked.Contains('}')) { continue }
        if ($condMasked.Trim().StartsWith('!')) { continue }

        $idx = $m.Groups[2].Index
        $len = $m.Groups[2].Length
        $line = $Lines[$li]
        $condRaw = $line.Substring($idx, $len)
        if ([string]::IsNullOrWhiteSpace($condRaw)) { continue }
        if ($condRaw.TrimStart().StartsWith('!')) { continue }
        if ($condRaw.Contains('//') -or $condRaw.Contains('/*')) { continue }

        $mutLine = $line.Substring(0, $idx) + '!(' + $condRaw + ')' + $line.Substring($idx + $len)
        Add-MutantCandidate -File $Rel -Line ($li + 1) -Col ($idx + 1) -Operator 'boolean_negation' `
            -Original $condRaw -Mutated ('!(' + $condRaw + ')') -MutatedLine $mutLine `
            -Context $line.Trim()
    }
}

function Get-IntegerCandidates {
    param([string]$Rel, [string[]]$Lines, [string[]]$Masked)

    $numRx = [regex]::new('(?<![\w.])[0-9][0-9_]*(?![\w.])')
    for ($li = 0; $li -lt $Lines.Count; $li++) {
        $mk = $Masked[$li]
        if ($mk.Length -eq 0) { continue }
        # 高风险位置：数组长度/下标/切片、make 的容量参数。
        if ($mk.Contains('[') -or $mk.Contains(']')) { continue }
        if ($mk -match '\bmake\s*\(') { continue }
        if ($mk -match '^\s*$') { continue }

        $line = $Lines[$li]
        foreach ($m in $numRx.Matches($mk)) {
            $tok = $m.Value
            $digits = $tok.Replace('_', '')
            $val = [long]0
            if (-not [long]::TryParse($digits, [ref]$val)) { continue }
            # 0 / 1 是初始化、布尔式边界，改动风险高且多为等价，跳过。
            if ($val -le 1) { continue }
            if ($val -ge [long]::MaxValue - 1) { continue }

            foreach ($delta in @(1, -1)) {
                $newVal = $val + $delta
                $newTok = $newVal.ToString([Globalization.CultureInfo]::InvariantCulture)
                $mutLine = Replace-AtText $line $m.Index $tok.Length $newTok
                Add-MutantCandidate -File $Rel -Line ($li + 1) -Col ($m.Index + 1) -Operator 'integer_constant' `
                    -Original $tok -Mutated $newTok -MutatedLine $mutLine -DeltaOrder ($(if ($delta -eq 1) { 1 } else { 2 })) `
                    -Context $line.Trim()
            }
        }
    }
}

function Get-FunctionRanges {
    param([string[]]$Masked)

    $ranges = [Collections.Generic.List[object]]::new()
    $depth = 0
    $start = -1
    $sawOpen = $false

    for ($i = 0; $i -lt $Masked.Count; $i++) {
        $mk = $Masked[$i]
        if ($start -lt 0 -and $depth -eq 0 -and $mk -match '^func\b') {
            $start = $i
            $sawOpen = $false
        }
        if ($start -ge 0) {
            $opens = 0
            $closes = 0
            foreach ($ch in $mk.ToCharArray()) {
                if ($ch -eq '{') { $opens++ }
                elseif ($ch -eq '}') { $closes++ }
            }
            if ($opens -gt 0) { $sawOpen = $true }
            $depth += $opens - $closes
            if ($sawOpen -and $depth -eq 0) {
                $ranges.Add([pscustomobject]@{ Start = $start; End = $i })
                $start = -1
                $sawOpen = $false
            }
        }
    }
    return , $ranges.ToArray()
}

function Get-ReturnCandidates {
    param([string]$Rel, [string[]]$Lines, [string[]]$Masked)

    $ranges = Get-FunctionRanges -Masked $Masked
    $returnRx = [regex]::new('^(\s*)return\s+(nil|err)\s*$')

    foreach ($range in $ranges) {
        $funcText = ($Masked[$range.Start..$range.End]) -join "`n"
        if ($funcText -notmatch '\berr\b') { continue }

        for ($li = $range.Start; $li -le $range.End; $li++) {
            $mk = $Masked[$li]
            $m = $returnRx.Match($mk)
            if (-not $m.Success) { continue }
            $value = $m.Groups[2].Value
            $newValue = if ($value -eq 'nil') { 'err' } else { 'nil' }
            $idx = $m.Groups[2].Index
            $len = $m.Groups[2].Length
            $mutLine = Replace-AtText $Lines[$li] $idx $len $newValue
            Add-MutantCandidate -File $Rel -Line ($li + 1) -Col ($idx + 1) -Operator 'return_value' `
                -Original $value -Mutated $newValue -MutatedLine $mutLine -Context $Lines[$li].Trim()
        }
    }
}

# ---------------------------------------------------------------------------
# 采样：保证四类算子都有、每个文件都有，再按文件轮转填满
# ---------------------------------------------------------------------------

function Select-Mutants {
    param([object[]]$Candidates, [int]$Target)

    $selected = [Collections.Generic.List[object]]::new()
    $selectedKeys = [Collections.Generic.HashSet[string]]::new()

    function Add-Selected($c) {
        $key = '{0}|{1}|{2}|{3}|{4}' -f $c.File, $c.Line, $c.Column, $c.Operator, $c.DeltaOrder
        if ($selectedKeys.Add($key)) { $selected.Add($c) }
    }

    $ordered = $Candidates | Sort-Object `
        @{ Expression = { $FileOrder.IndexOf($_.File) } },
        @{ Expression = { $_.Line } },
        @{ Expression = { $_.Column } },
        @{ Expression = { $OpOrder.IndexOf($_.Operator) } },
        @{ Expression = { $_.DeltaOrder } }

    # 1) 每个算子至少 2 个。
    foreach ($op in $OpOrder) {
        $take = @($ordered | Where-Object { $_.Operator -eq $op } | Select-Object -First 2)
        foreach ($c in $take) {
            if ($selected.Count -ge $Target) { break }
            Add-Selected $c
        }
    }
    # 2) 每个文件至少 2 个。
    foreach ($file in $FileOrder) {
        $take = @($ordered | Where-Object { $_.File -eq $file } | Select-Object -First 2)
        foreach ($c in $take) {
            if ($selected.Count -ge $Target) { break }
            Add-Selected $c
        }
    }
    # 3) 按文件轮转填满；每个文件内优先选当前全局最少的算子，
    #    避免前几行大量 if/return 把比较算子挤出样本。
    $selectedCountByOp = @{}
    foreach ($op in $OpOrder) {
        $selectedCountByOp[$op] = @($selected | Where-Object { $_.Operator -eq $op }).Count
    }
    while ($selected.Count -lt $Target) {
        $added = $false
        foreach ($file in $FileOrder) {
            if ($selected.Count -ge $Target) { break }
            $available = @($ordered | Where-Object {
                    $_.File -eq $file -and -not $selectedKeys.Contains(
                        ('{0}|{1}|{2}|{3}|{4}' -f $_.File, $_.Line, $_.Column, $_.Operator, $_.DeltaOrder))
                })
            if ($available.Count -eq 0) { continue }
            $next = $available | Sort-Object `
                @{ Expression = { $selectedCountByOp[$_.Operator] } },
                @{ Expression = { [Array]::IndexOf($ordered, $_) } } |
                Select-Object -First 1
            if ($next) {
                Add-Selected $next
                $selectedCountByOp[$next.Operator] = $selectedCountByOp[$next.Operator] + 1
                $added = $true
            }
        }
        if (-not $added) { break }
    }

    return , @($selected | Sort-Object `
            @{ Expression = { $FileOrder.IndexOf($_.File) } },
            @{ Expression = { $_.Line } },
            @{ Expression = { $_.Column } },
            @{ Expression = { $OpOrder.IndexOf($_.Operator) } },
            @{ Expression = { $_.DeltaOrder } })
}

# ---------------------------------------------------------------------------
# 跑命令 / 跑测试
# ---------------------------------------------------------------------------

function Get-OutputExcerpt {
    param([string]$Text, [int]$Max = 1800)
    if (-not $Text) { return '' }
    if ($Text.Length -le $Max) { return $Text }
    $half = [int]($Max / 2) - 20
    return $Text.Substring(0, $half) + "`n...<截断>...`n" + $Text.Substring($Text.Length - $half)
}

function Invoke-CapturedProcess {
    param(
        [string[]]$ArgumentList,
        [string]$WorkingDirectory,
        [int]$TimeoutSec,
        [string]$StdoutPath,
        [string]$StderrPath
    )
    if (Test-Path -LiteralPath $StdoutPath) { Remove-Item -LiteralPath $StdoutPath -Force }
    if (Test-Path -LiteralPath $StderrPath) { Remove-Item -LiteralPath $StderrPath -Force }

    $sw = [Diagnostics.Stopwatch]::StartNew()
    $proc = Start-Process -FilePath $script:GoExe -ArgumentList $ArgumentList `
        -WorkingDirectory $WorkingDirectory -NoNewWindow -PassThru `
        -RedirectStandardOutput $StdoutPath -RedirectStandardError $StderrPath
    $finished = $proc.WaitForExit($TimeoutSec * 1000)
    if (-not $finished) {
        & taskkill.exe /PID $proc.Id /T /F 2>&1 | Out-Null
        try { [void]$proc.WaitForExit(5000) } catch { }
    }
    $sw.Stop()

    $stdout = if (Test-Path -LiteralPath $StdoutPath) { [IO.File]::ReadAllText($StdoutPath) } else { '' }
    $stderr = if (Test-Path -LiteralPath $StderrPath) { [IO.File]::ReadAllText($StderrPath) } else { '' }
    $combined = ($stdout + "`n" + $stderr).Trim()

    return [pscustomobject]@{
        TimedOut = (-not $finished)
        ExitCode = if ($finished) { $proc.ExitCode } else { $null }
        Output   = $combined
        Duration = $sw.ElapsedMilliseconds
    }
}

function Invoke-GoTest {
    param(
        [string]$Package,
        [string]$RunPattern,
        [string]$LogStem
    )
    $args = @('test', $Package)
    if ($RunPattern) { $args += @('-run', $RunPattern) }
    $args += @('-count=1')

    $res = Invoke-CapturedProcess -ArgumentList $args -WorkingDirectory $GoDir `
        -TimeoutSec $TimeoutSeconds -StdoutPath "$LogStem.out.log" -StderrPath "$LogStem.err.log"

    if ($res.TimedOut) {
        $status = 'timeout'
    }
    elseif ($res.ExitCode -eq 0) {
        $status = 'survived'
    }
    elseif ($res.Output -match '\[build failed\]' -or $res.Output -match '(?m)^#\s+\S+') {
        # 编译/加载失败：单独统计，不计入有效杀死。
        $status = 'compile_killed'
    }
    else {
        # 非零退出（测试失败、panic、go test 自身失败）都按“杀死”计。
        $status = 'killed'
    }

    return [pscustomobject]@{
        Status   = $status
        ExitCode = $res.ExitCode
        Output   = $res.Output
        Duration = $res.Duration
    }
}

function Get-TestSpec {
    param([string]$File)
    if ($File -like 'world/*') {
        return [pscustomobject]@{
            Package = './world'
            Pattern = 'Test(Instruction|Redirect|Splice|Rm|Mv|Cp|Mkdir|Rmdir|Path|Hostile|Unlink|Sed|RoundTrip)'
            Display = "go test ./world -run 'Test(Instruction|Redirect|Splice|Rm|Mv|Cp|Mkdir|Rmdir|Path|Hostile|Unlink|Sed|RoundTrip)' -count=1"
        }
    }
    if ($File -eq 'kernel/kernel.go') {
        return [pscustomobject]@{
            Package = './kernel'
            Pattern = ''
            Display = 'go test ./kernel -count=1'
        }
    }
    if ($File -eq 'hlc/hlc.go') {
        return [pscustomobject]@{
            Package = './hlc'
            Pattern = ''
            Display = 'go test ./hlc -count=1'
        }
    }
    throw "没有为 $File 定义测试命令"
}

# ---------------------------------------------------------------------------
# 主流程（ListOnly 时提前返回）
# ---------------------------------------------------------------------------

Write-Host "仓库根：$RepoRoot"

# 候选一律从副本生成；只有 -ListOnly 才读主树。保证运行期绝不写主树。
function Build-Candidates {
    param([string]$SourceGoRoot)

    foreach ($rel in $FileOrder) {
        $abs = Join-Path $SourceGoRoot ($rel.Replace('/', '\'))
        if (-not (Test-Path -LiteralPath $abs)) { throw "目标文件不存在：$abs" }
        $raw = [IO.File]::ReadAllText($abs)
        $eol = if ($raw.Contains("`r`n")) { "`r`n" } else { "`n" }
        $endsWithEol = $raw.EndsWith("`n")
        $body = if ($endsWithEol) { $raw.Substring(0, $raw.Length - $eol.Length) } else { $raw }
        $lines = $body.Split([string[]]@($eol), [StringSplitOptions]::None)
        $masked = Get-MaskedLines -Lines $lines

        $script:FileInfo[$rel] = [pscustomobject]@{
            Abs         = $abs
            Lines       = $lines
            Masked      = $masked
            Eol         = $eol
            EndsWithEol = $endsWithEol
            Bytes       = [IO.File]::ReadAllBytes($abs)
            Sha256      = (Get-FileHash -LiteralPath $abs -Algorithm SHA256).Hash
        }

        Get-ComparisonCandidates -Rel $rel -Lines $lines -Masked $masked
        Get-BooleanNegationCandidates -Rel $rel -Lines $lines -Masked $masked
        Get-IntegerCandidates -Rel $rel -Lines $lines -Masked $masked
        Get-ReturnCandidates -Rel $rel -Lines $lines -Masked $masked
    }

    $script:GeneratedByOp = @{}
    foreach ($op in $OpOrder) {
        $script:GeneratedByOp[$op] = @($script:Candidates | Where-Object { $_.Operator -eq $op }).Count
    }
    $script:GeneratedByFile = @{}
    foreach ($f in $FileOrder) {
        $script:GeneratedByFile[$f] = @($script:Candidates | Where-Object { $_.File -eq $f }).Count
    }
}

function Show-CandidateStats {
    Write-Host "候选变异体：$($script:Candidates.Count)"
    foreach ($op in $OpOrder) { Write-Host ("  {0,-18} {1,4}" -f $op, $script:GeneratedByOp[$op]) }
}

if ($ListOnly) {
    Build-Candidates -SourceGoRoot (Join-Path $RepoRoot 'go')
    Show-CandidateStats
    $selected = Select-Mutants -Candidates $script:Candidates -Target $TargetMutants
    if ($selected.Count -lt $TargetMutants) {
        Write-Warning "候选不足：只选出 $($selected.Count) 个（目标 $TargetMutants）。"
    }
    $selected | Select-Object File, Line, Column, Operator, Original, Mutated, Context | Format-Table -AutoSize
    Write-Host "按算子选取："
    foreach ($op in $OpOrder) {
        $c = @($selected | Where-Object { $_.Operator -eq $op }).Count
        Write-Host ("  {0,-18} {1,4}" -f $op, $c)
    }
    Write-Host "（-ListOnly：未复制、未运行测试）"
    return
}

# 准备副本。
if (Test-Path -LiteralPath $WorkRoot) {
    $resolvedWork = [IO.Path]::GetFullPath($WorkRoot)
    $resolvedOut = [IO.Path]::GetFullPath($OutputRoot)
    if (-not $resolvedWork.StartsWith($resolvedOut, [StringComparison]::OrdinalIgnoreCase)) {
        throw "拒绝删除非预期目录：$resolvedWork"
    }
    Remove-Item -LiteralPath $WorkRoot -Recurse -Force
}
[void][IO.Directory]::CreateDirectory($WorkRoot)
[void][IO.Directory]::CreateDirectory($LogRoot)
[void][IO.Directory]::CreateDirectory($Gocache)

Write-Host "复制 go/ → $GoDir（排除 .reassay / .tmp）"
$robocopyArgs = @(
    (Join-Path $RepoRoot 'go'), $GoDir,
    '/E', '/XD', '.reassay', '.tmp', '/NFL', '/NDL', '/NJH', '/NJS', '/NP', '/R:1', '/W:1'
)
& robocopy.exe @robocopyArgs | Out-Null
$rc = $LASTEXITCODE
if ($rc -ge 8) { throw "robocopy 失败，exit=$rc" }

# 在副本里生成候选；后续所有写入都只指向 $GoDir。
Build-Candidates -SourceGoRoot $GoDir
Show-CandidateStats
$selected = Select-Mutants -Candidates $script:Candidates -Target $TargetMutants
if ($selected.Count -lt $TargetMutants) {
    Write-Warning "候选不足：只选出 $($selected.Count) 个（目标 $TargetMutants）。"
}
Write-Host "选取：$($selected.Count) 个变异体"
foreach ($op in $OpOrder) {
    Write-Host ("  {0,-18} {1,4}" -f $op, @($selected | Where-Object { $_.Operator -eq $op }).Count)
}

# 独立缓存，避免与其他代理争用主 GOCACHE。
$env:GOCACHE = $Gocache
$env:GOFLAGS = ''
$env:GOPROXY = 'off'
$env:GOTOOLCHAIN = 'local'
# 注意：不要设置 GOTMPDIR。本机这个环境里它会连带影响测试进程的临时目录，
# 导致 t.TempDir() 报 "Access is denied"。测试沿用系统 TEMP 即可。

$goVersion = (& $script:GoExe version) -join ' '
Write-Host "go version：$goVersion"

# 副本基线：先 build，再跑三组定向测试。
$buildLog = Join-Path $LogRoot 'baseline-build'
$buildRes = Invoke-CapturedProcess -ArgumentList @('build', './...') -WorkingDirectory $GoDir `
    -TimeoutSec $TimeoutSeconds -StdoutPath "$buildLog.out.log" -StderrPath "$buildLog.err.log"
if ($buildRes.TimedOut -or $buildRes.ExitCode -ne 0) {
    throw "副本 go build ./... 失败（exit=$($buildRes.ExitCode), timeout=$($buildRes.TimedOut)）：`n$($buildRes.Output)"
}
Write-Host "副本 go build ./... 通过（$($buildRes.Duration)ms）"

$baseline = @{}
foreach ($rel in @('world/instruction.go', 'kernel/kernel.go', 'hlc/hlc.go')) {
    $spec = Get-TestSpec -File $rel
    $stem = Join-Path $LogRoot ('baseline-' + $rel.Replace('/', '-').Replace('.go', ''))
    $res = Invoke-GoTest -Package $spec.Package -RunPattern $spec.Pattern -LogStem $stem
    $baseline[$rel] = $res
    if ($res.Status -ne 'survived') {
        throw "副本基线测试不绿：$rel status=$($res.Status) exit=$($res.ExitCode)`n$($res.Output)"
    }
    Write-Host ("基线 {0,-18} ok  {1}ms" -f $rel, $res.Duration)
}

# 逐个体运行。
$results = [Collections.Generic.List[object]]::new()
$index = 0
try {
    foreach ($mut in $selected) {
        $index++
        $id = 'M{0:D3}' -f $index
        $info = $script:FileInfo[$mut.File]
        $spec = Get-TestSpec -File $mut.File
        $stem = Join-Path $LogRoot ('{0}-{1}-L{2}' -f $id, ($mut.File.Replace('/', '-').Replace('.go', '')), $mut.Line)

        Write-Host ("[{0}/{1}] {2} {3}:{4} {5} {6}→{7}" -f `
                $index, $selected.Count, $id, $mut.File, $mut.Line, $mut.Operator, $mut.Original, $mut.Mutated)

        $mutLine = $mut.MutatedLine
        $status = 'error'
        $exitCode = $null
        $output = ''
        $duration = 0

        try {
            $mutLines = [string[]]$info.Lines.Clone()
            $mutLines[$mut.Line - 1] = $mutLine
            $text = [string]::Join($info.Eol, $mutLines)
            if ($info.EndsWithEol) { $text += $info.Eol }
            [IO.File]::WriteAllText($info.Abs, $text, $script:Utf8NoBom)

            $testRes = Invoke-GoTest -Package $spec.Package -RunPattern $spec.Pattern -LogStem $stem
            $status = $testRes.Status
            $exitCode = $testRes.ExitCode
            $output = $testRes.Output
            $duration = $testRes.Duration
        }
        catch {
            $status = 'error'
            $output = $_.Exception.Message
        }
        finally {
            [IO.File]::WriteAllBytes($info.Abs, $info.Bytes)
        }

        $results.Add([pscustomobject]@{
                Id          = $id
                File        = $mut.File
                Line        = $mut.Line
                Column      = $mut.Column
                Operator    = $mut.Operator
                Original    = $mut.Original
                Mutated     = $mut.Mutated
                MutatedLine = $mutLine
                Context     = $mut.Context
                Test        = $spec.Display
                Status      = $status
                ExitCode    = $exitCode
                DurationMs  = [int]$duration
                Output      = (Get-OutputExcerpt -Text $output -Max 2000)
                OutputRaw   = $output
            })

        Write-Host ("         → {0} ({1}ms, exit={2})" -f $status, $duration, $exitCode)
    }
}
finally {
    # 确保所有副本文件恢复（逐个体已经恢复；这里再校验一次哈希）。
    foreach ($rel in $FileOrder) {
        $info = $script:FileInfo[$rel]
        $now = (Get-FileHash -LiteralPath $info.Abs -Algorithm SHA256).Hash
        if ($now -ne $info.Sha256) {
            [IO.File]::WriteAllBytes($info.Abs, $info.Bytes)
        }
    }
}

# ---------------------------------------------------------------------------
# 统计与报告
# ---------------------------------------------------------------------------

function Get-OpStats {
    param([object[]]$Items, [string]$Operator)
    $subset = @($Items | Where-Object { $_.Operator -eq $Operator })
    return [pscustomobject]@{
        Generated    = $script:GeneratedByOp[$Operator]
        Selected     = $subset.Count
        Killed       = @($subset | Where-Object { $_.Status -eq 'killed' }).Count
        Survived     = @($subset | Where-Object { $_.Status -eq 'survived' }).Count
        CompileKilled = @($subset | Where-Object { $_.Status -eq 'compile_killed' }).Count
        Timeout      = @($subset | Where-Object { $_.Status -eq 'timeout' }).Count
        Error        = @($subset | Where-Object { $_.Status -eq 'error' }).Count
    }
}

$total = $results.Count
$killed = @($results | Where-Object { $_.Status -eq 'killed' }).Count
$survived = @($results | Where-Object { $_.Status -eq 'survived' }).Count
$compileKilled = @($results | Where-Object { $_.Status -eq 'compile_killed' }).Count
$timedOut = @($results | Where-Object { $_.Status -eq 'timeout' }).Count
$errored = @($results | Where-Object { $_.Status -eq 'error' }).Count
$valid = $killed + $survived
$killRate = if ($valid -gt 0) { [Math]::Round(100.0 * $killed / $valid, 2) } else { 0.0 }

$survivors = @($results | Where-Object { $_.Status -eq 'survived' })

function Get-FallbackReason {
    param($Mutant)
    $ctx = $Mutant.Context
    switch ($Mutant.Operator) {
        'comparison' {
            return "比较 $($Mutant.Original) → $($Mutant.Mutated) 位于 `"$ctx`"；定向测试可能没有构造出能区分这两个比较的边界输入（例如等值/零值/相邻值），因此变异后走到的分支与原始程序一致。是否等价需要看该比较在语义上是否只影响防御性检查或错误措辞。"
        }
        'boolean_negation' {
            return "取反 `"$ctx`" 后，定向测试的输入可能始终只走该 if 的一侧（或两侧返回的可观察结果相同），所以没有断言能区分。也可能是该分支只做防御性校验，测试未覆盖到。"
        }
        'integer_constant' {
            return "常量 $($Mutant.Original) → $($Mutant.Mutated) 位于 `"$ctx`"；定向测试可能没有观察到这个数值（它可能只用于容量预分配、格式宽度、超时/重试上界或错误消息），或者测试输入没有触达依赖该数值的边界。"
        }
        'return_value' {
            return "`return $($Mutant.Original)` → `return $($Mutant.Mutated)` 位于 `"$ctx`"；该返回路径可能未被定向测试触达，或调用方没有断言返回的错误值。"
        }
        default { return '定向测试未区分该变异体。' }
    }
}

function Get-SurvivorNote {
    param($Mutant)
    $key = Get-MutationNoteKey -Mutant $Mutant
    if ($script:Notes.ContainsKey($key)) { return $script:Notes[$key] }
    return $null
}

function Get-SurvivorReason {
    param($Mutant)
    $note = Get-SurvivorNote -Mutant $Mutant
    if ($note -and $note.PSObject.Properties['reason'] -and $note.reason) { return $note.reason }
    return (Get-FallbackReason -Mutant $Mutant)
}

$opStats = [ordered]@{}
foreach ($op in $OpOrder) { $opStats[$op] = Get-OpStats -Items $results -Operator $op }

$fileStats = [ordered]@{}
foreach ($f in $FileOrder) {
    $subset = @($results | Where-Object { $_.File -eq $f })
    $fileStats[$f] = [pscustomobject]@{
        Generated = $script:GeneratedByFile[$f]
        Selected  = $subset.Count
        Killed    = @($subset | Where-Object { $_.Status -eq 'killed' }).Count
        Survived  = @($subset | Where-Object { $_.Status -eq 'survived' }).Count
        CompileKilled = @($subset | Where-Object { $_.Status -eq 'compile_killed' }).Count
        Timeout   = @($subset | Where-Object { $_.Status -eq 'timeout' }).Count
    }
}

# 仍存活的关键变异体补测试建议（来自 notes，最多 3 条）。
$suggestions = [Collections.Generic.List[object]]::new()
foreach ($s in $survivors) {
    $note = Get-SurvivorNote -Mutant $s
    if ($note -and $note.PSObject.Properties['suggestion'] -and $note.suggestion) {
        $suggestions.Add([pscustomobject]@{
                File       = $s.File
                Line       = $s.Line
                Operator   = $s.Operator
                Original   = $s.Original
                Mutated    = $s.Mutated
                Suggestion = $note.suggestion
            })
    }
    if ($suggestions.Count -ge 3) { break }
}

$realBugs = [Collections.Generic.List[object]]::new()
foreach ($s in $survivors) {
    $note = Get-SurvivorNote -Mutant $s
    if ($note -and $note.PSObject.Properties['realBug'] -and $note.realBug) {
        $realBugs.Add([pscustomobject]@{
                File      = $s.File
                Line      = $s.Line
                Operator  = $s.Operator
                Original  = $s.Original
                Mutated   = $s.Mutated
                Detail    = $note.reason
                Repro     = $(if ($note.PSObject.Properties['repro']) { $note.repro } else { '' })
                Suggestion = $(if ($note.PSObject.Properties['suggestion']) { $note.suggestion } else { '' })
            })
    }
}

$summary = [pscustomobject]@{
    Total         = $total
    Valid         = $valid
    Killed        = $killed
    Survived      = $survived
    CompileKilled = $compileKilled
    Timeout       = $timedOut
    Error         = $errored
    Judged        = $valid
    KillRatePct   = $killRate
}

# ---- report.json ----
$jsonObj = [ordered]@{
    schemaVersion = 1
    generatedAt   = (Get-Date).ToString('o')
    repoRoot      = $RepoRoot
    command       = ('pwsh -File tools/mutate.ps1 -MaxMutants {0}' -f $MaxMutants)
    settings      = [ordered]@{
        maxMutants     = $MaxMutants
        targetMutants  = $TargetMutants
        timeoutSeconds = $TimeoutSeconds
        goVersion      = $goVersion
        workDir        = $GoDir
        cleanup        = (-not $KeepWork)
        fileOrder      = $FileOrder
        operators      = $OpOrder
    }
    baseline      = [ordered]@{
        build = [ordered]@{
            status   = 'passed'
            durationMs = [int]$buildRes.Duration
        }
        tests = @($baseline.Keys | ForEach-Object {
                [ordered]@{
                    file       = $_
                    command    = (Get-TestSpec -File $_).Display
                    status     = $baseline[$_].Status
                    durationMs = [int]$baseline[$_].Duration
                }
            })
    }
    counts        = [ordered]@{
        generatedCandidates = $script:Candidates.Count
        generatedByOperator = $script:GeneratedByOp
        generatedByFile     = $script:GeneratedByFile
    }
    summary       = $summary
    byOperator    = $opStats
    byFile        = $fileStats
    mutants       = @($results | ForEach-Object {
            [ordered]@{
                id          = $_.Id
                file        = $_.File
                line        = $_.Line
                column      = $_.Column
                operator    = $_.Operator
                original    = $_.Original
                mutated     = $_.Mutated
                mutatedLine = $_.MutatedLine
                context     = $_.Context
                test        = $_.Test
                status      = $_.Status
                exitCode    = $_.ExitCode
                durationMs  = $_.DurationMs
                output      = $_.Output
            }
        })
    survivors     = @($survivors | ForEach-Object {
            $reason = Get-SurvivorReason -Mutant $_
            [ordered]@{
                id          = $_.Id
                file        = $_.File
                line        = $_.Line
                column      = $_.Column
                operator    = $_.Operator
                original    = $_.Original
                mutated     = $_.Mutated
                context     = $_.Context
                test        = $_.Test
                durationMs  = $_.DurationMs
                reason      = $reason
            }
        })
    realBugs      = @($realBugs)
    testSuggestions = @($suggestions)
}
Write-Utf8File -Path $ReportJson -Text ($jsonObj | ConvertTo-Json -Depth 10)

# ---- report.md ----
$md = [Text.StringBuilder]::new()
function Add-Line { param([string]$Text = '') [void]$md.AppendLine($Text) }

Add-Line '# 变异测试报告（ReAssay Go）'
Add-Line ''
Add-Line ('- 生成时间：`{0}`' -f (Get-Date).ToString('yyyy-MM-dd HH:mm:ss zzz'))
Add-Line ('- 仓库：`{0}`' -f $RepoRoot)
Add-Line ('- 命令：`pwsh -File tools/mutate.ps1 -MaxMutants {0}`' -f $MaxMutants)
Add-Line ('- Go：`{0}`' -f $goVersion)
Add-Line ('- 超时：{0}s/变异体；副本：`.tmp/mutation/work/go`（默认跑完删除）' -f $TimeoutSeconds)
Add-Line ''
Add-Line '## 1. 结论摘要'
Add-Line ''
Add-Line '| 指标 | 值 |'
Add-Line '| --- | ---: |'
Add-Line ('| 变异体总数 | {0} |' -f $summary.Total)
Add-Line ('| 有效数（杀死 + 存活，能给出判定） | {0} |' -f $summary.Valid)
Add-Line ('| 杀死数 | {0} |' -f $summary.Killed)
Add-Line ('| 存活数 | {0} |' -f $summary.Survived)
Add-Line ('| 编译失败（compile-killed，不计入有效杀死） | {0} |' -f $summary.CompileKilled)
Add-Line ('| 超时 | {0} |' -f $summary.Timeout)
if ($summary.Error -gt 0) { Add-Line ('| 工具错误 | {0} |' -f $summary.Error) }
Add-Line ('| **杀死率**（杀死 / 有效） | **{0}%** |' -f ('{0:F2}' -f $killRate))
Add-Line ''
Add-Line ('候选池共 {0} 个；按文件/算子分层抽样后实际运行 {1} 个。' -f $script:Candidates.Count, $summary.Total)
Add-Line ''
Add-Line '> 有效数 = 杀死 + 存活。编译失败与超时不算“有效杀死”，单独统计；因此杀死率分母不含这两类。'
Add-Line ''

Add-Line '## 2. 变异算子与数量'
Add-Line ''
Add-Line '| 算子 | 候选数 | 选取 | 杀死 | 存活 | 编译失败 | 超时 |'
Add-Line '| --- | ---: | ---: | ---: | ---: | ---: | ---: |'
foreach ($op in $OpOrder) {
    $s = $opStats[$op]
    Add-Line ('| {0}（`{1}`） | {2} | {3} | {4} | {5} | {6} | {7} |' -f `
            $OpHuman[$op], $op, $s.Generated, $s.Selected, $s.Killed, $s.Survived, $s.CompileKilled, $s.Timeout)
}
Add-Line ''
Add-Line '算子说明：'
Add-Line ''
Add-Line '- **comparison**：`==`↔`!=`、`<`↔`<=`、`>`↔`>=`；扫描前先遮罩字符串/注释，跳过 `<<`、`<-`、`->`。'
Add-Line '- **boolean_negation**：仅单行 `if cond {`（可含 `} else if`），改成 `if !(cond) {`；跳过含 `;` 的 init 语句、已带 `!` 的条件、含块注释的条件。'
Add-Line '- **integer_constant**：十进制独立字面量 ±1；跳过 0/1、`[`/`]` 所在行（数组长度/下标/切片）与 `make(...)` 行。'
Add-Line '- **return_value**：同一函数体内存在标识符 `err` 时，`return nil`→`return err`、`return err`→`return nil`；函数范围由花括号配平确定。'
Add-Line ''

Add-Line '## 3. 按文件统计'
Add-Line ''
Add-Line '| 文件 | 候选数 | 选取 | 杀死 | 存活 | 编译失败 | 超时 |'
Add-Line '| --- | ---: | ---: | ---: | ---: | ---: | ---: |'
foreach ($f in $FileOrder) {
    $s = $fileStats[$f]
    Add-Line ('| `go/{0}` | {1} | {2} | {3} | {4} | {5} | {6} |' -f $f, $s.Generated, $s.Selected, $s.Killed, $s.Survived, $s.CompileKilled, $s.Timeout)
}
Add-Line ''

Add-Line '## 4. 存活变异体清单'
Add-Line ''
if ($survivors.Count -eq 0) {
    Add-Line '无存活变异体。'
    Add-Line ''
}
else {
    Add-Line ('共 {0} 个存活。每条的“存活判断”结合了变异位置、算子语义与定向测试范围；不确定的地方明确标出。' -f $survivors.Count)
    Add-Line ''
    $si = 0
    foreach ($s in $survivors) {
        $si++
        $reason = Get-SurvivorReason -Mutant $s
        Add-Line ('### S{0:D2} `{1}:{2}` — {3} `{4}` → `{5}`' -f $si, $s.File, $s.Line, $OpHuman[$s.Operator], $s.Original, $s.Mutated)
        Add-Line ''
        Add-Line ('- 原行：`{0}`' -f ($s.Context -replace '`', '´'))
        Add-Line ('- 变异后：`{0}`' -f ($s.MutatedLine.Trim() -replace '`', '´'))
        Add-Line ('- 测试：`{0}`' -f $s.Test)
        Add-Line ('- 结果：survived（exit 0，{0}ms）' -f $s.DurationMs)
        Add-Line ('- 存活判断：{0}' -f $reason)
        Add-Line ''
    }
}

Add-Line '## 5. 编译失败 / 超时（单独统计，不计入有效杀死）'
Add-Line ''
$bad = @($results | Where-Object { $_.Status -eq 'compile_killed' -or $_.Status -eq 'timeout' -or $_.Status -eq 'error' })
if ($bad.Count -eq 0) {
    Add-Line '无。'
}
else {
    Add-Line '| ID | 位置 | 算子 | 原→变异 | 状态 | 输出摘要 |'
    Add-Line '| --- | --- | --- | --- | --- | --- |'
    foreach ($b in $bad) {
        $out = ($b.Output -replace '\r?\n', ' ').Trim()
        if ($out.Length -gt 160) { $out = $out.Substring(0, 160) + '…' }
        $out = $out -replace '\|', '\|'
        Add-Line ('| {0} | `{1}:{2}` | {3} | `{4}`→`{5}` | {6} | {7} |' -f `
                $b.Id, $b.File, $b.Line, $b.Operator, $b.Original, $b.Mutated, $b.Status, $out)
    }
}
Add-Line ''

Add-Line '## 6. 真实 bug（存活变异体对应错误行为）'
Add-Line ''
if ($realBugs.Count -eq 0) {
    Add-Line '本轮没有发现可确证的“存活变异体对应错误行为”。所有存活项都更像测试覆盖缺口或可能等价变异，见第 4 节。'
    Add-Line ''
    Add-Line '说明：变异测试只能指出“测试没有区分”，要断言是产品 bug 还差一个能说明错误行为的最小复现。本轮没有把任何存活项升级为 bug。'
}
else {
    foreach ($bug in $realBugs) {
        Add-Line ('### {0}:{1} — {2}' -f $bug.File, $bug.Line, $bug.Operator)
        Add-Line ''
        Add-Line ('- 变异：`{0}` → `{1}`' -f $bug.Original, $bug.Mutated)
        Add-Line ('- 判断：{0}' -f $bug.Detail)
        Add-Line ('- 最小复现：{0}' -f $bug.Repro)
        Add-Line ''
    }
}
Add-Line ''

Add-Line '## 7. 补测试建议（针对关键存活变异体）'
Add-Line ''
if ($suggestions.Count -eq 0) {
    Add-Line '本轮未配置人工建议（可在 `tools/mutate/equivalence-notes.json` 中为存活项添加 `suggestion`）。'
}
else {
    $n = 0
    foreach ($sug in $suggestions) {
        $n++
        Add-Line ('{0}. **`{1}:{2}`（{3}，`{4}`→`{5}`）**：{6}' -f `
                $n, $sug.File, $sug.Line, $OpHuman[$sug.Operator], $sug.Original, $sug.Mutated, $sug.Suggestion)
    }
}
Add-Line ''

Add-Line '## 8. 如何复跑'
Add-Line ''
Add-Line '在仓库根（任意当前目录都可以，脚本用 `$PSScriptRoot` 定位仓库）：'
Add-Line ''
Add-Line '```powershell'
Add-Line 'pwsh -File tools/mutate.ps1 -MaxMutants 40'
Add-Line '# 保留副本与逐个日志，便于查看：'
Add-Line 'pwsh -File tools/mutate.ps1 -MaxMutants 40 -KeepWork'
Add-Line '# 只列候选、不跑测试：'
Add-Line 'pwsh -File tools/mutate.ps1 -ListOnly'
Add-Line '```'
Add-Line ''
Add-Line '产物：'
Add-Line ''
Add-Line '- `.tmp/mutation/report.md`：本文件；'
Add-Line '- `.tmp/mutation/report.json`：机器可读的完整结果；'
Add-Line '- `.tmp/mutation/gocache/`：独立 Go 构建缓存（可删）；'
Add-Line '- `.tmp/mutation/work/`：副本；默认结束后删除，`-KeepWork` 时保留（含 `logs/`）。'
Add-Line ''
Add-Line '## 9. 方法、确定性说明与局限'
Add-Line ''
Add-Line '- 主工作树的 `go/` 只读：脚本先 `robocopy` 到 `.tmp/mutation/work/go`，所有写入都在副本；每个变异体跑完立即用原始字节还原，收尾再按 SHA-256 校验一次。'
Add-Line '- 候选生成按 文件（固定顺序）→ 行号 → 列号 → 算子（固定顺序）→ ±1 排序，抽样规则固定，因此同一源码重复运行会得到同一组变异体（耗时、时间戳除外）。'
Add-Line '- 每个变异体只跑对应包的定向测试：`world` 用给定的 `-run` 白名单，`kernel`/`hlc` 跑整包。编译失败记为 `compile_killed`，超时记为 `timeout`，两者都不计入杀死率分母。'
Add-Line '- `go test` 非零退出即判杀死；输出含 `[build failed]` 或 `# pkg` 编译/加载诊断时归为 compile-killed。'
Add-Line '- 局限：这是“定向测试是否区分变异体”的度量，不是覆盖率工具；存活不等于等价，compile-killed 多说明该位置的常量/返回类型受类型系统约束。'

Write-Utf8File -Path $ReportMd -Text $md.ToString()

# 清理副本；报告与缓存保留。
if (-not $KeepWork) {
    $resolvedWork = [IO.Path]::GetFullPath($WorkRoot)
    $resolvedOut = [IO.Path]::GetFullPath($OutputRoot)
    if ($resolvedWork.StartsWith($resolvedOut, [StringComparison]::OrdinalIgnoreCase) -and
        (Test-Path -LiteralPath $WorkRoot)) {
        Remove-Item -LiteralPath $WorkRoot -Recurse -Force
        Write-Host "已清理副本：$WorkRoot"
    }
}

Write-Host ''
Write-Host ("完成：total={0} valid={1} killed={2} survived={3} compileKilled={4} timeout={5} killRate={6}%" -f `
        $summary.Total, $summary.Valid, $summary.Killed, $summary.Survived, `
        $summary.CompileKilled, $summary.Timeout, $summary.KillRatePct)
Write-Host "报告：$ReportMd"
Write-Host "JSON：$ReportJson"
