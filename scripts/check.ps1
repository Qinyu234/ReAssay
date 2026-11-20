# 一条命令跑完所有门：格式、编译、测试、文档同一性、覆盖率、变异。
#
#   pwsh -File scripts/check.ps1            # 默认门（单元 + 业务脚本 + 攻击脚本 + 三组集成测试）
#   pwsh -File scripts/check.ps1 -Slow      # 加上 Euler6 那三个 4032 步的用例
#   pwsh -File scripts/check.ps1 -Full      # 加覆盖率与 CRAP 排序
#   pwsh -File scripts/check.ps1 -Mutants   # 加变异测试（很慢）
#   pwsh -File scripts/check.ps1 -Comments  # 只加注释 linter（有注释即失败）
#
# 默认串行执行：并行跑两套 `cargo test` 会争 target/ 里的锁，实测会把测试进程挂死。

param(
    [switch]$Full,
    [switch]$Mutants,
    [switch]$Slow,
    [switch]$Comments
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

# 测试会把临时目录开在仓内，免得写进 %TEMP% 后清理不干净。
$env:TEMP = Join-Path $root 'target\_tmp'
$env:TMP = $env:TEMP
New-Item -ItemType Directory -Force -Path $env:TEMP | Out-Null

# WorkBuddy 会话会往 NODE_OPTIONS 注入 --require="<路径>"；NODE_OPTIONS 不经过
# shell 解析，引号会被 node 当成文件名的一部分，导致所有 node 测试伪红。
# 这一项属于宿主沙箱钩子，不属于被测世界；质量门里剔除它，其余参数保留。
if ($env:NODE_OPTIONS) {
    $kept = @()
    foreach ($part in ($env:NODE_OPTIONS -split '\s+')) {
        if ($part -like '--require=*') { continue }
        $kept += $part
    }
    if ($kept.Count -gt 0) { $env:NODE_OPTIONS = $kept -join ' ' }
    else { Remove-Item Env:NODE_OPTIONS -ErrorAction SilentlyContinue }
}

$failures = New-Object System.Collections.Generic.List[string]

function Step {
    param([string]$Name, [scriptblock]$Body)
    Write-Host ''
    Write-Host "== $Name" -ForegroundColor Cyan
    $started = Get-Date
    try {
        & $Body
        if ($LASTEXITCODE -ne 0 -and $null -ne $LASTEXITCODE) {
            throw "exit code $LASTEXITCODE"
        }
        $seconds = [int]((Get-Date) - $started).TotalSeconds
        Write-Host "-- $Name ok (${seconds}s)" -ForegroundColor Green
    } catch {
        $failures.Add("$Name : $($_.Exception.Message)") | Out-Null
        Write-Host "-- $Name FAILED: $($_.Exception.Message)" -ForegroundColor Red
    }
}

# WindowsApps 里的 python.exe 是商店存根，`--version` 都不返回；不能当成解释器。
function Resolve-Python {
    if ($env:REASSAY_PYTHON) { return $env:REASSAY_PYTHON }
    foreach ($candidate in @('python', 'python3', 'py')) {
        $cmd = Get-Command $candidate -ErrorAction SilentlyContinue
        if (-not $cmd -or $cmd.Source -like '*WindowsApps*') { continue }
        $version = & $cmd.Source --version 2>&1
        if ($LASTEXITCODE -eq 0 -and "$version" -match 'Python') { return $cmd.Source }
    }
    # uv 是本仓的 Python 主入口：它自己知道解释器装在哪，比猜目录稳。
    $uv = Get-Command uv -ErrorAction SilentlyContinue
    if ($uv) {
        $found = & $uv.Source python find 2>$null
        if ($LASTEXITCODE -eq 0 -and $found -and (Test-Path $found)) { return $found }
    }
    foreach ($pattern in @(
        (Join-Path $env:USERPROFILE '.workbuddy\binaries\python\versions\*\python.exe'),
        (Join-Path $env:LOCALAPPDATA 'Programs\Python\Python*\python.exe')
    )) {
        foreach ($found in (Get-ChildItem -Path $pattern -ErrorAction SilentlyContinue | Sort-Object FullName -Descending)) {
            $version = & $found.FullName --version 2>&1
            if ($LASTEXITCODE -eq 0 -and "$version" -match 'Python') { return $found.FullName }
        }
    }
    return $null
}

# 5×2 的 py 两格要真解释器才跑得起来：探针不认 WindowsApps 存根，这里把找到的那个
# 放到 PATH 最前，kernel 里 `python xxx.py` 才起得来（不改世界，只改这一条门的宿主环境）。
$realPython = Resolve-Python
if ($realPython) {
    $env:PATH = "$(Split-Path -Parent $realPython);$env:PATH"
}

# 只查主包：两个边车 crate 是冻结的（`reassay-sql` 还有未提交的 WIP），
# `--all` 会把别人的半成品格式也算成我们的失败。
Step 'fmt' { cargo fmt -p reassay -- --check }
Step 'build' { cargo build --quiet }
Step 'test (lib)' {
    # Euler6 那三个用例要算 4032 步，占整套时间的一大半，覆盖的又是冻结模块：
    # 默认跳过，`-Slow` 才跑。默认门的位置由下面两组脚本用例顶上来。
    if ($Slow) { cargo test --lib --quiet }
    else { cargo test --lib --quiet -- --skip green_euler6 }
}
# 复杂业务逻辑：一段真的会被写出来的多步脚本（建树、编辑、条件、tee、撤销、重放）。
Step 'test (workflows)' { cargo test --test workflows --quiet }
# 攻击代码：`..`、绝对路径、符号链接、`;`/`$(`/反引号/`&&`、无授权工具、超长路径。
Step 'test (hostile)' { cargo test --test hostile --quiet }
Step 'test (property)' { cargo test --test property --quiet }
Step 'test (doc-code)' {
    if (Test-Path 'tests\doc_code.rs') { cargo test --test doc_code --quiet }
}
Step 'test (differential)' {
    # 重放 == 执行过；撤销 == 重放到前一步。验的是「日志是真相」，不是另一种撤销测试。
    if (Test-Path 'tests\replay_undo_equiv.rs') { cargo test --test replay_undo_equiv --quiet }
}
Step 'test (projection cold-start)' {
    # F06：只用投影续跑，终态与单进程逐字节相同。
    if (Test-Path 'tests\projection_cold_start.rs') { cargo test --test projection_cold_start --quiet }
}
Step 'test (projection compare)' {
    # F07：可复原 / 不可比；缺字段列清单，不近似。
    if (Test-Path 'tests\projection_compare.rs') { cargo test --test projection_compare --quiet }
}
Step 'test (roadmap scheduled)' {
    # 原排期中三项的验收：objects-grep / tool_map / 影子增量。
    if (Test-Path 'tests\roadmap_scheduled.rs') { cargo test --test roadmap_scheduled --quiet }
}
Step 'test (min work scenario)' {
    # 最小工作情景：memory / command 薄面与 C++ 禁令。
    if (Test-Path 'tests\min_work_scenario.rs') { cargo test --test min_work_scenario --quiet }
}
Step 'test (polyglot lang tasks)' {
    # 5×2 单语言夹具：每语 sweet + agent 四工具构建。
    if (Test-Path 'tests\polyglot_lang_tasks.rs') { cargo test --test polyglot_lang_tasks --quiet }
}
Step 'test (5x2 matrix)' {
    # 十格实跑（五语 × sweet／agent）＋ verify／undo／reopen 三条机制判据。
    # 缺工具链的格报 skip、退出码 3：门红，因为「没跑到的格子」不算过。
    if (Test-Path 'examples\lang5x2.rs') { cargo run --quiet --example lang5x2 }
}
Step 'test (secret kernel)' {
    # 密文过渡门：Capability::Confidential 与过程替换。
    if (Test-Path 'tests\secret_kernel.rs') { cargo test --test secret_kernel --quiet }
}
Step 'test (permission table)' {
    # F19：user_id、acl/<u64>、提权归零、执行者与 HLC 入链。
    if (Test-Path 'tests\permission_table.rs') { cargo test --test permission_table --quiet }
}
Step 'test (users project)' {
    # F21／F22：root 注册（发号 1、全权、入链）与项目（工作区＋名字＋所有者）。
    if (Test-Path 'tests\users_project.rs') { cargo test --test users_project --quiet }
}
Step 'test (references)' {
    # F23：引用树的正反两个方向，纯函数、无幻影节点。
    if (Test-Path 'tests\references.rs') { cargo test --test references --quiet }
}
Step 'test (brief spec)' {
    # F24–F27：设计规格、三选／二选的门、预设执行与干净验收。
    if (Test-Path 'tests\brief_spec.rs') { cargo test --test brief_spec --quiet }
}
Step 'test (ui motion)' {
    # R29：换色是渐隐不是闪（无 @keyframes、时长 >= 120ms、reduce 分支保留渐隐）。
    if (Test-Path 'tests\ui_motion.rs') { cargo test --test ui_motion --quiet }
}
Step 'test (requirements fret)' {
    # FRET 六步：句式／词汇表／语义导出／监视器／一致性／可追踪。
    if (Test-Path 'tests\requirements_fret.rs') { cargo test --test requirements_fret --quiet }
}
Step 'test (scope)' {
    # P14／P15：内核不引外部 crate；不含 C/C++ 翻译单元。
    if (Test-Path 'tests\scope.rs') { cargo test --test scope --quiet }
}
Step 'test (cli development)' {
    # 只走 CLI 的开发回路：init → 改坏 → 跑 → 改好 → 跑 → undo → verify。
    if (Test-Path 'tests\cli_development.rs') { cargo test --test cli_development --quiet }
}

if ($Full) {
    Step 'coverage' {
        # Euler6 的三个用例要算 4032 步，插桩后一次要好几分钟；它们覆盖的
        # account.rs 是冻结模块，不值得为 CRAP 付这个时间。
        # 一次跑出 json：行覆盖率 85% 是门，json 给 CRAP 排序用。
        cargo llvm-cov --lib --json --output-path target\cover.json --fail-under-lines 85 `
            -- --skip green_euler6
    }
    Step 'crap' {
        # 函数级 CRAP，只排序（04b §22）；要当门用加 -Fail。
        & (Join-Path $PSScriptRoot 'crap.ps1') -JsonPath 'target\cover.json'
    }
}

if ($Mutants) {
    Step 'mutants' { & (Join-Path $PSScriptRoot 'mutants.ps1') }
}

# 注释 linter 是 opt-in：当前代码仍有注释，挂进默认门会让整套门直接红。
# 真正执行删除用 `python scripts/strip_comments.py --apply`，见 --help。
if ($Comments) {
    Step 'comments (linter)' {
        $py = Resolve-Python
        if (-not $py) { throw 'no usable Python; set $env:REASSAY_PYTHON to an interpreter path' }
        & $py (Join-Path $PSScriptRoot 'strip_comments.py') --check --root $root
    }
}

Write-Host ''
if ($failures.Count -eq 0) {
    Write-Host 'ALL GATES PASSED' -ForegroundColor Green
    exit 0
}
Write-Host "GATES FAILED ($($failures.Count)):" -ForegroundColor Red
$failures | ForEach-Object { Write-Host "  - $_" -ForegroundColor Red }
exit 1
