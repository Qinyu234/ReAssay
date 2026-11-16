# ROADMAP

更新 2026-11-16。**功能排序见 [`docs/02-priority.md`](docs/02-priority.md)**；本文只记进度。

## 当前

**桌面 GUI 已交付（2026-11-16 goal）**：`desktop/` Tauri 壳，Edit / Assay / Brief 按 [`docs/views.md`](docs/views.md)；产物 `desktop/dist-app/ReAssay.exe` 与 NSIS 安装包。0038 STOP 已对本目标解除。

**三段论接缝形状表（设计）已交付（2026-11-16）**：[`docs/seam-three-blocks.md`](docs/seam-three-blocks.md)——四段 `emits/records` + 可证伪「连续不破」判据；A/B **仍冻结**（设计≠实现验收）。

**排期中三项已交付（2026-11-16）**：内容寻址 `objects/` + `objects-grep`；`tool_map`（git↔fs 归属）；影子 `cache/` 增量。验收 [`tests/roadmap_scheduled.rs`](tests/roadmap_scheduled.rs)。

**决策拍板（2026-11-16）**：见 [`docs/decision-plan-build-reuse.md`](docs/decision-plan-build-reuse.md)——F08 `admit_compiled`；F09 `acl`；磁盘信任 OS；F15 组装松；F16–F18；plan＝端口图；废止「fact 崩塌」。Brief 构建／运行双态已落桌面壳。

F06 / F07 已于 2026-11-16 **交付**（见下「已完成」）。设计期产物仍有效：Goal 确认 · [`docs/research/goal-industry-alignment.md`](docs/research/goal-industry-alignment.md) · [`docs/02-priority.md`](docs/02-priority.md) · [`docs/features.md`](docs/features.md) §2.5。

**语义对齐（2026-11-16）**：文档 + 代码标识符已对齐——`PathBytes` / 投影 `contents` / `StoredEvent`；禁词见 [`docs/reference-es.md`](docs/reference-es.md) §0。C/C++ **禁止纳入**。

**BUILD/REUSE goal**：已裁定且可交付项见测试验收；不确定 / 冲突项只列 [`docs/decision-plan-build-reuse.md`](docs/decision-plan-build-reuse.md)，不偷实现。

**最小工作情景（2026-11-16）**：**5×2 单语言**（每语甜点小项目 + agent 四工具构建）见 [`fixtures/lang-tasks/`](fixtures/lang-tasks/)、[`tests/polyglot_lang_tasks.rs`](tests/polyglot_lang_tasks.rs)；仓内 memory／command 薄面仍在；**混合跨语／C ABI 互调延后**。Model streaming／截断仍延后。

**T0b 机制已实现**（[`docs/02b-t0b-external-tools.md`](docs/02b-t0b-external-tools.md)、[`docs/06-tools.md`](docs/06-tools.md)）：八门工具全走「准入表 → 影子 → 差异合并」。

口径补齐（2026-11-15）：回测单位＝stored event（代码类型名过渡期可仍叫 `Command`）、记录形状与塌缩原子化见 [`0048`](docs/adr/0048-command-level-replay.md)；语法层见 [`0049`](docs/adr/0049-grammar-and-proof.md)。

## 排期中（按序）

（空——F09 挂载已交付；未跳过且已裁定的实现缺口清零。跳过/冻结见决策计划与下「冻结」。）

## 已完成

- **最小工作情景第一刀**（2026-11-16）——[`src/memory.rs`](src/memory.rs)、[`src/abi.rs`](src/abi.rs)、[`src/command_route.rs`](src/command_route.rs)；[`tests/min_work_scenario.rs`](tests/min_work_scenario.rs)；禁 `.cpp`／cmake 门。
- **5×2 单语言任务夹具**（2026-11-16）——[`fixtures/lang-tasks/`](fixtures/lang-tasks/)（每语 sweet＋agent）；[`tests/polyglot_lang_tasks.rs`](tests/polyglot_lang_tasks.rs)；acl `is_secret_path`；**混合／C ABI 互调延后**。
- **分语验证工具箱定形**（2026-11-16）——[`docs/lang-verify-toolkit.md`](docs/lang-verify-toolkit.md)：mut／fuzz／CRAP 主机 REUSE；lint／预编译／性能检查点原则已裁；执行器与 F15 wire **STOP**（open-questions V／G）。
- **密文／kernel 原则**（2026-11-16）——[`docs/secrets-kernel.md`](docs/secrets-kernel.md)：项目机密权（NT 启发）、过程替换、末端／有权披露。
- **密文过渡门**（2026-11-16）——`Capability::Confidential` + [`src/secret.rs`](src/secret.rs)；过程读替换／写需权；[`tests/secret_kernel.rs`](tests/secret_kernel.rs)；S1／S2 最终／S3 仍 STOP。
- **桌面 R4 接线**（2026-11-16）——Edit：`permission_id`／`confidential`；Assay：`objects_grep`／`tool_map_list`。
- **plan 端口图类型**（2026-11-16）——[`src/plan.rs`](src/plan.rs) `PortGraph`／`compile_port_graph`；线性 `Plan` 过渡保留；不写盘、不裁 D1。
- **F09 path×op 挂入写路径**（2026-11-16）——[`src/acl.rs`](src/acl.rs) + `Caps.permission_id`（默认 `root`）在 [`src/machine.rs`](src/machine.rs) 读写／执行入口调用 `allow_path_op`；缺权＝denial（F03）。完整 `can(op,V)` 仍延后。
- **内容寻址 objects + objects-grep / tool_map / 影子增量 cache**（2026-11-16）——[`src/objects.rs`](src/objects.rs)、[`src/tool_map.rs`](src/tool_map.rs)、[`external::Shadow`](src/external/mod.rs)；[`tests/roadmap_scheduled.rs`](tests/roadmap_scheduled.rs)。
- **三段论接缝形状表（设计）**（2026-11-16）——[`docs/seam-three-blocks.md`](docs/seam-three-blocks.md)；A/B 不解封。
- **F07 / S6 可复原 / 不可比**（2026-11-16）——`projection::compare` + `reassay compare [--json]`；缺字段 → `Incomparable(Missing[])`；验收 [`tests/projection_compare.rs`](tests/projection_compare.rs)。
- **F06 / S5 投影切片**（2026-11-16）——`reassay model` / `--json`（[`src/projection.rs`](src/projection.rs)）；冷启动续跑 [`tests/projection_cold_start.rs`](tests/projection_cold_start.rs)。
- **T0 / T0b**——FS 面体感对齐；外部工具八门：准入表 → 影子 → 差异合并。
- P1–P10 · Penguin 调研 · D1–D4 桌面与三脸 UI（2026-11-13 整层删除，恢复见 git `40ea10b`）· `src/agent.rs` 三动词夹具（已归并到 `machine`）· 统一分词器与通用重定向（`4d6219d`）· plan 收窄为匹配 + `PlanMap`（`02ed15c`）· 并发排序模块 `order()`（[`0042`](docs/adr/0042-ordering-module-reuse.md)，**尚无消费者**）· 网络出口 `curl` · 界面 `start URL` · 保护面 `Surface` · `runbin` → `./NAME` · `uv` 作 Python 主入口。

## 只做设计，不写实现

记忆系统——[`0040`](docs/adr/0040-agent-memory.md)：调研 + 决定，不展开。

## 搁置

- **`vacuum`**——不需要现在做（2026-11-14 明确）。它是唯一的真删，没有逆元，要做时先过 [`0034`](docs/adr/0034-dangerous-operation-auth.md) 五步，且得先有对象库引用计数。
- **换一门底层语言**——极端性能方向没有统一生态；比选语言更划算的是找开源编译器组件与硬件资料来学。不排期。
- **C/C++**——**禁止纳入**（用户 2026-11-16：代码库不允许存在 cpp）。不接工具链、不预留接口、不改 `(path, bytes)` 模型；H 组见 [`docs/open-questions.md`](docs/open-questions.md)。

## 冻结

| 项 | 现况 |
|---|---|
| **分叉 / backtest**（S10 / F12） | 投影冷启动验收**已过**（解封前置满足）；**本轮不排期不做**，等 F07 与接缝表节奏 |
| **A/B 两臂**（T1） | 策略性冻结；另需接缝形状覆盖 `emits/records` 且连续不破 |
| **渲染层**（UI/桌面壳/设计稿） | 旧层按 0038 已删且不恢复；**2026-11-16 goal 解封**：按 [`views.md`](docs/views.md) 交付 Edit/Assay/Brief 桌面 GUI |
| **Warp 兼容接入** | 不拉代码、暂不接；方向只留「回 `(chain, first-difference, verify matched)`，不回分数」 |
| **`model` 边车 · pricing/greedy · SQL 子集 · Euler6/account/session_ops** | 保持冻结，不在本刀路径 |
| **多设备 / 携带云端开发**（第 4 类） | 不排期、不预留接口（见 [`0049`](docs/adr/0049-grammar-and-proof.md)） |

## 质量

`pwsh -File ./scripts/check.ps1`（`TEMP`/`TMP` → `target\_tmp`）。默认门：fmt → build → lib（跳过 Euler6）→ workflows / hostile / property / doc_code / replay_undo_equiv / **projection_cold_start** / **projection_compare**；`-Full` 加覆盖率与 CRAP；`-Mutants` 加变异。

**同一时刻只跑一套测试**：两个 `cargo test` 并行会争 `target/` 锁，实测会挂死。
