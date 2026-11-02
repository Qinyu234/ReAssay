# Reassay

**以可优化性为第一约束的 Agent 工程方法。**

不是框架，不是 SDK，不是产品。是**一套判据 + 一份设计 + 一条可运行的纵向切片**，用来回答：

> **在模型不完全可靠的前提下，如何让整个工作系统仍然可用、可理解、可纠正、可优化？**

**现在的位置：** 设计文档可读，kernel 可跑；真实工作台在 `/`，新界面骨架在 `/preview`（纯前端 mock）。

---

## 30 秒导航

| 我想…… | 入口 |
|---|---|
| 先知道这个项目**要什么** | [01 需求](docs/01-requirements.md)（**唯一判据来源**，v0.1 草案） |
| 看**层级与模块边界** | [02 架构](docs/02-architecture.md)（候选；L0–L6） |
| 看**为什么这样组装** | [04 设计](docs/04-design.md)（路线 1：git 存史 + PostgreSQL 台账） |
| 看 **kernel 实际做了什么** | [03 kernel](docs/03-kernel.md)（实现记录、机制来源、留白） |
| 看**代码长什么样** | [05 模块地图](docs/05-module-map.md)（按层摆放现有模块、真实 import 图、每个模块内部实现、散装清单） |
| 看**接口** | [06 接口](docs/06-interface.md)（只有两个：前端产指令文本、后端接指令文本） |
| **跑起来 / 跑测试** | [快速开始](#快速开始) |
| 看**真实工作台** | [任务页](docs/assets/tasks.png) · [快照页](docs/assets/webui.png)；起服务后访问 `/` |
| 看**新 UI 骨架** | [对话](docs/assets/preview.png) · [时间线](docs/assets/preview-timeline.png) · [tick 详情](docs/assets/preview-tick.png) · [IDE](docs/assets/preview-ide.png)；起服务后访问 `/preview` |
| 找**外部证据** | [docs/research](docs/research/README.md) · [REFERENCE](docs/REFERENCE.md) |
| 看**最小工具审计** | [minimal-tools-audit](docs/research/minimal-tools-audit.md)：Pi / mini-swe-agent / DSH 的一手事实 + 四个工具的默认集 |
| 看**参考代码库** | [research/](research/README.md)（只读，不参与构建） |
| 知道**怎么协作** | [.dsh/skills](.dsh/skills/README.md) |
| 看**文档总目录** | [docs/README](docs/README.md)（活文件、冻结区与变更记录） |

如果要按一条线读：**01 → 02 → 04 → 03**。

---

## 当前状态

| 项 | 状态 |
|---|---|
| **阶段** | 设计文档成型；**kernel v1 纵向切片**可运行 |
| **接口** | 只有两个：前端产指令文本、后端接指令文本（`{user_id, command}`）。见 [06 接口](docs/06-interface.md) |
| **真实工作台** | `/`：任务/执行审计、快照历史、文件查看与逐行差异、写入授权、checkpoint、fork；前端不持有权威状态 |
| **新 UI 骨架** | `/preview`：project/session、tick 时间线、任务追踪/发布、IDE 模式；**mock 数据，不调用后端 API** |
| **测试** | **484 个**（473 passed、11 skipped：10 个 PG 测试没有 DSN、1 个 ReFS 测试本机没有卷）；`mypy` 38 个源文件；`tsc --noEmit` 与前端构建通过 |
| **能跑的前缀** | **十个**：`read` / `write` / `edit` / `insert` / `list_dir` / `stat_path` / `stat_blob` / `delete_path` / `move_path` / `copy_path`。**执行类一个都没有**（`run_exec` 还在设计稿） |
| **未定** | 节拍器拍间隔、`authorize` / `verify` 的判定规则、bootstrap agent 形态、运行时抽象（详见 [01 §8](docs/01-requirements.md)） |
| **地基六条**（2026-10-30） | 机密不可读（H5）、内核不可改（H6）、权限只有读/写/执行、执行收敛到最小 bash、heartbeat 并发沿用原型、裁决默认给人（X-14）。**H5/H6 尚无实现；三类权限只是占位**（`IMPLEMENTED=False`），见 [03 §6](docs/03-kernel.md) |

---

## 快速开始

```powershell
# Python 环境（dev 依赖含 pytest / mypy / psycopg / dulwich / duckdb）
uv sync

# 测试
uv run python -m pytest

# 起本地服务；--open 会打开浏览器
uv run python -m reassay.kernel.server --state .state --paths docs --open
```

服务只绑 `127.0.0.1`，URL 与 token 写在 `<state>/server.json`。启动后：

- **真实工作台**：`/`
- **新 UI 骨架**：`/preview`

需要 PostgreSQL 台账测试时，先起库再设 DSN（**具体路径取决于你装的是哪个版本、装在哪**）：

```powershell
$env:REASSAY_TEST_PG_DSN = "postgresql://postgres:<密码>@127.0.0.1:5432/postgres?connect_timeout=5"
uv run python -m pytest
```

没有 `REASSAY_TEST_PG_DSN` 时，10 个 PG 测试**显式跳过**，不伪装成通过。表结构与测试只用到
16 与 18 共有的特性（声明式分区、`SKIP LOCKED`、JSONB、advisory lock），16/17/18 都能跑。

前端改动：

```powershell
cd web
npm install
npm run typecheck
npm run build      # 构建 web/dist（产物入库）
```

桌面壳（Electron）见 [03 §7.3](docs/03-kernel.md) / [desktop/README.md](desktop/README.md)：

```powershell
cd desktop
.\build.ps1
```

---

## 项目地图

```text
Reassay/
├── src/reassay/
│   ├── kernel/            kernel v1（L6 接入 + 本地 HTTP + 台账 + time travel）
│   │   ├── command.py     指令文本：解析 / 写回（纯函数）
│   │   ├── interface.py   Instruction 编解码 + Gateway（只做装配）
│   │   ├── rows.py        ViewState 与行的形状、线上 JSON
│   │   ├── api.py         路由 dispatch()，无 socket
│   │   ├── server.py      127.0.0.1 HTTP，token + Host/Origin 校验
│   │   ├── serve.py       命令行入口（`python -m reassay.kernel.server` 同义）
│   │   ├── tick.py        心跳：两次一组，起跳定基线
│   │   ├── session.py     请求 → 授权 → 执行 → 记录
│   │   ├── state.py       版本化快照、CAS、快照 diff
│   │   ├── persist.py     WAL / 快照链 / 事实 / 动作
│   │   ├── grants.py      grant 数据与默认拒绝（唯一一套判定）
│   │   ├── git_history.py / time_travel.py
│   │   ├── ledger_pg.py   PostgreSQL 三本台账
│   │   └── ...
│   └── __init__.py        空包：所有入口按模块取，不重导出
│
├── web/                   真实工作台（TypeScript + esbuild；dist 入库）
│   ├── src/main.ts        状态与事件绑定
│   ├── src/panel.ts       只读面板（不碰网络）
│   ├── src/command.ts     前端唯一的输出：拼指令文本
│   └── src/preview/       新 UI 骨架（/preview，mock）
├── desktop/               Electron 桌面壳（拉服务、导航窗口、清进程树）
│
├── docs/                  活文档
│   ├── 01-requirements.md 需求与唯一判据
│   ├── 02-architecture.md 层级与边界
│   ├── 03-kernel.md       kernel 实现记录与留白
│   ├── 04-design.md       机制组装与生长顺序
│   ├── 05-module-map.md   模块地图（图版）
│   ├── 06-interface.md    两个接口：指令文本进、执行记录出
│   ├── research/          外部证据
│   ├── testing/           fuzz / 环复杂度 / mutation
│   ├── specs/             早期候选（冻结）
│   └── archive/           历史版本（只读）
│
├── tests/                 437 个测试函数（484 个用例，含参数化）
├── research/              参考代码库（只读，不参与构建）
└── .dsh/skills/           协作 skill（不是产品代码）
```

### 顶层目录（受控）

**版本库中的顶层目录只有这 8 个**，每个都有 README：

| 目录 | README | 角色 |
|---|---|---|
| `src/` | [src/README.md](src/README.md) | Python 包（kernel + 原型） |
| `web/` | [web/README.md](web/README.md) | 真实工作台与 `/preview` |
| `desktop/` | [desktop/README.md](desktop/README.md) | Electron 桌面壳 |
| `docs/` | [docs/README.md](docs/README.md) | 活文档 |
| `tests/` | [tests/README.md](tests/README.md) | 测试与测试方法入口 |
| `scripts/` | [scripts/README.md](scripts/README.md) | mutation / fuzz 工具 |
| `research/` | [research/README.md](research/README.md) | 参考代码库（只读） |
| `.dsh/` | [.dsh/README.md](.dsh/README.md) | 协作 skill（不是产品代码） |

**控制规则：**

- 每个活跃目录层都有 README；只有下面列出的生成/冻结/入口例外；
- 新增顶层目录前，先证明它不能并进上面任何一个；不要把一次任务产物变成新顶层；
- 临时的测试/截图/调试输出放 `.tmp-*` 或仓库外，不留在根目录；
- **生成目录**（`web/dist/`、`desktop/node_modules/`、`desktop/dist/`）不配 README；
- **冻结区**（`docs/archive/*`、`docs/specs/`）不新增文件，由父级 README 指路；
- **资源/配置叶子目录**（`desktop/loader/`）由父级 README 说明；
- `.dsh/skills/*` 的固定入口是 `SKILL.md`，不另设 README。

**代码入口：**

| 想改什么 | 去哪里 |
|---|---|
| 指令文本（解析 / 写回） | [`kernel/command.py`](src/reassay/kernel/command.py) |
| 工具注册表（前缀 / 参数 / 权限） | [`kernel/tools.py`](src/reassay/kernel/tools.py) |
| `edit` / `insert` 的三种改法 | [`kernel/editing.py`](src/reassay/kernel/editing.py) |
| **目录投影**（`list_dir` / `stat_path`） | [`kernel/paths.py`](src/reassay/kernel/paths.py) |
| **三类权限（占位）** | [`kernel/permissions.py`](src/reassay/kernel/permissions.py) |
| 指令契约与 Gateway 装配 | [`kernel/interface.py`](src/reassay/kernel/interface.py) |
| ViewState 与线上 JSON | [`kernel/rows.py`](src/reassay/kernel/rows.py) |
| 本地 HTTP 路由（无 socket） | [`kernel/api.py`](src/reassay/kernel/api.py) |
| 本地 HTTP 传输与鉴权 | [`kernel/server.py`](src/reassay/kernel/server.py)、[`kernel/serve.py`](src/reassay/kernel/serve.py) |
| 心跳（起跳 / 落地） | [`kernel/tick.py`](src/reassay/kernel/tick.py) |
| 授权与判定 | [`kernel/grants.py`](src/reassay/kernel/grants.py)（唯一一套） |
| 快照、CAS、落盘 | [`kernel/state.py`](src/reassay/kernel/state.py)、[`kernel/persist.py`](src/reassay/kernel/persist.py) |
| git commit / fork / undo | [`kernel/git_history.py`](src/reassay/kernel/git_history.py)、[`kernel/time_travel.py`](src/reassay/kernel/time_travel.py) |
| 真实工作台 | [`web/src/main.ts`](web/src/main.ts)、[`web/src/panel.ts`](web/src/panel.ts)、[`web/src/command.ts`](web/src/command.ts)、[`web/src/render.ts`](web/src/render.ts)、[`web/src/api.ts`](web/src/api.ts) |
| 新 UI 骨架 | [`web/src/preview/`](web/src/preview/README.md) |
| 桌面壳 | [`desktop/`](desktop) |
| **还没写的**（`run_exec`、`@from`） | 契约在 [06 §1 / §4](docs/06-interface.md)；执行类**一个都没有** |

更细的模块说明在 [src/README.md](src/README.md) 与 [03](docs/03-kernel.md)。

---

## 文档地图

| 文件 | 回答什么 | 稳定性 |
|---|---|---|
| [docs/README.md](docs/README.md) | 文档总入口、活文件/冻结区、变更记录 | — |
| [01-requirements.md](docs/01-requirements.md) | 要什么、凭什么判定、明确不做什么；**判据只写这里** | 最高；v0.1 草案 |
| [02-architecture.md](docs/02-architecture.md) | L0–L6 层级、模块边界、需求到职责的映射 | 候选；随需求修订 |
| [04-design.md](docs/04-design.md) | time travel 七原语、台账方案、机制选型与生长顺序 | 候选；路线已定 |
| [03-kernel.md](docs/03-kernel.md) | kernel 落了哪一块、机制来源、语义决定与留白 | 实现记录 |
| [05-module-map.md](docs/05-module-map.md) | 每个模块属于哪一层、谁 import 谁、哪里散 | 代码快照；随代码改 |
| [06-interface.md](docs/06-interface.md) | 指令文本文法、后端五步、为什么"每一步能复原" | 契约；对外承诺 |
| [research/](docs/research/README.md) | 外部实践、模块对照、沙箱/存储/策略证据 | 低；会过期 |
| [testing/](docs/testing/README.md) | fuzz + 环复杂度 + mutation 的方法 | 中 |
| [specs/](docs/specs/README.md) | 早期候选形态；**不采纳**，只作追溯 | 冻结 |
| [archive/](docs/archive/README.md) | 历史版本；**只读** | 冻结 |
| [executor-workbench.html](docs/executor-workbench.html) | 桌面开发者工作区 + 任务对话原型 | 设计提案 |
| [design-space.html](docs/design-space.html) | 交互式层级图 | **暂落后于 02**，待重生成 |

---

## 判据与纪律

判据**只在** [01](docs/01-requirements.md) 里，README 不复制：

- 三条总原则：[01 §2](docs/01-requirements.md)
- 硬约束（H1–H6）：[01 §3](docs/01-requirements.md)
- 议题（§6，含 2026-10-30 的 §6.8 九条决定）与未定项（§8）：[01](docs/01-requirements.md)
- 术语表：[01 §9](docs/01-requirements.md)

文档规矩：

1. **判据只写一处**（`01`）。其他地方引用编号，不复制内容。
2. **`archive/` 只读**；引用归档内容时说明它**已被取代**。
3. **活文件不引用归档的章节号**；要么引用文件，要么把内容重新写清楚。
4. 新增文档前先问：**能不能并进 `01`？**

关于 skill：**不要随意创造自己的 skill**；这是要求克制，不是禁止。已装的三个协作 skill 与来源记在 [`.dsh/skills/README.md`](.dsh/skills/README.md)。

---

## 一个历史事故

`docs/architecture/topics.md` 曾在 2026-10-25 的编辑事故中约 **4% 字面丢失**（UTF-8 被按 GBK 重写）。已按“核对重写”重建为 v0.5，**不是逐字复原**；损坏版本留在提交 [`5c712ac`](https://github.com/Qinyu234/ReAssay/commit/5c712ac)。原文件后来在文档收敛中合并，当前没有活文件。

留这段记录，是因为它本身就是“可指认、可回溯、可回退”的反例。

---

## 许可

未定。
