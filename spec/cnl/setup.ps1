<#
  spec/cnl/setup.ps1 —— 准备一个能跑的 FRET CLI（只用于 FRETish -> LTL 转译）

  固定版本（务必与 spec/cnl/README.md 一致）：
    仓库      : https://github.com/NASA-SW-VnV/fret
    commit    : cf0f913cc15c41705e803593297e89cd6056b839
    分支/日期 : master, 2026-04-10
    许可证    : Apache-2.0

  落地位置：<repo>/.tools/fret   （.tools/ 已在 .gitignore 中，不会污染仓库）

  为什么只做 `formalize`：
    FRET 的 realizability 在原生 Windows 上不受支持（官方文档原文见 README）。
    本脚本只保证 `formalize`（FRETish -> ft/pt LTL）可用。

  用法：
    pwsh -File spec/cnl/setup.ps1            # 幂等；已就绪则几秒通过
    pwsh -File spec/cnl/setup.ps1 -Force     # 强制重装依赖并重建 CLI

  说明：任何一步失败都会打印 [FAIL] <步骤名> 并以非 0 退出，绝不静默继续。
#>
[CmdletBinding()]
param(
    [switch]$Force
)

$ErrorActionPreference = 'Stop'

# ---------------------------------------------------------------- 常量
$PinnedCommit = 'cf0f913cc15c41705e803593297e89cd6056b839'
$RepoUrl      = 'https://github.com/NASA-SW-VnV/fret.git'

$RepoRoot    = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$FretDir     = Join-Path $RepoRoot '.tools\fret'
$ElectronDir = Join-Path $FretDir  'fret-electron'
$AppDir      = Join-Path $ElectronDir 'app'
$CliBundle   = Join-Path $ElectronDir 'app\cli\fretCLI.main.js'
$StampFile   = Join-Path $FretDir '.setup-stamp'

# ---------------------------------------------------------------- 输出助手
function Write-Step { param([string]$m) Write-Host "[ .. ] $m" -ForegroundColor Cyan }
function Write-Ok   { param([string]$m) Write-Host "[ OK ] $m" -ForegroundColor Green }
function Write-Warn { param([string]$m) Write-Host "[WARN] $m" -ForegroundColor Yellow }
function Fail {
    param([string]$Step, [string]$Msg)
    Write-Host ""
    Write-Host "[FAIL] 卡在步骤：$Step" -ForegroundColor Red
    Write-Host "       $Msg" -ForegroundColor Red
    Write-Host ""
    Write-Host "（FRET 目录：$FretDir）" -ForegroundColor Red
    exit 1
}

# 运行一个原生命令，失败即停。$WorkDir 为工作目录。
function Invoke-Native {
    param(
        [string]$Step,
        [string]$Exe,
        [string[]]$Arguments,
        [string]$WorkDir
    )
    Push-Location $WorkDir
    try {
        & $Exe @Arguments
        $code = $LASTEXITCODE
    }
    catch {
        Pop-Location
        Fail $Step "无法执行 '$Exe $($Arguments -join ' ')'：$($_.Exception.Message)"
    }
    Pop-Location
    if ($code -ne 0) {
        Fail $Step "'$Exe $($Arguments -join ' ')' 退出码 $code"
    }
}

# ---------------------------------------------------------------- 0. 前置检查
Write-Step "0/7 检查前置工具（git / node / npm）"
foreach ($tool in @('git', 'node', 'npm')) {
    $cmd = Get-Command $tool -ErrorAction SilentlyContinue
    if (-not $cmd) { Fail "0/7 前置检查" "找不到 '$tool'，请先安装并加入 PATH。" }
}
$nodeVersion = (& node --version).Trim()
$npmVersion  = (& npm  --version).Trim()
$gitVersion  = (& git  --version).Trim()
Write-Ok "node $nodeVersion / npm $npmVersion / $gitVersion"

# npm 11 会因 package.json 的旧式 devEngines 直接报错退出，故要求 npm 能解析该文件（补丁在步骤 2）。
$nodeMajor = [int](($nodeVersion -replace '^v', '') -split '\.')[0]
if ($nodeMajor -lt 16) { Fail "0/7 前置检查" "Node 版本过低（$nodeVersion），FRET 的构建链需要 Node >= 16。" }

# ---------------------------------------------------------------- 1. 克隆 / 固定 commit
Write-Step "1/7 准备仓库并固定到 $PinnedCommit"
if (Test-Path (Join-Path $FretDir '.git')) {
    Write-Ok "已存在克隆，跳过 clone"
}
else {
    if (Test-Path $FretDir) {
        # 存在但不是 git 仓库：不擅自删除，交由人工处理
        Fail "1/7 克隆" "$FretDir 已存在但不是 git 仓库。请手动移走后再运行。"
    }
    New-Item -ItemType Directory -Force -Path (Split-Path $FretDir -Parent) | Out-Null
    Invoke-Native "1/7 克隆" 'git' @('clone', '--depth', '1', $RepoUrl, $FretDir) $RepoRoot
    Write-Ok "克隆完成"
}

# 尽量精确 checkout 到固定 commit；浅克隆拿不到时退化为当前 master 并警告。
$currentHead = (& git -C $FretDir rev-parse HEAD).Trim()
if ($currentHead -ne $PinnedCommit) {
    Write-Step "    当前 HEAD $currentHead != 固定 commit，尝试取回该 commit"
    & git -C $FretDir fetch --depth 1 origin $PinnedCommit 2>&1 | Out-Null
    if ($LASTEXITCODE -eq 0) {
        & git -C $FretDir checkout --detach $PinnedCommit 2>&1 | Out-Null
        if ($LASTEXITCODE -ne 0) { Fail "1/7 固定 commit" "取回了 $PinnedCommit 但 checkout 失败。" }
        Write-Ok "已 checkout 到 $PinnedCommit"
    }
    else {
        Write-Warn "取不回 $PinnedCommit（上游可能已改写历史）；继续使用 $currentHead"
        Write-Warn "生成的 LTL 可能与 README 记录不同，请留意。"
    }
}
else {
    Write-Ok "HEAD 已是固定 commit"
}
$actualHead = (& git -C $FretDir rev-parse --short HEAD).Trim()

# ---------------------------------------------------------------- 2. 打补丁
Write-Step "2/7 给 fret-electron/package.json 打补丁"
# 补丁内容（唯一必须的改动）：
#   文件：fret-electron/package.json
#   位置：原文件第 286-290 行，最后一个属性
#     "devEngines": { "node": ">=7.x", "npm": ">=4.x", "yarn": ">=0.21.3" }
#   原因：npm 11 把 devEngines 当作结构化字段校验，遇到这种旧式（对象、
#         含 node/npm/yarn 三个字符串）写法会直接报
#           npm error Invalid property "devEngines.node"
#         并在解析 package.json 阶段退出，连 npm install 都进不去。
#   处理：整段删掉（连同其前面的逗号）。这是元数据，构建与 CLI 运行都不读取它。
$pkgPath = Join-Path $ElectronDir 'package.json'
if (-not (Test-Path $pkgPath)) {
    Fail "2/7 打补丁" "找不到 $pkgPath（克隆或 checkout 可能不完整）。"
}
$pkgRaw = Get-Content -LiteralPath $pkgPath -Raw
if ($pkgRaw -match '"devEngines"') {
    $patched = [regex]::Replace($pkgRaw, ',\s*"devEngines"\s*:\s*\{[^{}]*\}', '')
    if ($patched -eq $pkgRaw) {
        Fail "2/7 打补丁" "检测到 devEngines 但正则未能安全移除它，请人工检查 package.json。"
    }
    Set-Content -LiteralPath $pkgPath -Value $patched -NoNewline -Encoding utf8
    Write-Ok "已移除 devEngines"
}
else {
    Write-Ok "devEngines 不存在（补丁已打过或上游已修），跳过"
}

# 补丁后必须仍是合法 JSON，否则立刻失败（不要等到 npm 报难懂的错）
try {
    $null = Get-Content -LiteralPath $pkgPath -Raw | ConvertFrom-Json
    Write-Ok "package.json 仍是合法 JSON"
}
catch {
    Fail "2/7 打补丁" "补丁后 package.json 不再是合法 JSON：$($_.Exception.Message)"
}

# ---------------------------------------------------------------- 3. 根依赖
# 为什么用 --ignore-scripts：
#   postinstall 会去下载 Electron 二进制（~100MB）、编译 node-sass（需要 gcc/node-gyp，
#   本机没有）、跑 electron-builder install-app-deps。这些对 `formalize` 全都用不到，
#   CLI 是纯 JS（webpack 打包 + antlr4 运行时）。
#   不这么做，安装会在 node-sass 处失败。
$npmInstallArgs = @('install', '--ignore-scripts', '--no-audit', '--no-fund', '--loglevel=error')

Write-Step "3/7 安装根依赖（fret-electron/node_modules）"
if ((Test-Path (Join-Path $ElectronDir 'node_modules')) -and -not $Force) {
    Write-Ok "node_modules 已存在，跳过（-Force 可强制重装）"
}
else {
    Invoke-Native "3/7 根依赖 npm install" 'npm' $npmInstallArgs $ElectronDir
    Write-Ok "根依赖安装完成"
}

# ---------------------------------------------------------------- 4. app 依赖
# 第二棵依赖树：electron 应用自己的 package.json（pouchdb / pouchdb-find / lodash /
# ltlsim-core 等）。CLI 打包产物会 require 其中的模块，不装会报
# "Cannot find module 'pouchdb'"。
Write-Step "4/7 安装 app 依赖（app/node_modules）"
if ((Test-Path (Join-Path $AppDir 'node_modules')) -and -not $Force) {
    Write-Ok "app/node_modules 已存在，跳过（-Force 可强制重装）"
}
else {
    Invoke-Native "4/7 app 依赖 npm install" 'npm' $npmInstallArgs $AppDir
    if (-not (Test-Path (Join-Path $AppDir 'node_modules\pouchdb'))) {
        Fail "4/7 app 依赖" "安装完成但缺少 app/node_modules/pouchdb，CLI 会在启动时报 Cannot find module。"
    }
    Write-Ok "app 依赖安装完成"
}

# ---------------------------------------------------------------- 5. 构建 CLI
Write-Step "5/7 构建 CLI（npm run build-cli）"
if ((Test-Path $CliBundle) -and -not $Force) {
    Write-Ok "fretCLI.main.js 已存在，跳过（-Force 可强制重建）"
}
else {
    Invoke-Native "5/7 build-cli" 'npm' @('run', 'build-cli') $ElectronDir
    if (-not (Test-Path $CliBundle)) {
        Fail "5/7 build-cli" "构建声称成功但没有产物 $CliBundle。"
    }
    Write-Ok "CLI 构建完成"
}

# ---------------------------------------------------------------- 6. 自检
Write-Step "6/7 自检：formalize 能出结果"
$sanitySentence  = 'sw shall satisfy x'
$sanityExpected  = '((! LAST) U x)'
Push-Location $ElectronDir
try {
    $sanityOut = (& node './app/cli/fretCLI.main.js' 'formalize' '-l' 'ft-fin' $sanitySentence 2>&1) -join "`n"
    $sanityCode = $LASTEXITCODE
}
catch {
    Pop-Location
    Fail "6/7 自检" "无法运行 CLI：$($_.Exception.Message)"
}
Pop-Location
if ($sanityCode -ne 0) {
    Fail "6/7 自检" "formalize 退出码 $sanityCode。输出：`n$sanityOut"
}
$sanityTrimmed = $sanityOut.Trim()
if ($sanityTrimmed -ne $sanityExpected) {
    Fail "6/7 自检" ("formalize 输出与预期不符。`n  期望: {0}`n  实得: {1}`n  句子: {2}" -f $sanityExpected, $sanityTrimmed, $sanitySentence)
}
Write-Ok "自检通过：'$sanitySentence' -> $sanityTrimmed"

# ---------------------------------------------------------------- 7. 记录
Write-Step "7/7 写戳"
$stamp = @(
    "commit=$PinnedCommit",
    "head=$actualHead",
    "node=$nodeVersion",
    "npm=$npmVersion",
    "built=$(Get-Date -Format o)"
) -join "`n"
Set-Content -LiteralPath $StampFile -Value $stamp -Encoding utf8
Write-Ok "已写 $StampFile"

Write-Host ""
Write-Host "就绪。生成 LTL：" -ForegroundColor Green
Write-Host "  pwsh -File spec/cnl/generate.ps1" -ForegroundColor Green
Write-Host "或手动：" -ForegroundColor Green
Write-Host "  cd .tools/fret/fret-electron" -ForegroundColor Green
Write-Host "  node ./app/cli/fretCLI.main.js formalize -l ft-fin '你的 FRETish 句子'" -ForegroundColor Green
