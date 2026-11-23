# 外部程序：工具链与效果

> 本文回答两件事：模型能跑哪些程序；`git`、`cargo` 这类命令跑完之后，系统
> 记了什么、能撤到什么程度。
>
> 指令与链的通用规则在 [`FILESYSTEM.md`](FILESYSTEM.md)；本文只讲外部程序。

## 0 两类程序

外部程序按**产物落在哪里**分两档，记账方式完全不同：

| 档 | 产物在哪 | 例子 | 记账 |
|---|---|---|---|
| **工具链** | 世界里（`target/`、`build/`、`dist/`） | `cargo`、`go`、`npm`、`clang`、`cl`、`javac` | 跑前/跑后快照 diff → `fs.*` 正逆对 |
| **效果程序** | 世界之外（`.git/`、daemon、远端） | `git`、`docker`、`kubectl`、`curl` | `ext.effect` 欠条；不假装字节可逆 |

白名单是封闭的。放行一个程序不是「它能跑」，而是「有人验过它的产物会被记成
什么」。要加一种，先给它补两格用例（见 [`../go/cases/README.md`](../go/cases/README.md)）。

## 1 白名单

### 1.1 工具链

| 语言 | 程序 |
|---|---|
| Python | `python3`、`uv`、`pytest` |
| TypeScript / JavaScript | `node`、`npm`、`npx`、`pnpm`、`yarn`、`tsc` |
| Go | `go`、`gofmt` |
| Rust | `cargo`、`rustc`、`rustup` |
| Java | `java`、`javac`、`jar` |
| C / C++ | `clang`、`clang++`、`cl` |

`cl` 在白名单里，测试是 `TestCLIsACCompilerToolchain`。但它依赖 `vcvars64.bat`
提供的 `INCLUDE` / `LIB` / `PATH`；默认 PATH 里没有这些，所以缺口在环境准备，
不是白名单。没有 `vcvars` 时 `cl` 会在编译阶段报错，链上仍按快照 diff 记录。

明确不收：`python` / `py`（Windows 上常是商店占位程序）、`pip` / `pip3`
（安装方式不归我们管）、`dotnet` / `swift` / `kotlinc`（产物形状没人验过）、
`mvn` / `gradle` / `make` / `cmake`、`gcc` / `g++`（C/C++ 只收 clang 与 `cl`）、
`bun` / `deno`、`wget`（网络效果只留 `curl` 一条观察路径）。

### 1.2 效果程序

| 资源 | 程序 | 观察点 |
|---|---|---|
| `git` | `git` | `git status --porcelain` + `rev-parse HEAD` |
| docker / 集群 | `docker`、`docker-compose`、`kubectl`、`helm`、`kind`、`k3s` | `docker images` + `docker ps -a` |
| 网络 | `curl` | 没有本地观察点；命令本身就是身份 |

`kubectl` / `helm` / `kind` / `k3s` 都走 docker daemon 的观察点：它们把状态写进
daemon 或集群，不写进世界。daemon 之外的集群状态看不见。

## 2 执行管线

```
parse → 拍快照 S_before → 取 .reassay 指纹 + 扫链接
      → 跑程序（cwd 是虚拟视角目录，TMP 指向 .reassay/tmp）
      → 拍快照 S_after → 取指纹 + 扫链接
      → diff(S_before, S_after) → fs.* 正逆对
      → observe(资源) → ext.effect 欠条
      → 过门/入链
```

### 2.1 快照与上限

工具链的产物按整棵树 diff。每条命令前后各拍一张快照，成本随文件数线性增长
（约 2.3 ms/文件）。上限由 `REASSAY_MAX_FILES` 配，默认 20 万；**超限时程序
根本不运行**，世界不动，直接报错。这样不会出现「跑完了才发现记不下」。

### 2.2 护栏

外部程序返回后，系统检查两件事：

1. **`.reassay/` 指纹变了吗？** 变了说明程序（或它的子进程）碰了链、隐藏集或
   对象库；这次改动没有入链，报 `ErrWorldMayBeDirty`，保留 pending 记号，让人
   先核对。
2. **世界里多了符号链接/目录联接吗？** 多了就拒绝入链。链接会让后续路径解析
   穿出世界根，逆元可能落到世界之外。

这两条都不是「尽量检测」，是「检测到就拒绝记账」。观察失败本身不打断用户命令；
记账失败必须大声说出来。

### 2.3 临时目录

子进程的 `TMP` / `TEMP` / `TMPDIR` 指向 `.reassay/tmp`，跑前跑后归零。临时目录
不属于可逆性的根：编译器在 TMP 里留几个文件，不该触发「状态被篡改」。

## 3 git

### 3.1 怎么跑

`git` 在白名单里，但被归为**效果程序**，不是工具链。原因是它的状态在 `.git/`，
而 `.git/` 是点开头路径，不在世界里；快照 diff 看不见它。

可以跑任意 `git` 子命令（白名单只限制程序名，不限制子命令），cwd 是当前虚拟
视角目录。常用：

```
git status
git diff
git add -A
git commit -m "…"
git log --oneline -5
git push origin main
```

### 3.2 记什么

跑之前和跑之后各取一次：

- `git status --porcelain`：工作区是否脏；
- `git rev-parse HEAD`：当前提交。

只要 `HEAD` 或脏状态变了，就记一条 **tier 1** 的 `ext.effect`：

| 字段 | 值 |
|---|---|
| `resource` | `git` |
| `identity` | 变化后的 HEAD；没有则用旧 HEAD；都没有则 `index/worktree` |
| `before` / `after` | 旧/新 **HEAD**（只有 HEAD，不含脏状态） |
| `compensation` | `git -C <cwd> reset --hard <旧 HEAD>`，或 `update-ref -d HEAD` |
| `why` | 工作区原本是脏的时，明确警告 `reset --hard` 会冲掉未提交改动 |

`git push` 额外记一条 **tier 2**：工作区和 HEAD 都可以没变，但远端已经收到了。
远端收到什么、被谁拉走，本地看不见，也收不回。

### 3.3 能撤到什么程度

- `git commit`、`git reset`、`git checkout` 这类改本地仓库的效果：撤销时**拒绝**，
  打印补偿命令，由人决定要不要跑。系统不自动 `reset --hard`。
- `git push`：没有可执行逆元；只记欠条，说明补不了。
- 工作区里的文件改动（`git checkout` 改到的文件）仍然在世界内，会作为 `fs.*`
  正逆对入链，可以按字节撤；`.git/` 里的变化不在此列。

### 3.4 观测的边界

- 只观察 `HEAD` 与脏状态；reflog、stash、远端分支、submodule 的内部状态不观察。
- 没有仓库时 `git status` 失败，观察记为 invalid；这时跑 `git init`，因为
  `before`/`after` 都要 valid 才比较，**不会记效果**。这是已知边界，不是「创建型
  效果」。
- 观察命令失败不阻断用户命令；但「效果可能发生了却没记上」这件事不会被伪装成
  成功。

## 4 cargo

### 4.1 怎么跑

`cargo` 是工具链。常用：

```
cargo check
cargo build
cargo test
cargo run
cargo fmt
cargo clippy
```

`cargo` 的产物（`target/`、`Cargo.lock` 的更新、测试生成的临时文件）都在世界里，
所以按快照 diff 记成 `fs.*` 正逆对；没有 `ext.effect`。

### 4.2 记账的形状

- `target/` 下新增/修改的每个文件都是一条写原子；删除的目录/文件按 `fs.rm` /
  `fs.unlink` 记。
- `Cargo.lock` 被改写：按 `fs.splice` 或 `fs.redirect` 记，取决于 diff 形状。
- 测试运行产生的临时文件如果落在 `target/` 或工程内，也会被记；落在
  `.reassay/tmp` 的不记（点开头，不在世界里）。

### 4.3 代价与边界

`cargo build` 可能一次生成上万文件。每条外部命令前后各拍一张整树快照，文件越多
越慢；超过 `REASSAY_MAX_FILES` 时程序不会运行。这是刻意的：宁可拒绝，也不留
「跑完了但记不下」的账。

撤销一次 `cargo build` 会把 `target/` 逐字节撤回到构建前；如果构建前 `target/`
不存在，撤销会把它删掉。构建产物不是源码，但它们在 `S` 里，所以按 `S` 的规则
处理。

## 5 docker、集群与网络

| 程序 | 记什么 | 撤销 |
|---|---|---|
| `docker build` / `run` / `rm` | 镜像 id、容器 id 的 before/after；tier 1 | 拒绝；打印 `docker rm -f` / `docker image rm` |
| `docker-compose` / `kubectl` / `helm` / `kind` / `k3s` | 归到 docker 观察点；只看见本机 daemon 的镜像/容器 | 拒绝；补偿命令由记录给出 |
| `curl` | 一律 tier 2；命令本身就是 identity | 拒绝；说明远端改动看不见、补不了 |

集群里的 Pod、Service、远端数据库不在本机 daemon 的观察范围里；这部分只能记
「跑过这条命令」，不能记「集群变成了什么」。

## 6 失败模式

| 现象 | 系统行为 |
|---|---|
| 程序不存在 / 退出码非 0 | 照常返回输出与退出码；世界改动照常 diff、照常入链 |
| 超时 / 取消 | 返回错误；已经发生的世界改动仍然按快照 diff 记账 |
| `.reassay` 指纹变了 | 不入链，报 `ErrWorldMayBeDirty`，保留 pending |
| 新增符号链接/联接 | 不入链，报链接错误，要求先删链接 |
| 文件数超过 `REASSAY_MAX_FILES` | 程序不运行，世界不动 |
| 观察命令失败 | 不阻断用户命令；效果可能漏记，错误里说明 |
| 效果发生在世界外 | 只记欠条；撤销拒绝，不自动执行补偿 |

## 7 加一个程序

1. 先判断它属于工具链还是效果程序；
2. 工具链：产物必须能被快照 diff 完整表达；效果程序：必须有观察点，否则会
   「能跑但悄悄漏账」；
3. 改 `go/bash/external.go` 的表，同时改 `go/bash/toolchains_test.go` 的反向清单；
4. 在 `go/cases` 补两格用例，证明产物形状被记账；
5. 同步本文 §1 与 `README` 的能力说明；
6. 跑 `go test ./bash ./cases`。
