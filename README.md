# Reassay

> **当前交付入口**：`bash go/build.sh` —— Go + htmx 单 exe（约 14MB，`go:embed` 内嵌 UI）。桌面版：`bash desktop/wails/build.sh`（Wails v3，约 18MB）。两者均无 Python / uv / Node / npm 运行时依赖。`web/`（TS）与旧 Electron 文件已冻结、不再维护；下方 Python 内核与前端说明仅作历史参考。


> **做一个 event-sourced、支持 time travel 与反事实回测的 agent 运行时——
> 让 agent 的历史执行可以被 fork、换工具、重跑、归因，且数据完全可导出。**

**不是又一个 agent 框架，而是给 agent 加"可回测性"的运行时层。**
宣发可以说数据主权（开放格式、可导出、可在他处重放）；
**诚实定位是开发者小工具**：单机、文字优先、最小核心、逐步扩范围。

**唯一硬指标（MVP）**：跑通一次 **快照 → fork → 换工具 → 重跑 → diff → 归因**。
闭环不通，不加任何新功能。——[docs/00-product.md](docs/00-product.md)

**Stance (Windows-shaped):** prefer durable contracts over clever runtimes — like NT’s contract surfaces, driver/registry boundaries, and middleware that survive process death. Assume **text is enough** for the system of record. Images and video get the naive path for now (no special media pipeline).

---

## Where it stands

**活跃主干是 `go/`**（单 exe、纯标准库）；`src/reassay/`、`web/`、`tests/` 冻结为语义参考，不再维护。路线见 [ROADMAP.md](ROADMAP.md)。

| Piece | State |
|---|---|
| **基础 AB 测试**（同 checkpoint、同输入、只换一个变量、两臂都跑、输出 diff） | shipped — `go/backtest.go` |
| **F4 输入钉住**（replay 沿用记录 / explore 现取，不许混） | shipped — `InputSet.Origin`，混用即 `mixed_input` |
| **F8 不可复现显式报出**（replay 有差异就不归因） | shipped — `reproducibility=diverged`，`conclusion` 为空 |
| **持久化 + 格式版本号**（`format.json` + `journal.jsonl` + 内容寻址对象） | shipped，`reassay -read <state>` 不启动运行时也能读 |
| **变体表**（代码常量闭表，表外一律拒） | shipped — `read@1` / `read@2` / `read@3` |
| **归因 ≠ 选择**（`claim=selection` 被拒） | shipped |
| **授权 = 版本 + 时间段 + 时间因果图**（`not_yet` / `not_causal` / `expired`） | shipped |
| Edit / Brief 两个界面 | 未做（阶段 2 / 3） |
| H5 机密不可读 / H6 内核不可改 | **显式 stub**，`stub.go` 里列名，`/v1/health` 里可见 |

> **In the long run we are all dead; contracts, traces, and compensation paths survive.**

## Faces

Three faces, built in this order. Only the first one exists today.

| Face | Role | Shape |
|---|---|---|
| **Assay** | Counterfactual evidence (`/`) | Pick a variant and an input mode, run one paired AB over a checkpoint, read the diff and the divergences. Built. |
| **Edit** | Real file editing | VS Code structure; every save is a new identifiable snapshot; gestures compile into instruction text. **Stage 2, not built.** |
| **Brief** | Short delegate, high automation | Workspace + session, instruction stream, bottom composer. **Stage 3, not built.** |

Faces will share one seam and never invent a second dialect: **instruction text in, execution record out**.
Product UI is **English only**.

## 30-second map

| Want | Go |
|---|---|
| **产品定位（唯一权威）** | [docs/00-product.md](docs/00-product.md) |
| Judgment / invariants | [docs/01-requirements.md](docs/01-requirements.md) |
| Layers | [docs/02-architecture.md](docs/02-architecture.md) |
| Assembly | [docs/04-design.md](docs/04-design.md) |
| What the kernel does | [docs/03-kernel.md](docs/03-kernel.md) |
| Two interfaces | [docs/06-interface.md](docs/06-interface.md) |
| Module map | [docs/05-module-map.md](docs/05-module-map.md) |
| Experience criteria | [docs/08-experience.md](docs/08-experience.md) |
| **UI/UX design brief (external)** | [docs/design/](docs/design/README.md) |
| Evidence | [docs/research/](docs/research/README.md) |
| **How this is tested**（fuzz + 环复杂度 + 变异） | [docs/testing/README.md](docs/testing/README.md) |
| Doc index | [docs/README.md](docs/README.md) |

Read order when new: **00 → 01 → 02 → 04 → 03**.

---

## Quick start

```powershell
# 主干：Go，单 exe，无运行时依赖
bash go/build.sh                     # 或 go build -o go/reassay.exe ./go
.\go\reassay.exe -smoke              # 阶段 1 的自检：闭环 + F4/F8 + 三条拒绝
.\go\reassay.exe                     # http://127.0.0.1:8080（Assay）
.\go\reassay.exe -world docs         # 从真实目录取输入，replay 会检查它是否还冻结
.\go\reassay.exe -read .reassay-go   # 不启动运行时，直接读磁盘状态
```

```powershell
# 冻结的 Python 参考实现（语义参考，不再维护）
uv sync
scripts\run_tests.ps1                # 冻结的契约测试
```

> **PostgreSQL 后端已删除**（2026-11-04）：`ledger_pg` 与依赖它的 `time_travel`
> 没有任何产品调用路径，按"剔除无关代码"一并移除。

---

## Layout

```text
go/                   active trunk: single binary, stdlib only, embedded UI
src/reassay/kernel/   frozen Python reference (semantic only, not maintained)
web/                  frozen Edit / Brief / Assay UI (English); dist checked in
desktop/              frozen Electron shell
docs/                 living design (01 = sole judgment source)
docs/design/          external UI/UX collaboration workspace
tests/                frozen pytest contract set
scripts/              helper scripts
research/             reference trees (read-only, not in build)
```

Judgment lives only in **01**. Other docs cite; they do not fork the rules.
Archive and specs are frozen. Product chrome does not speak Chinese.

---

## License

TBD.
