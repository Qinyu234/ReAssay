# ROADMAP

更新 2026-11-14。**功能排序见 [`docs/02-priority.md`](docs/02-priority.md)**；本文只记进度。

## 当前

**T0b 机制已实现**（[`docs/02b-t0b-external-tools.md`](docs/02b-t0b-external-tools.md)、[`docs/06-tools.md`](docs/06-tools.md)）：八门工具（`git`/`cargo`/`go`/`node`/`python`/`java`/`curl`/`start`）全走「准入表 → 影子 → 差异合并」，网络出站一次授予 + 每次一条事件，界面落 `ui/open`。

下一步是 T1 两臂（[`02-priority.md`](docs/02-priority.md)）与 git↔fs 映射表落 SQL 侧。

## 排期中（未开工，按序）

1. **`ripgrep over 内容寻址库`**——前置未满足：`objects/` 仍按路径命名。
2. **git↔fs 映射表**——机制是影子差异，表只做归属与解释，落在 SQL 侧（[`02b`](docs/02b-t0b-external-tools.md)）。
3. **影子成本**——每次外部命令 O(世界) 复制；要增量复制或写时复制。

## 只做设计，不写实现

记忆系统——[`0040`](docs/adr/0040-agent-memory.md)：调研 + 决定，不展开。

## 已完成（历史）

P1–P10 · Penguin 调研 · D1–D4 桌面与三脸 UI（2026-11-13 整层删除，恢复见 git `40ea10b`）· `src/agent.rs` 三动词夹具（已归并到 `machine`）· 统一分词器与通用重定向（`4d6219d`）· plan 收窄为匹配 + `PlanMap`（`02ed15c`）· 并发排序模块 `order()`（[`0042`](docs/adr/0042-ordering-module-reuse.md)，**尚无消费者**：等 plan 把 `AtomCall` 拼出表来）· 外部工具八门：影子 + 差异合并 + 准入表 · 网络出口 `curl`（只读子集 + `Net` + 每次一条 `external` 事件）· 界面 `start URL`（`Exec` + `ui/open`）· 保护面 `Surface`（gitignore 形）· `runbin` 改回 bash 拼写 `./NAME` · `uv` 当 Python 主入口（`uv python find`/`pin` 收，`install` 拒）。

## 搁置

- **`vacuum`**——不需要现在做（2026-11-14 明确）。它是唯一的真删，没有逆元，要做时先过 [`0034`](docs/adr/0034-dangerous-operation-auth.md) 五步，且得先有对象库引用计数。
- **换一门底层语言**——极端性能方向没有统一生态；底层语言的实质问题是编译器和语言设计。比选语言更划算的是找开源编译器组件与硬件资料来学。软件层面先统一不了，不排期。
- **C/C++**——`Surface` 的通配已够用（`*.o`、`build/**` 可声明），但本机 PATH 上没有 C 编译器，且 C 没有构建清单能自己声明派生面。等 Go/Python/Node/Java 跑通再回头看。

## 冻结

`model` 边车 · `pricing`/`greedy` · SQL 子集 · Euler6/account/session_ops · 渲染层（0038 已删，out of scope）。

## 质量

`pwsh -File ./scripts/check.ps1`（本机 `TEMP` 对子进程不可写：脚本已把 `TEMP`/`TMP` 指到 `target\_tmp`，否则全部伪红）。门分四层：格式与编译 → 三组测试（单元/属性模糊/文档同一性） → 覆盖率与 CRAP（`-Full`） → 变异测试（`-Mutants`，慢）。

**同一时刻只跑一套测试**：两个 `cargo test` 并行会争 `target/` 的锁，实测会挂死（不是失败，是永远不返回）。
