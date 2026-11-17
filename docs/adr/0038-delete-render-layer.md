# ADR-0038 删除渲染层（UI · 桌面壳 · 设计稿）

状态：accepted
> **被 [0046](0046-three-views.md) 补充（2026-11-15）**：新三视图设计已另记为设计记录；旧 `web/`/`desktop/` 设计稿**舍弃、不从 git `40ea10b` 恢复**；本 ADR 第 2 条的 STOP 条件（符合 0017 的两臂记录）**未解除**，后果段「以两臂举证为前提」仍为重开前提。
>
> **解封（2026-11-16，用户 goal）**：交付桌面 GUI（按 [`../views.md`](../views.md) Edit/Assay/Brief）获授权；**第 2 条 STOP 对本目标解除**。仍不恢复 `40ea10b`、不沿用 0035/0036/0037 视觉口径；A/B 两臂与三禁（0017）不变；新壳真相只在链 / 投影，UI 零本地真相。

## 背景

G1（缺 A/B 的扩张是错误）、G3（最小核心）、[`12-evaluation-criteria.md`](../detail/12-evaluation-criteria.md)「面单调」与「删除优先」；[`0017`](0017-ab-target.md) §4。2026-11-13 评估结论：渲染层从未产生可比实验结果，却是最大一块手工投入——`web/`＋`desktop/`＋设计快照共 41 个文件，其中 `style.css` 1059 行、`web/design/go-static/` 9 个高保真稿共 885 行，而实际被服务的三脸合计 187 行；演示截图来自静态稿而非应用。视觉口径见原 `0037`（对齐 Claude Code 表面语言），是把门面交给另一产品的色板，非本系统特色。

## 决定

1. **整层删除**：`web/`（faces/static/design）、`desktop/`（Tauri 壳、icons、capabilities、binaries）、`.screenshots/`、`scripts/desktop-{dev,bundle}.ps1`、`crates/reassay-model/src/ui.rs` 与 `ui` 子命令；废止 ADR-0035 / 0036 / 0037。
2. **STOP**：任何渲染层（浏览器面、桌面壳、设计稿、证据面板）在出现符合 0017 的两臂记录之前不得进入主干。
3. **可读面**改为命令行：`records` / `verify` / `trial` / `agent|mcp-run` 的 log 行即唯一界面。
4. **不删**：`ckpt`/`trial`/`monitor` 等内核能力与 `session_ops` 状态机（原 UI 只是它们的消费者）。

## 后果

- 好处：树回到 `src/`＋`crates/`＋`data/`；面单调恢复；不再为一个假应用维护 CSS 与壳。
- 代价：失去可视化；要人读 log。可接受——0017 尚未给出可比的实验，可视化没有对象。
- 恢复：整层可从 git `40ea10b` 取回；本 ADR 不阻止将来**以两臂举证为前提**重开一层。
