# Reassay

更新 2026-11-16。工作系统实验环境（G1–G4）：[`docs/00-goal.md`](docs/00-goal.md)。

**当前主线（已落地）**：桌面 Edit / Assay / Brief（Brief＝构建／运行双态）；F06 投影 · F07 比较；CAS `objects/` + `objects-grep`；`tool_map`；影子增量；F08 `admit_compiled`（语法／不可表达＝编译失败、不写 denial）；F09 `acl`（path×操作预设，`root`＝全权）；磁盘改动**信任 OS**，不做 tip／盘一致断言；**最小工作情景**＝**5×2 单语言**（甜点＋agent；混合／C ABI 延后）；密文过渡＝`Confidential`＋过程替换（[`docs/secrets-kernel.md`](docs/secrets-kernel.md)）；桌面 Edit 已暴露 `permission_id`／confidential。见 [`docs/min-work-scenario.md`](docs/min-work-scenario.md)。拍板 [`docs/decision-plan-build-reuse.md`](docs/decision-plan-build-reuse.md)；进度 [`ROADMAP.md`](ROADMAP.md)。A/B 仍冻结；model streaming 延后。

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
reassay model <root> [--json]             # F06 四字段投影
reassay compare <left> <right> [--json]   # F07 可复原 / 不可比
reassay objects-grep <root> <needle>      # CAS 内容寻址检索
reassay tool-map <root>                   # git↔fs 工具归属表
```

桌面壳：`desktop/`（Tauri）。Brief＝中央画布 + 左参右操；**构建态**画模块／架构，**运行态**看阻塞。见 [`desktop/README.md`](desktop/README.md)、[`docs/views.md`](docs/views.md)。

- **FS 面**：读写、`mkdir -p`、`cp`/`mv`、`grep -rn`/`-v`、`cat a b`、管道（`sort`/`uniq`/`cut`/`head`/`tail`/`wc`/`grep`/`tee`，`tee` 可多目标）、`sed -n p`、`sed -i`（`s`/`d`/`c`/`a`/`i`，`-e` 或多条 `;`）、`find [DIR] -name`、`truncate`、`du`、`diff`、`glob`、`sql`。
- **外部工具**（准入表 → 影子 → 差分合并）：`git`、`cargo`、`go`、`node`/`npm`、`python`/`uv`、`java`/`javac`/`jar`、`curl`、`start`。
- **依赖树是工具链缓存**，不是受保护内容：`npm install` 在 `<state>/deps` 里跑，回受保护树的只有 `package.json` 与 lockfile；跑脚本时用 junction 把它接进影子。
- **`npm run X` 是查表替换**：`scripts.X` 从受保护内容里的 `package.json` 取，展开成一条 argv 再跑；带 shell 语法、环境赋值、或展开后常驻（`dev`/`serve`/`watch`/`preview`）的拒。
- **浏览器按目标分门**：回环地址（`localhost`、`127/8`、`[::1]`）只要 `Exec`；外部主机还要 `Net`，并落一条 `ui/open` 事件。
- **准入**：F08——不可表达形状（自由 shell、`chmod`/`chown`/`ln`、未登记动词等）＝**整段编译失败、不写 denial**；F03——能力／策略拒仍记 denial。F09——`src/acl.rs` path×操作预设（读／写／执行／监测点／历史保护）；`permission_id=root` 全开。完整 `can(op,V)` 接 Engine 仍延后。

拒的形状也写清了：`vacuum`、`chmod`/`chown`/`ln`（受保护内容没有 mode/owner/链接 → F08）、`stat`（同上：只给字节数与在不在，`wc -c` 和 `ls` 已经给了）、`bash`/`sh`/`sudo`/`wget`、`npx`/`pnpm`/`mvn`/`gradle`/`make`、`go generate`、`node --test`（让 node 自己发现文件，指认不出要扫的那个）。

## 布局

| 树 | 含义 |
|---|---|
| `src/` | Kernel · FS 指令机（`machine.rs`）· `admit_compiled` · `acl` · 投影 · CAS `objects` · `tool_map` · SQL 子语法 · 语言预替换 |
| `src/external/` | 外部工具：准入骨架 · 影子／增量 cache · 差分 · `git`/`cargo`/`go`/`node`/`python`/`java`/`curl`/`browser` |
| `src/surface.rs` | 保护面（gitignore 语法）与工具的派生面 |
| `desktop/` | Tauri 桌面壳：Edit / Assay / Brief |
| `crates/` | `reassay-model` · `reassay-sql`（冻结） |
| `data/fs/` · `data/sql/` | FS 工具 JSON · SQL schema |
| `docs/` | 目标/优先级/评价/ADR；索引 [`docs/README.md`](docs/README.md)；指令表 [`docs/data/commands.json`](docs/data/commands.json) |
| `tests/` | `workflows` · `hostile` · `property` · `doc_code` · `replay_undo_equiv` · `projection_cold_start` · `projection_compare` · `roadmap_scheduled` |
| `scripts/` | 质量门（`check.ps1`）· 函数级 CRAP（`crap.ps1`）· 变异测试（`mutants.ps1` 全量 / `mutate.ps1` 定向，CI 跑后者） |
| `user/` | 运行期（gitignore）：`accounts/<id>/{profile,projects}` |

## 开发

```bash
pwsh -File ./scripts/check.ps1            # fmt + build + 默认门（约 15 秒）
pwsh -File ./scripts/check.ps1 -Slow      # 再加上 Euler6 那三个 4032 步的用例（约 110 秒）
pwsh -File ./scripts/check.ps1 -Full      # 加覆盖率与 CRAP 排序
pwsh -File ./scripts/check.ps1 -Mutants   # 加 cargo-mutants 全量（很慢）
cargo run --release --example perf        # 指令性能尺子（每千条的 µs/指令）
```

CI（[`quality.yml`](.github/workflows/quality.yml)）与本地同一条尺子，但只用**能复现的**那几条：`fmt --all`、`cargo test --workspace`、行覆盖率 ≥85%。CRAP 只排序（`scripts/crap.ps1`，函数级；`-Fail` 才当门），变异测试跑定向的 `mutate.ps1`——每个变异体有 240 秒墙钟上限，挂住也算被发现。

默认门测试互不替代：单元（约 372）· `workflows`（5）· `hostile`（8）· `property`（15）· `doc_code`（5）· `replay_undo_equiv`（3）· `projection_cold_start`（2）· `projection_compare`（2）· `roadmap_scheduled`（3）。Euler6 只在 `-Slow`。

两臂实验（同一 bash 面脚本，不另设夹具语法；**策略性 A/B 仍冻结**）：

```bash
reassay agent <left-root> arm.sh
reassay agent <right-root> arm.sh
reassay trial <left-root> <right-root>
```

文档索引 [`docs/README.md`](docs/README.md)。MIT。
