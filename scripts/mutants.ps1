# 变异测试：把源码改一点点（+ ↔ -、< ↔ <=、true ↔ false、删一条语句），
# 看测试会不会红。红的叫 killed，活下来的叫 survived——每个 survived 都要**判一次**：
# 是「测试没覆盖到」（补测试），还是「等价变异」（改了代码但行为不变，比如不重叠的项
# 用 `^` 还是 `|`）。`src/sha256.rs` 里那三条就是等价变异，已经在源码注释里写明。
#
# 只对纯函数模块跑：它们的测试是毫秒级的。外部工具（git/cargo/go/java）的模块，
# 一个变异体就得重编重跑几秒到几十秒。实测 `sha256.rs` 一条 78 个变异体要 5 分钟，
# 全部八门要 40 分钟上下——所以这是 `check.ps1 -Mutants` 才走的一步，不是每次都跑。
#
#   pwsh -File scripts/mutants.ps1                 # 全部目标
#   pwsh -File scripts/mutants.ps1 -Only surface   # 单个目标
#
# 结果留在 target/mutants/<名字>/mutants.out/ 里：missed.txt 是活下来的变异体，那才是清单。

param(
    [string]$Only = '',
    # 就地改、就地还原（复用 target/，比拷贝快一个数量级）。仓里没有未提交的
    # 改动时用它；被打断就 `git checkout -- src` 复原。
    [switch]$InPlace
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

# cargo-mutants 会把整个工作树拷到 TMPDIR 里再改。**不能**把 TEMP 指到仓内
# `target\_tmp`：那次拷贝会把 target/（几个 GB）连同临时目录自己一起搬进去，
# 一轮就是 1.8 GB 的递归拷贝，看起来像「挂了」。所以 scratch 放在仓外。
$scratch = Join-Path ([System.IO.Path]::GetTempPath()) ("reassay-mutants-" + $PID)
New-Item -ItemType Directory -Force -Path $scratch | Out-Null
$env:TEMP = $scratch
$env:TMP = $scratch

# 模块 → 测试名过滤器。过滤器让每个变异体只跑本模块的测试，否则一次全量 150 秒。
$targets = @(
    @{ name = 'surface';     file = 'src/surface.rs';     filter = 'surface::' },
    @{ name = 'shellwords';  file = 'src/shellwords.rs';  filter = 'shellwords::' },
    @{ name = 'sha256';      file = 'src/sha256.rs';      filter = 'sha256::' },
    @{ name = 'order';       file = 'src/order.rs';       filter = 'order::' },
    @{ name = 'record';      file = 'src/record.rs';      filter = 'record::' },
    @{ name = 'instruction'; file = 'src/instruction.rs'; filter = 'instruction::' },
    @{ name = 'sql_subset';  file = 'src/sql_subset.rs';  filter = 'sql_subset::' },
    # `--file` 收的是路径前缀/glob：给目录 `src/kernel` 会匹配到 0 个变异体
    # （不是「没有可变异的东西」，是这个写法不认目录）。
    @{ name = 'kernel';      file = 'src/kernel/*.rs';    filter = 'kernel::' }
)

if ($Only -ne '') {
    $targets = $targets | Where-Object { $_.name -eq $Only }
    if (-not $targets) { throw "no such target: $Only" }
}

$survivors = 0
foreach ($target in $targets) {
    Write-Host ''
    Write-Host "== mutants: $($target.name)" -ForegroundColor Cyan
    $out = "target\mutants\$($target.name)"
    New-Item -ItemType Directory -Force -Path $out | Out-Null
    # 每个变异体都要重编一次（约 6 秒），所以一次只做一门，慢慢来。
    # 不给 cargo-mutants 传 `--quiet`：它会自己加 `--verbose`，两者冲突后整轮全红。
    # `--timeout 60`：卡住算 caught；挂死的变异体不能算通过。
    $mode = @()
    if ($InPlace) { $mode = @('--in-place') }
    cargo mutants @mode --file $target.file --timeout 60 --output $out -- --lib $target.filter
    # cargo-mutants 把结果写在 `<output>\mutants.out\missed.txt`（不是 output 根下）。
    $missed = Join-Path $out 'mutants.out\missed.txt'
    if (Test-Path $missed) {
        $count = (Get-Content $missed | Where-Object { $_.Trim() -ne '' }).Count
        if ($count -gt 0) {
            Write-Host "-- $($target.name): $count survived" -ForegroundColor Yellow
            Get-Content $missed | Select-Object -First 20 | ForEach-Object { Write-Host "   $_" }
            $survivors += $count
        }
    }
}

Write-Host ''
if ($survivors -eq 0) {
    Write-Host 'NO SURVIVORS' -ForegroundColor Green
    exit 0
}
Write-Host "SURVIVORS: $survivors (see target\mutants\*\missed.txt)" -ForegroundColor Yellow
exit 1
