# ROADMAP

更新 2026-11-16。**功能排序见 [`docs/02-priority.md`](docs/02-priority.md)**；本文只记进度。

## 当前

**已解冻并开工 F06**（2026-11-16 授权 BUILD）：`reassay model` / `reassay model --json`（[`src/projection.rs`](src/projection.rs)）——只读 `V = fold(chain)`，四字段 `tip`/`world`（path + 全量 sha256 + bytes）/`verbs`/`denials` + 无逆元动词静态清单；权限不接 Engine。验收：[`tests/projection_cold_start.rs`](tests/projection_cold_start.rs) 冷启动续跑（只用投影 JSON 装回世界再续跑，终态与单进程逐字节相同）。

设计期产物仍有效：Goal 确认 · [`docs/research/goal-industry-alignment.md`](docs/research/goal-industry-alignment.md) · [`docs/02-priority.md`](docs/02-priority.md) §设计闭合 · [`docs/features.md`](docs/features.md) §2.5。

**T0b 机制已实现**（[`docs/02b-t0b-external-tools.md`](docs/02b-t0b-external-tools.md)、[`docs/06-tools.md`](docs/06-tools.md)）：八门工具全走「准入表 → 影子 → 差异合并」。

口径补齐（2026-11-15）：回测单位＝`Command`、记录形状与塌缩原子化见 [`0048`](docs/adr/0048-command-level-replay.md)；语法层见 [`0049`](docs/adr/0049-grammar-and-proof.md)。

## 排期中（未开工，按序）

1. **三段论接缝形状表**——model server / context worker / MCP（用户新义）＝ `CommandCompiler`；请求/工具面另称 MCP 请求面，含 `emits/records` 形状；PI 可能参考。投影冷启动续跑验收通过后定。
2. **`ripgrep over 内容寻址库`**——前置未满足：`objects/` 仍按路径命名。
3. **git↔fs 映射表**——机制是影子差异，表只做归属与解释，落在 SQL 侧（[`02b`](docs/02b-t0b-external-tools.md)）。
4. **影子成本**——每次外部命令 O(世界) 复制；要增量复制或写时复制。

## 已完成（本轮）

- **F06 / S5 投影切片**——`model` CLI + 冷启动续跑测试（2026-11-16）。

## 只做设计，不写实现

记忆系统——[`0040`](docs/adr/0040-agent-memory.md)：调研 + 决定，不展开。

## 已完成（历史）

P1–P10 · Penguin 调研 · D1–D4 桌面与三脸 UI（2026-11-13 整层删除，恢复见 git `40ea10b`）· `src/agent.rs` 三动词夹具（已归并到 `machine`）· 统一分词器与通用重定向（`4d6219d`）· plan 收窄为匹配 + `PlanMap`（`02ed15c`）· 并发排序模块 `order()`（[`0042`](docs/adr/0042-ordering-module-reuse.md)，**尚无消费者**：等 plan 把 `AtomCall` 拼出表来）· 外部工具八门：影子 + 差异合并 + 准入表 · 网络出口 `curl`（只读子集 + `Net` + 每次一条 `external` 事件）· 界面 `start URL`（`Exec` + `ui/open`）· 保护面 `Surface`（gitignore 形）· `runbin` 改回 bash 拼写 `./NAME` · `uv` 当 Python 主入口（`uv python find`/`pin` 收，`install` 拒）。

## 搁置

- **`vacuum`**——不需要现在做（2026-11-14 明确）。它是唯一的真删，没有逆元，要做时先过 [`0034`](docs/adr/0034-dangerous-operation-auth.md) 五步，且得先有对象库引用计数。
- **换一门底层语言**——极端性能方向没有统一生态；底层语言的实质问题是编译器和语言设计。比选语言更划算的是找开源编译器组件与硬件资料来学。软件层面先统一不了，不排期。
- **C/C++**——`Surface` 的通配已够用（`*.o`、`build/**` 可声明），但本机 PATH 上没有 C 编译器，且 C 没有构建清单能自己声明派生面。等 Go/Python/Node/Java 跑通再回头看。

## 冻结

**解封前置一律＝投影通过冷启动续跑验收**（A/B 另需接缝形状表覆盖 `emits/records` 且连续不破）。

| 项 | 现况 |
|---|---|
| A/B 两臂（T1） | 策略性冻结，非能力缺口（架构动态性过强、厂商极端变更、比较对象不稳定） |
| 分叉 / backtest · [`0045`](docs/adr/0045-projection-first.md) 的 B（改写 [`0014`](docs/adr/0014-two-arm-trial-slice.md)/[`0015`](docs/adr/0015-build-or-reuse.md)） | 投影落地前冻结 |
| 渲染层（UI/桌面壳/设计稿） | 旧层按 0038 已删且舍弃；新三视图见 [`0046`](docs/adr/0046-three-views.md)（设计记录，未排期） |
| Warp 兼容接入 | 不拉代码、暂不接；方向只留「回 `(chain, first-difference, verify matched)`，不回分数」 |
| `model` 边车 · `pricing`/`greedy` · SQL 子集 · Euler6/account/session_ops | 保持冻结，不在 T0 路径 |
| 多设备 / 携带云端开发（第 4 类） | 不排期、不预留接口（无场景无设备；见 [`0049`](docs/adr/0049-grammar-and-proof.md)） |

## 质量

`pwsh -File ./scripts/check.ps1`（本机 `TEMP` 对子进程不可写：脚本已把 `TEMP`/`TMP` 指到 `target\_tmp`，否则全部伪红）。门分四层：格式与编译 → 三组测试（单元/属性模糊/文档同一性） → 覆盖率与 CRAP（`-Full`） → 变异测试（`-Mutants`，慢）。

**同一时刻只跑一套测试**：两个 `cargo test` 并行会争 `target/` 的锁，实测会挂死（不是失败，是永远不返回）。
