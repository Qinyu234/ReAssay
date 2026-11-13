# ROADMAP

更新 2026-11-14。**功能排序见 [`docs/02-priority.md`](docs/02-priority.md)**；本文只记进度。

## 当前

**T0 体感对齐已完成**（判据见 [`docs/02-priority.md`](docs/02-priority.md)）。下一项：**T0b 外部工具**——git 中间件是它的第一个真实消费者。

## 排期中（未开工，按序）

1. **git 中间件**——影子工作区 + `git`↔`fs` 命令映射表（映射关系交 SQL 侧）。
2. **编译器静默替换**——[`0033`](docs/adr/0033-kernel-zones-registry.md) 的预替换。
3. **T0b 四步**——审核 / 影子 / 差异合并成指令 / 丢弃（[`02b`](docs/02b-t0b-external-tools.md)）。
4. **`vacuum`**——X 族唯一缺口，走 [`0034`](docs/adr/0034-dangerous-operation-auth.md) 五步；`sed -i` 的影子+diff 同理。
5. **语言环境**——`go`/`java`/C 未注册；`python`/`node` 已 gated。
6. **ripgrep over 内容寻址库**——前置未满足：`objects/` 仍按路径命名。

## 只做设计，不写实现

记忆系统——[`0040`](docs/adr/0040-agent-memory.md)：调研 + 决定，不展开。

## 已完成（历史）

P1–P10 · Penguin 调研 · D1–D4 桌面与三脸 UI（2026-11-13 整层删除，恢复见 git `40ea10b`）· `src/agent.rs` 三动词夹具（已归并到 `machine`）· 统一分词器与通用重定向（`4d6219d`）· plan 收窄为匹配 + `PlanMap`（`02ed15c`）· 并发排序模块 `order()`（[`0042`](docs/adr/0042-ordering-module-reuse.md)，**尚无消费者**：等 plan 把 `AtomCall` 拼出表来）。

## 冻结

`model` 边车 · `pricing`/`greedy` · SQL 子集 · Euler6/account/session_ops · 渲染层（0038 已删，out of scope）。

## 质量

`powershell -File ./scripts/quality.ps1`（本机 `TEMP` 对子进程不可写：跑测试前把 `TEMP`/`TMP` 指到仓内目录，否则全部伪红）。
