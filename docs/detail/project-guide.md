# 项目实操指南（从 README 下沉）

更新 2026-11-16。README 是导航 index；本页存「现在能跑什么 / 布局 / 开发 / 两臂」的详细清单。入口见 [`../README.md`](../README.md)。

## 现在能跑什么

```bash
reassay mcp-run <root> script.sh          # 只开 Fs + Exec
reassay mcp-run <root> script.sh net,rust # 再加 Net、Rust
reassay model <root> [--json]             # F06 四字段投影
reassay compare <left> <right> [--json]   # F07 可复原 / 不可比
reassay objects-grep <root> <needle>      # CAS 内容寻址检索
reassay tool-map <root>                   # git↔fs 工具归属表
```

桌面壳 `desktop/`（Tauri）：Edit / Assay / Brief；Brief＝中央画布 + 左参右操，构建态画模块、运行态看阻塞（[`views.md`](../views.md)、[`../desktop/README.md`](../README.md)）。

- **FS 面**：读写、`mkdir -p`、`cp`/`mv`、`grep -rn`/`-v`、`cat a b`、管道（`sort`/`uniq`/`cut`/`head`/`tail`/`wc`/`grep`/`tee`，`tee` 可多目标）、`sed -n p`、`sed -i`（`s`/`d`/`c`/`a`/`i`，`-e` 或多条 `;`）、`find [DIR] -name`、`truncate`、`du`、`diff`、`glob`、`sql`。
- **外部工具**（准入表 → 影子 → 差分合并）：`git`、`cargo`、`go`、`node`/`npm`、`python`/`uv`、`java`/`javac`/`jar`、`curl`、`start`。
- **依赖树是工具链缓存**，不是受保护内容：`npm install` 在 `<state>/deps` 跑，回受保护树的只有 `package.json` 与 lockfile；跑脚本用 junction 接进影子。
- **`npm run X` 是查表替换**：`scripts.X` 从受保护内容 `package.json` 取，展开成 argv 再跑；带 shell 语法、环境赋值、常驻（`dev`/`serve`/`watch`/`preview`）的拒。
- **浏览器按目标分门**：回环（localhost、127/8、[::1]）只要 `Exec`；外部主机还要 `Net` 并落 `ui/open` 事件。
- **准入**：F08 不可表达形状（自由 shell、`chmod`/`chown`/`ln`、未登记动词）＝整段编译失败、不写 denial；F03 能力／策略拒记 denial；F09 `src/acl.rs` path×操作预设，`permission_id=root` 全开。

拒的形状：`vacuum`、`chmod`/`chown`/`ln`、`stat`、`bash`/`sh`/`sudo`/`wget`、`npx`/`pnpm`/`mvn`/`gradle`/`make`、`go generate`、`node --test`。

## 布局

| 树 | 含义 |
|---|---|
| `src/` | Kernel · FS 指令机（`machine.rs`）· `admit_compiled` · `acl` · 投影 · CAS `objects` · `tool_map` · SQL 子语法 · 语言预替换 |
| `src/external/` | 外部工具：准入骨架 · 影子／增量 cache · 差分 · `git`/`cargo`/`go`/`node`/`python`/`java`/`curl`/`browser` |
| `src/surface.rs` | 保护面（gitignore 语法）与工具的派生面 |
| `desktop/` | Tauri 桌面壳：Edit / Assay / Brief |
| `crates/` | `reassay-model` · `reassay-sql`（冻结） |
| `data/fs/` · `data/sql/` | FS 工具 JSON · SQL schema |
| `docs/` | 目标/优先级/评价/ADR；索引 [`../README.md`](../README.md)（docs/README）；指令表 `docs/data/commands.json` |
| `tests/` | `workflows` · `hostile` · `property` · `doc_code` · `replay_undo_equiv` · `projection_cold_start` · `projection_compare` · `roadmap_scheduled` |
| `scripts/` | 质量门（`check.ps1`）· CRAP（`crap.ps1`）· 变异（`mutants.ps1` 全量 / `mutate.ps1` 定向） |
| `user/` | 运行期（gitignore）：`accounts/<id>/{profile,projects}` |

## 开发

```bash
pwsh -File ./scripts/check.ps1            # fmt + build + 默认门（约 15 秒）
pwsh -File ./scripts/check.ps1 -Slow      # 加 Euler6 三个 4032 步用例（约 110 秒）
pwsh -File ./scripts/check.ps1 -Full      # 加覆盖率与 CRAP 排序
pwsh -File ./scripts/check.ps1 -Mutants   # 加 cargo-mutants 全量（很慢）
cargo run --release --example perf        # 指令性能尺子
```

CI（`quality.yml`）与本地同一尺子，只用可复现的：`fmt --all`、`cargo test --workspace`、行覆盖率 ≥85%。CRAP 只排序（`-Fail` 才当门），变异跑定向 `mutate.ps1`——每个变异体 240 秒墙钟上限，挂住也算被发现。

默认门测试互不替代：单元（约 372）· workflows(5) · hostile(8) · property(15) · doc_code(5) · replay_undo_equiv(3) · projection_cold_start(2) · projection_compare(2) · roadmap_scheduled(3)。Euler6 只在 `-Slow`。

两臂实验（同一 bash 面脚本；**策略性 A/B 仍冻结**）：`reassay agent <root> arm.sh` ×2 → `reassay trial <left> <right>`。
