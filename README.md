# Reassay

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

| Piece | State |
|---|---|
| **fork**（内容寻址 + manifest 引用，不复制父线全量，不共享可写目录） | shipped — `kernel/fork.py` |
| **虚拟事件发射器**（起点 0 + 相对增量；拍 / 时间只是驱动轴） | shipped — `kernel/emitter.py` |
| **闭环驱动**（换工具 = 新版本 + 新授权 → 重跑 → diff → 归因） | shipped — `kernel/backtest.py` |
| **归因 ≠ 选择**（`Conclusion.claim`；`selection` 被拒） | shipped |
| **授权 = 版本 + 时间段 + 时间因果图**（`not_yet` / `not_causal`） | shipped |
| Assay / Edit / Brief 三个界面 | shipped，尚未接上 fork 闭环（下一步） |
| 副作用工具 + paper world、多 seed 分布、composition 展开 | 未做（路线 2–6） |

> **In the long run we are all dead; contracts, traces, and compensation paths survive.**

## Faces (+ two tool faces)

| Face | Role | Shape |
|---|---|---|
| **Edit** | Real file editing (`/edit`) | VS Code structure (48 activity bar / 300 sidebar / 35 tabs / 22 status bar) + right dialog; selection delete/replace + caret insert → `edit`/`insert`; **undo = inverse instruction** |
| **Brief** | Short delegate, high automation (`/brief`) | Minimal: **workspace + session**, real instruction stream, bottom composer, **model** picker (placeholder in this build), right **browser + readable files** |
| **Assay** | Optimization evidence (`/assay`) | **Surveillance-style replay** over the snapshot chain: scrub a run, see the real diff at each step; task set, read-only dimensions, policy summary, eval placeholder ([docs/design/interaction-spec.md](docs/design/interaction-spec.md)) |

**Tool faces:** `/search` (U-3: every content that ever existed, with its tick) and
`/authority` (approvals, grants, tokens). `/` is the legacy ops console — engineering
reference, not a face direction.

Faces start separate and fuse on purpose later. Product UI is **English only**.
**Executor does not discriminate** human / model / registered tools: published tasks are choosable on all faces; a collapsible **human task inbox** lives in the top bar.
Kernel seams stay two interfaces: instruction text in, execution record out. Faces compile gestures into that seam; they do not invent a second dialect.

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
uv sync
uv run python -m pytest -q            # unit + hypothesis properties
uv run python -m radon cc src -s -a   # complexity (ordering aid, not a verdict)

# mutation testing must run under WSL (mutmut refuses native Windows)
wsl -d Ubuntu-24.04 -- bash scripts/mutate.sh

# local HTTP (binds 127.0.0.1; URL + token in <state>/server.json)
uv run python -m reassay.kernel --state .reassay --paths docs --bootstrap-grants --open
```

Desktop (Electron shell — same kernel HTTP):

```powershell
cd desktop
.\build.ps1
```

Frontend rebuild (when changing `web/`):

```powershell
cd web
npm install
npm run build
```

> **PostgreSQL 后端已删除**（2026-11-04）：`ledger_pg` 与依赖它的 `time_travel`
> 没有任何产品调用路径，按"剔除无关代码"一并移除。存储只有 SQLite 与 git。

---

## Layout

```text
src/reassay/kernel/   runnable kernel slice
web/                  Edit / Brief / Assay UI (English); dist checked in
desktop/              Electron shell (spawn kernel, load URL)
docs/                 living design (01 = sole judgment source)
docs/design/          external UI/UX collaboration workspace
tests/                pytest
scripts/              mutation / fuzz helpers
research/             reference trees (read-only, not in build)
.dsh/skills/          collaboration skills (not product)
```

Judgment lives only in **01**. Other docs cite; they do not fork the rules.
Archive and specs are frozen. Product chrome does not speak Chinese.

---

## License

TBD.
