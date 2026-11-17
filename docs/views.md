# 三视图设计稿（Edit / Assay / Brief）

更新 2026-11-16。**设计稿 + 交付依据**（用户 goal：桌面 GUI）。从 [`0046`](adr/0046-three-views.md) 分化而来。[`0038`](adr/0038-delete-render-layer.md) STOP 已对本目标解除；实现落在 `desktop/`，不恢复 `40ea10b`。三层机制见 [`contract.md`](contract.md)。

## 1. 旧 UI 设计舍弃

`ADR-0015` 的撤回项 曾「撤回 Assay/Edit/Brief+Session 与桌面 Tauri 脚手架」；`ADR-0038` 删除 `web/`＋`desktop/`＋设计快照 41 文件（`style.css` 1059 行、静态稿 885 行、实际被服务的三脸 187 行、演示截图来自静态稿而非应用），废止 0035/0036/0037。**不恢复** git `40ea10b`，**不沿用** 0037「对齐 Claude Code 表面语言」的视觉口径。三视图是全新设计，不是旧稿演化。

舍弃的根由不是风格，是架构：旧层的真相在 CSS 与设计稿里（独立状态、可与应用不符）；新三视图的真相只在链里。

**设计开发文档（2026-11-16 已入库）**：用户偏好 → [`ui-user-preferences.md`](detail/ui-user-preferences.md)；现代前端（Modern Web Guidance）→ [`ui-modern-web.md`](detail/ui-modern-web.md)。仍是人拍板的 fact（可换版本、可当 A/B 臂），**不得**做成自动 scorer（[`0017`](adr/0017-ab-target.md)）。不恢复 `40ea10b`、不沿用 0035/0036/0037。见 [`contract.md`](contract.md) §8。

## 2. 三个视图＝三个 fold_id

`V = fold(chain, fold_id)`：纯派生、可丢、可重算、**不落自身状态**。UI 一律零本地真相。

| 视图 | 定位 | UI 参照 | fold 消费 | 允许的操作 |
|---|---|---|---|---|
| **Edit** | 沉浸生产，人类主动操作 | Marginalia 式双栏＋**逻辑行锚定**；主编辑区左/中＋右边缘批注栏；主区无边框、无工具栏、无行号栏背景色 | 当前受保护内容 的路径字节、`can(op,V)`、逆元清单、行级坐标、批注 fact | 写受保护内容（唯一 command 入口） |
| **Assay** | 审计、实验、讨论方向 | Nord + SMUI 证据审计面板；图标、文本；浏览器渲染大致中置 | 两条链的同名 fold、`first_difference`、`Incomparable(Missing[])`、denial、tip | 只读＋判定，不写受保护内容 |
| **Brief** | **构建态**：瓶装／模块／架构／硬件感设计；**运行态**：看阻塞落点 | **中央** n8n **点状网格**画布＋**左右外围**（调参／操作）；构建与运行可切换 | 任务／模块端口图、条件边、阻塞与重试、plan/call/τ（plan＝端口图） | 构建态画结构；运行态标阻塞；调参不写链；推进写盘与否见 open-questions D1 |

三视图的差别是**消费的可复原信息子集＋允许的操作**，不是「谁在看」。

### 2.1 设计细节

UI 参考源（shadcn.io / Marginalia）、「全部记录」契约、任务=端口图形状、双态与端口定义：**详见 [`detail/views-design.md`](detail/views-design.md)**。

## 5. 边界不变

- `ADR-0017` 三禁仍守：不评分、不判胜负、不自动选优。Assay 的中置单列证据流（图标＋文本）自动满足；`incomparable` 是流中一等状态行，不是错误弹窗。
- `ADR-0038` 第 2 条的 STOP **未解除**：任何渲染层在出现符合 0017 的两臂记录之前不得进入主干；其后果段允许「以两臂举证为前提」重开。解封前置仍是 `ADR-0045` 的投影冷启动续跑验收。
- `ADR-0029` 流水线三 compiler 仍在冻结组，本稿不解冻。

未决条目（Brief 推进是否写受保护内容、臂序列引用、行级 `Edit` 同名消歧、`Incomparable` 与四字段投影合并）已从本稿移出，见 [`open-questions.md`](detail/open-questions.md)。
