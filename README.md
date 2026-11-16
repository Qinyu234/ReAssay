# Reassay

更新 2026-11-16。工作系统实验环境（G1–G4）：[`docs/00-goal.md`](docs/00-goal.md)。**未跳过排期项已交付（CAS / tool_map / 影子增量）；接缝设计见 [`docs/seam-three-blocks.md`](docs/seam-three-blocks.md)；跳过项 [`docs/decision-plan-build-reuse.md`](docs/decision-plan-build-reuse.md)；进度 [`ROADMAP.md`](ROADMAP.md)。**

## 唯一的尺子

**可逆性优先；在这个前提下，bash 能力尽量还原。** 任一操作答不出正逆配对就拒在入口，不为"像 bash"让步。

可逆性的定义只有一句：**日志等价保留了全部信息**，FS 实体只是它的 cache。所以「不可逆」只有三种：日志丢了（`vacuum`）、效应在受保护内容之外（出站、界面）、内容本来就不进链（缓存与派生物）。

## 指令分三处

| 面 | 归谁 | 里面有什么 |
|---|---|---|
| **FS** | 内核原语，受保护 | `cat`/`ls`/`rm`/`cp`/`mv`/`grep`/`sed`/`sort`/`tee`/`mkdir`/`du`/… 受保护内容 = `(path, bytes)`。**只有 fs 相关的词** |
| **SQL** | 内核原语，受保护 | `sql` 子语法 |
| **可注册指令集** | `ServiceTable` 里的**适配器** | 语言工具链、包管理、`curl`、`start`；**第一轮预先构建**，model server 与 human server 共用一张表 |

工具链不在 FS 面里：它们不是 fs 指令，是登记项（`Role::Adapter`——能产指令、不写受保护内容）。这批工具自己的文件也是 FS+SQL 的形式，于是有个元构建的循环，所以第一轮先在场；把它自己建出来是后面的事（[`docs/06-tools.md`](docs/06-tools.md)）。

```
Kernel — Registry/Auth/HLC · Event/Reversibility · Validation/TimeTravel
         |
  +------+------+
  |             |
Protected    External
 FS·SQL      Emitter·Listener
 compilers*  tool adapters
 Full         Event Only
```

\* `pre_substitute`：源 → FS/SQL 指令。**四种语言都落成真的执行步骤**：rust → `rustc` + `./NAME`；go → `go build -o NAME` + `./NAME`；py → `python FILE`；ts → `node FILE`（Node 24 直接擦类型）。

Kernel 验收：forward/backward 重构 · 篡改后复原失败 · `copy_workspace_at(seq)`。

Euler_6：k=6；4032 步；profile 非保护区。

## 现在能跑什么

```bash
reassay mcp-run <root> script.sh          # 只开 Fs + Exec
reassay mcp-run <root> script.sh net,rust # 再加 Net、Rust
```

- **FS 面**：读写、`mkdir -p`、`cp`/`mv`、`grep -rn`/`-v`、`cat a b`、管道（`sort`/`uniq`/`cut`/`head`/`tail`/`wc`/`grep`/`tee`，`tee` 可多目标）、`sed -n p`、`sed -i`（`s`/`d`/`c`/`a`/`i`，`-e` 或多条 `;`）、`find [DIR] -name`、`truncate`、`du`、`diff`、`glob`、`sql`。
- **外部工具**（准入表 → 影子 → 差分合并）：`git`、`cargo`、`go`、`node`/`npm`、`python`/`uv`、`java`/`javac`/`jar`、`curl`、`start`。
- **依赖树是工具链缓存**，不是受保护内容：`npm install` 在 `<state>/deps` 里跑，回受保护树的只有 `package.json` 与 lockfile；跑脚本时用 junction 把它接进影子。
- **`npm run X` 是查表替换**：`scripts.X` 从受保护内容里的 `package.json` 取，展开成一条 argv 再跑；带 shell 语法、环境赋值、或展开后常驻（`dev`/`serve`/`watch`/`preview`）的拒。
- **浏览器按目标分门**：回环地址（`localhost`、`127/8`、`[::1]`）只要 `Exec`；外部主机还要 `Net`，并落一条 `ui/open` 事件。

拒的形状也写清了：`vacuum`、`chmod`/`chown`/`ln`（受保护内容没有 mode/owner/链接）、`stat`（同上：只给字节数与在不在，`wc -c` 和 `ls` 已经给了）、`bash`/`sh`/`sudo`/`wget`、`npx`/`pnpm`/`mvn`/`gradle`/`make`、`go generate`、`node --test`（让 node 自己发现文件，指认不出要扫的那个）。

## 布局

| 树 | 含义 |
|---|---|
| `src/` | Kernel · FS 指令机（`machine.rs`）· SQL 子语法 · 语言预替换 · 用户布局 |
| `src/external/` | 外部工具：准入骨架（`classify_*`）· 影子 · 差分 · `git`/`cargo`/`go`/`node`/`python`/`java`/`curl`/`browser` |
| `src/surface.rs` | 保护面（gitignore 语法）与工具的派生面 |
| `crates/` | `reassay-model` · `reassay-sql`（冻结） |
| `data/fs/` · `data/sql/` | FS 工具 JSON · SQL schema |
| `docs/` | 目标/优先级/评价/ADR；索引 [`docs/README.md`](docs/README.md)；指令表 [`docs/data/commands.json`](docs/data/commands.json) |
| `tests/` | `workflows`（复杂业务脚本）· `hostile`（攻击脚本）· `property`（不变量 + 模糊）· `doc_code`（文档同一性）· `replay_undo_equiv`（差分：重放 == 执行过） |
| `scripts/` | 质量门（`check.ps1`）· 函数级 CRAP（`crap.ps1`）· 变异测试（`mutants.ps1` 全量 / `mutate.ps1` 定向，CI 跑后者） |
| `user/` | 运行期（gitignore）：`accounts/<id>/{profile,projects}` |

## 开发

```bash
pwsh -File ./scripts/check.ps1            # fmt + build + 六组测试（约 15 秒）
pwsh -File ./scripts/check.ps1 -Slow      # 再加上 Euler6 那三个 4032 步的用例（约 110 秒）
pwsh -File ./scripts/check.ps1 -Full      # 加覆盖率与 CRAP 排序
pwsh -File ./scripts/check.ps1 -Mutants   # 加 cargo-mutants 全量（很慢）
cargo run --release --example perf        # 指令性能尺子（每千条的 µs/指令）
```

CI（[`quality.yml`](.github/workflows/quality.yml)）与本地同一条尺子，但只用**能复现的**那几条：`fmt --all`、`cargo test --workspace`、行覆盖率 ≥85%。CRAP 只排序（`scripts/crap.ps1`，函数级；`-Fail` 才当门），变异测试跑定向的 `mutate.ps1`——每个变异体有 240 秒墙钟上限，挂住也算被发现。

六组测试互不替代：单元测试给例子（358），`tests/workflows.rs` 跑一段真的会被写出来的多步脚本（5：建树、条件、`tee`、撤销、重放），`tests/hostile.rs` 用敌意输入打这个面（8：`..`、绝对路径、符号链接、`;`/`$(`/反引号/裸 `&`、无授权工具、超长路径），`tests/property.rs` 给不变量（15，固定种子可复现；`REASSAY_FUZZ_ITERS` 可调到百万级），`tests/doc_code.rs` 查文档承诺与代码是否还对得上（5），`tests/replay_undo_equiv.rs` 查**日志是不是真相**（3：前缀重放 == 真的执行过、`undo(N)` == 重放到 `N-1`、空日志重放为空）。默认门不再跑 Euler6（4032 步、覆盖冻结模块 `account.rs`），它只在 `-Slow` 里。

两臂实验（同一 bash 面脚本，不另设夹具语法）：

```bash
reassay agent <left-root> arm.sh
reassay agent <right-root> arm.sh
reassay trial <left-root> <right-root>
```

文档索引 [`docs/README.md`](docs/README.md)。MIT。
