# ROADMAP — 更新提案 · 排期重审

状态：**proposal（待评审）** · 更新 2026-11-12  
权威索引 [`docs/README.md`](docs/README.md)。本文**不是**已排定承诺，而是重审输入；通过 gate 设计评审后才改「下一步」为排期。

## 提案动机

1. **UI 设计复活**：Assay / Edit / Brief IA（git `d5f4cf9` Go+htmx）判定仍有效；已拉回 `web/` + `web/design/go-static/`，Session 为第四面。需重审：哪些 Go 模板能力（checkpoint 游标、两臂 scrub）优先迁到现行 Kernel API。  
2. **文档刚对齐代码诚实面**（目标 vs 现况）：Bus/HLC 全门控、hash 链、Tauri 脚手架、销毁执行等仍是缺口——排期须显式选做/缓做。  
3. **0029 仍 proposed**；与 0033 语言 compiler、0018 流水线 compiler 并存，评审前不宜再铺新面。

## 基线（已落地，不重审是否存在）

| 项 | 落点 |
|---|---|
| Kernel 分区 / danger 授权门 / timetravel 验收 | `src/kernel` |
| Euler6 4032 延拓 + 动态模筛 | `src/account` |
| session_ops + 三脸+Session UI 壳 | `session_ops` · `web/` · `reassay-model ui` |
| 计价 SQL + greedy | `crates/reassay-model` |
| REUSE 契约旁侧（含状态列） | `src/*.reuse/` · [`src/REUSE.md`](src/REUSE.md) |

## 提案包（供排期勾选）

| ID | 提案 | 依赖 / 风险 | 建议优先级 |
|---|---|---|---|
| P1 | **UI 深度回迁**：Go `steps`/`cursor`/两臂 scrub → 现行 Engine/Monitor API | 大；需设计切片 ADR | **重审焦点** |
| P2 | Session 面并入三脸视觉系统（共用 topbar/tokens） | 小 | 可随 P1 |
| P3 | 0029 流水线三 compiler **accepted 或撤回** | 与 0033 消歧已写 | 设计 gate |
| P4 | Bus/HLC 收束主路径（Engine 经 Kernel 门） | 0030 现况；行为面变 | 中 |
| P5 | REUSE：`prevHash`/`verifyChain` 补进 `record` | 契约已旁侧 | 中低 |
| P6 | Tauri 脚手架（0035） | 选型已定；非阻塞浏览器 | 低（壳） |
| P7 | danger 步骤 5：销毁执行接线 | 现仅授权门 | 按需 |
| P8 | go/py/ts 预替换后的外部 run 事件规范 | 0033 已诚实 | 低 |

## 排期重审问题（评审时回答）

1. P1 是否压过 P4/P5？（产品面 vs 内核收束）  
2. 三脸是否重新成为**默认入口**（`/`＝Assay），Session 仅对话辅面？——提案默认：**是**。  
3. Tauri（P6）是否挡在 P1 前？——提案默认：**否**，浏览器先深做 IA。  
4. 哪些提案本轮 **STOP**（面单调 / Feature Restraint）？

## 临时「下一步」（提案默认，可推翻）

1. 设计评审本文件 → 勾选本轮包。  
2. 若勾 P1：开短 ADR「Assay scrub on Monitor seq」。  
3. 并行小项：P2 视觉合并；P3 拍板 0029。  
4. P4–P8 入候补，不自动开工。

## 质量

`powershell -File ./scripts/quality.ps1`。核心零依赖；删除优先仍有效——但**三脸设计不在删除之列**（用户裁定仍有效）。
