# 产品定义（唯一权威）

更新 2026-11-05。与任何旧文档冲突时以本文件为准。

## 主干

**一句话**：做一个 event-sourced、支持 time travel 与反事实回测的 agent 运行时——让历史执行可以被 fork、换工具、重跑、归因，且数据完全可导出。

**定位**：不是 agent 框架，是给 agent 加「可回测性」的运行时层。诚实定位＝单机、文字优先、最小核心的开发者小工具；「数据主权」是能力的结果，不是产品名。

**用户**：需要验证「换工具 / 换策略会不会更好」的 agent 开发者。只想跑起来一个 agent 的人不是用户。

**价值排序**（是排序不是愿望）：① 反事实回测（差异化假设）② 可信度（不可复现显式报出，宁可说复现不了）③ 数据主权（append-only 开放格式、可导出）④ 安全边界。①②冲突时保 ① 的机制、保 ② 的诚实；③④ 任何时候不为 ① 让步。

**边界**：通用 agent 编排平台、多模态深度处理、全局虚拟时钟、大而全 tool 抽象、三套隔离视图、message 层自定义，都不做或晚做。

**MVP 唯一硬指标**：快照 → fork → 换工具 → 重跑 → diff → 归因 跑通一次。闭环不通，不加任何新功能。**现状：fork 一环未实现**（journal 是单线，回测是在同一个 checkpoint 上跑两臂），所以这条硬指标今天不算达成。

**一句话风险**：滑成「日志 + 重放系统」；fork / override 一推迟就失去差异化。

**犹豫时问**：这一步是否让闭环更可信或覆盖更广？不是就停。

## 实现

演进路线以根目录 [ROADMAP.md](../ROADMAP.md) 为准（**Assay → Edit（VS Code）→ Brief**，Go 重写、快速开发）；本文件只保留定位、判据与 MVP 硬指标。

闭环（Go 主干现状）：`go/store.go`（内容寻址 + append-only 日志）、`go/exec.go`（每步一条指令、一次授权、一帧）、`go/backtest.go`（同 checkpoint + pin 输入 + 换版本 → 重跑 → diff → 只归因）。HTTP：`POST /v1/backtests`、`POST /v1/commands`。

**fork 未实现**：没有分叉树，只有同一 checkpoint 上的两臂对照；可换的臂也只有本仓库注册的版本（`read@v1..v3`、`write@v1`）。这两条是当前与「自己的 agent 历史」之间最大的距离，记在 ROADMAP。

两条不肯让步：配对必须真的成对（同 checkpoint、同任务）；`Conclusion.claim` 拒绝 `selection`——运行时只给证据，不给「该选哪个」。

## 分支细节

**2026-11-05 晚：统计/实验层整条剪除**（路线 3 不再推进）。CIEL 的 checkpointed paired intervention 曾作为方向，但其统计口径 6 项未落地，把半成品层留在主干里比没有更坏——处置记在 09。产品当前只给闭环机制证据，不做统计选优。

两次裁决：归因 ≠ 选择；授权＝匹配版本 + 时间段 + 时间因果图（`no_grant` / `not_yet` / `expired` / `not_causal`）。replay（沿用父线输出、不许改）vs explore（重新取、可换工具）：replay 下任何差异即 `ReplayDivergence`，不许继续归因。原文见 git 历史。
