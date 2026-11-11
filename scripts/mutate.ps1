# Directed mutation kill for reassay core (zero-dep; surviving mutant = red).
# Copies workspace to temp, applies one textual mutant, runs cargo test -p reassay --lib.
# Exit 1 if any mutant SURVIVES (tests still pass).

$ErrorActionPreference = "Continue"
$root = Split-Path -Parent $PSScriptRoot
$work = Join-Path $env:TEMP ("reassay-mut-" + [guid]::NewGuid().ToString("n"))

$mutants = @(
    @{
        Name = "drop-pipe-ban"
        File = "src/machine.rs"
        Old  = '"|", "$(", "`", "&&", "||", ">>>"'
        New  = '"$(", "`", "&&", "||", ">>>"'
        ExpectKill = $true
    },
    @{
        Name = "allow-python-escape"
        File = "src/machine.rs"
        Old  = '"bash" | "sh" | "zsh" | "python" | "python3" | "curl" | "wget" | "sudo" => {
            Err(invalid("shell escape rejected; use intercepted bash surface"))
        }'
        New  = '"bash" | "sh" | "zsh" | "python" | "python3" | "curl" | "wget" | "sudo" => {
            Ok(Step::List)
        }'
        ExpectKill = $true
    },
    @{
        Name = "echo-append-as-write"
        File = "src/machine.rs"
        Old  = 'return Ok(Some(Step::Append {'
        New  = 'return Ok(Some(Step::Write {'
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
        Name = "equiv-literal-comment"
        File = "src/machine.rs"
        Old  = '/// 拒绝未拦截的「真 shell」形态：管道、命令替换、链式、多语句等。'
        New  = '/// 拒绝未拦截的「真 shell」形态：管道、命令替换、链式、多语句等。 // mut-equiv'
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
    Push-Location $dir
    try {
        & cargo test -p reassay --lib --quiet 2>&1 | Out-Null
        $code = $LASTEXITCODE
        $out = ""
    } finally {
        Pop-Location
    }
    if ($m.ExpectKill) {
        if ($code -ne 0) {
            Write-Host "MUTANT $($m.Name): KILLED"
            $killed++
        } else {
            Write-Host "MUTANT $($m.Name): SURVIVED (red)"
            Write-Host $out
            $survived++
        }
    } else {
        if ($code -eq 0) {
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
