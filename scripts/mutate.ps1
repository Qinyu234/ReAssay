# Directed mutation kill for reassay core (zero-dep; surviving mutant = red).
# Copies workspace to temp, applies one textual mutant, runs cargo test -p reassay --lib.
# Exit 1 if any mutant SURVIVES (tests still pass).
#
# 锚点都是**单行原文**：源文件是 CRLF，跨行的 Old 永远匹配不上，会退化成 ANCHOR_MISS。
# 每个变异体都要问一句「它改的是不是可观测行为」——改注释、改等价写法的会活下来，
# 那是**故意**留的负对照，用来证明这套脚本真的会跑测试。

$ErrorActionPreference = "Continue"
$root = Split-Path -Parent $PSScriptRoot
$work = Join-Path $env:TEMP ("reassay-mut-" + [guid]::NewGuid().ToString("n"))

$mutants = @(
    @{
        Name = "find-matches-the-complement"
        File = "src/machine.rs"
        Old  = 'if !crate::search::glob_match(glob, base) {'
        New  = 'if crate::search::glob_match(glob, base) {'
        ExpectKill = $true
    },
    @{
        Name = "tee-keeps-only-the-first-target"
        File = "src/machine.rs"
        Old  = 'for path in &tee.paths {'
        New  = 'for path in tee.paths.iter().take(1) {'
        ExpectKill = $true
    },
    @{
        Name = "sed-insert-after-instead-of-before"
        File = "src/sedscript.rs"
        Old  = 'line - 1,'
        New  = 'line,'
        ExpectKill = $true
    },
    @{
        Name = "sed-address-past-end-becomes-an-error"
        File = "src/sedscript.rs"
        Old  = 'if line > doc.count() {'
        New  = 'if line >= doc.count() {'
        ExpectKill = $true
    },
    @{
        Name = "append-redirect-truncates"
        File = "src/machine.rs"
        Old  = 'let target = if *append {'
        New  = 'let target = if !*append {'
        ExpectKill = $true
    },
    @{
        Name = "fi-never-matches"
        File = "src/machine.rs"
        Old  = 'matches!(raw, "fi" | "endif")'
        New  = 'matches!(raw, "endif_only_never")'
        ExpectKill = $true
    },
    @{
        Name = "first-diff-iter-rev"
        File = "src/trial.rs"
        Old  = 'for path in paths {'
        New  = 'for path in paths.iter().rev().cloned() {'
        ExpectKill = $true
    },
    @{
        Name = "equiv-doc-word"
        File = "src/machine.rs"
        Old  = '/// `du [PATH]`：逐文件字节数 + total，只读。'
        New  = '/// `du [PATH]`：逐文件字节数 + total，只读。 // mut-equiv'
        ExpectKill = $false  # negative control: must SURVIVE
    }
)

function Copy-Workspace([string]$Dest) {
    New-Item -ItemType Directory -Path $Dest | Out-Null
    foreach ($name in @("src", "crates", "Cargo.toml", "Cargo.lock")) {
        $src = Join-Path $root $name
        if (Test-Path $src) {
            Copy-Item -Recurse -Force $src (Join-Path $Dest $name)
        }
    }
}

$killed = 0
$survived = 0
$expectedSurvive = 0
$failed = 0

foreach ($m in $mutants) {
    $dir = Join-Path $work $m.Name
    if (Test-Path $dir) { Remove-Item -Recurse -Force $dir }
    Copy-Workspace $dir
    $target = Join-Path $dir $m.File
    $utf8 = New-Object System.Text.UTF8Encoding $false
    $text = [System.IO.File]::ReadAllText($target)
    if (-not $text.Contains($m.Old)) {
        Write-Host "MUTANT $($m.Name): ANCHOR_MISS"
        $failed++
        continue
    }
    $mutated = $text.Replace($m.Old, $m.New)
    [System.IO.File]::WriteAllText($target, $mutated, $utf8)
    # 每个变异体一个墙钟上限：改了控制流之后测试可能**挂住**而不是失败，
    # 挂住同样算「测试发现了差别」，但得记成 TIMEOUT，不能无限等。
    # 跳过 Euler6：那三个用例算 4032 步、要 100 秒，和这些变异体无关。
    $limit = 240
    Push-Location $dir
    try {
        $proc = Start-Process cargo `
            -ArgumentList 'test', '-p', 'reassay', '--lib', '--', '--skip', 'green_euler6' `
            -PassThru -NoNewWindow `
            -RedirectStandardOutput (Join-Path $dir 'stdout.txt') `
            -RedirectStandardError (Join-Path $dir 'stderr.txt')
        if ($proc.WaitForExit($limit * 1000)) {
            $code = $proc.ExitCode
            $timedOut = $false
        } else {
            Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
            $code = 124
            $timedOut = $true
        }
    } finally {
        Pop-Location
    }
    if ($m.ExpectKill) {
        if ($timedOut) {
            Write-Host "MUTANT $($m.Name): KILLED (timeout after ${limit}s: the suite hung)"
            $killed++
        } elseif ($code -ne 0) {
            Write-Host "MUTANT $($m.Name): KILLED"
            $killed++
        } else {
            Write-Host "MUTANT $($m.Name): SURVIVED (red)"
            Get-Content (Join-Path $dir 'stdout.txt') -Tail 20 | Write-Host
            $survived++
        }
    } else {
        if ($code -eq 0 -and -not $timedOut) {
            Write-Host "MUTANT $($m.Name): SURVIVED (expected negative control)"
            $expectedSurvive++
        } else {
            Write-Host "MUTANT $($m.Name): KILLED (unexpected for negative control)"
            $killed++
        }
    }
}

Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
Write-Host "mutation summary: killed=$killed survived_bad=$survived neg_control=$expectedSurvive anchor_fail=$failed"
if ($survived -gt 0 -or $failed -gt 0) { exit 1 }
exit 0
