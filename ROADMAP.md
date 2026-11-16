# ROADMAP

更新 2026-11-16。**功能排序见 [`docs/02-priority.md`](docs/02-priority.md)**；本文只记进度。

## 当前

**下一刀＝三段论接缝形状表**（设计）：model server / context worker / MCP（用户新义）＝ `CommandCompiler`；请求/工具面另称 MCP 请求面，含 `emits/records` 形状；PI 可能参考。A/B 解封另需它连续不破。

F06 / F07 已于 2026-11-16 **交付**（见下「已完成」）。设计期产物仍有效：Goal 确认 · [`docs/research/goal-industry-alignment.md`](docs/research/goal-industry-alignment.md) · [`docs/02-priority.md`](docs/02-priority.md) · [`docs/features.md`](docs/features.md) §2.5。

**T0b 机制已实现**（[`docs/02b-t0b-external-tools.md`](docs/02b-t0b-external-tools.md)、[`docs/06-tools.md`](docs/06-tools.md)）：八门工具全走「准入表 → 影子 → 差异合并」。

口径补齐（2026-11-15）：回测单位＝`Command`、记录形状与塌缩原子化见 [`0048`](docs/adr/0048-command-level-replay.md)；语法层见 [`0049`](docs/adr/0049-grammar-and-proof.md)。

## 排期中（按序）

1. **三段论接缝形状表**——进行中（见「当前」）。
2. **`ripgrep over 内容寻址库`**——前置未满足：`objects/` 仍按路径命名。
3. **git↔fs 映射表**——机制是影子差异，表只做归属与解释，落在 SQL 侧（[`02b`](docs/02b-t0b-external-tools.md)）。
4. **影子成本**——每次外部命令 O(世界) 复制；要增量复制或写时复制。

## 已完成

- **F07 / S6 可复原 / 不可比**（2026-11-16）——`projection::compare` + `reassay compare [--json]`；缺字段 → `Incomparable(Missing[])`；验收 [`tests/projection_compare.rs`](tests/projection_compare.rs)。
- **F06 / S5 投影切片**（2026-11-16）——`reassay model` / `--json`（[`src/projection.rs`](src/projection.rs)）；冷启动续跑 [`tests/projection_cold_start.rs`](tests/projection_cold_start.rs)。
- **T0 / T0b**——FS 面体感对齐；外部工具八门：准入表 → 影子 → 差异合并。
- P1–P10 · Penguin 调研 · D1–D4 桌面与三脸 UI（2026-11-13 整层删除，恢复见 git `40ea10b`）· `src/agent.rs` 三动词夹具（已归并到 `machine`）· 统一分词器与通用重定向（`4d6219d`）· plan 收窄为匹配 + `PlanMap`（`02ed15c`）· 并发排序模块 `order()`（[`0042`](docs/adr/0042-ordering-module-reuse.md)，**尚无消费者**）· 网络出口 `curl` · 界面 `start URL` · 保护面 `Surface` · `runbin` → `./NAME` · `uv` 作 Python 主入口。

## 只做设计，不写实现

记忆系统——[`0040`](docs/adr/0040-agent-memory.md)：调研 + 决定，不展开。

## 搁置

- **`vacuum`**——不需要现在做（2026-11-14 明确）。它是唯一的真删，没有逆元，要做时先过 [`0034`](docs/adr/0034-dangerous-operation-auth.md) 五步，且得先有对象库引用计数。
- **换一门底层语言**——极端性能方向没有统一生态；比选语言更划算的是找开源编译器组件与硬件资料来学。不排期。
- **C/C++**——`Surface` 通配已够用；本机 PATH 无 C 编译器，且无构建清单可声明派生面。等 Go/Python/Node/Java 跑通再回头看。

## 冻结

| 项 | 现况 |
|---|---|
| **分叉 / backtest**（S10 / F12） | 投影冷启动验收**已过**（解封前置满足）；**本轮不排期不做**，等 F07 与接缝表节奏 |
| **A/B 两臂**（T1） | 策略性冻结；另需接缝形状覆盖 `emits/records` 且连续不破 |
| **渲染层**（UI/桌面壳/设计稿） | 旧层按 0038 已删；新三视图见 [`0046`](docs/adr/0046-three-views.md)（未排期）；0038 STOP 未解除 |
| **Warp 兼容接入** | 不拉代码、暂不接；方向只留「回 `(chain, first-difference, verify matched)`，不回分数」 |
| **`model` 边车 · pricing/greedy · SQL 子集 · Euler6/account/session_ops** | 保持冻结，不在本刀路径 |
| **多设备 / 携带云端开发**（第 4 类） | 不排期、不预留接口（见 [`0049`](docs/adr/0049-grammar-and-proof.md)） |

## 质量

`pwsh -File ./scripts/check.ps1`（`TEMP`/`TMP` → `target\_tmp`）。默认门：fmt → build → lib（跳过 Euler6）→ workflows / hostile / property / doc_code / replay_undo_equiv / **projection_cold_start** / **projection_compare**；`-Full` 加覆盖率与 CRAP；`-Mutants` 加变异。

**同一时刻只跑一套测试**：两个 `cargo test` 并行会争 `target/` 锁，实测会挂死。
