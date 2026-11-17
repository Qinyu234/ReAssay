# ROADMAP

更新 2026-11-16。**功能排序见 [`docs/02-priority.md`](docs/02-priority.md)**；本文只记进度，历史明细见 [`docs/detail/roadmap-history.md`](docs/detail/roadmap-history.md)。

## 当前

- **桌面 GUI 已交付**（2026-11-16 goal）：`desktop/` Tauri 壳，Edit / Assay / Brief 按 [`docs/views.md`](docs/views.md)；产物 `desktop/dist-app/ReAssay.exe` 与 NSIS 包。0038 STOP 已对本目标解除。
- **三段论接缝形状表（设计）已交付**：[`seam-three-blocks.md`](docs/detail/seam-three-blocks.md)——四段 `emits/records` + 可证伪「连续不破」判据；A/B **仍冻结**（设计≠验收）。
- **排期中三项已交付**：CAS `objects/`+`objects-grep`、`tool_map`、影子 `cache/` 增量；验收 `tests/roadmap_scheduled.rs`。
- **最小工作情景**：5×2 单语言（每语甜点 + agent 四工具），`fixtures/lang-tasks/`；混合/C ABI、model streaming／截断延后。
- **F06 / F07 已交付**：投影切片 + 可复原/不可比。设计期产物仍有效（Goal 确认、行业对位、优先级、features §2.5）。
- **语义对齐**：`PathBytes` / 投影 `contents` / `StoredEvent`；禁词见 [`reference-es.md`](docs/detail/reference-es.md) §0。C/C++ **禁止纳入**。

## 排期中

空——F09 挂载已交付；未跳过且已裁定的实现缺口清零（跳过/冻结见下）。

## 冻结

| 项 | 现况 |
|---|---|
| 分叉 / backtest（S10/F12） | 投影冷启动验收**已过**（前置满足）；本轮不排期，等 F07 与接缝节奏 |
| A/B 两臂（T1） | 策略性冻结；另需接缝覆盖 `emits/records` 且连续不破 |
| 渲染层 | 旧层按 0038 已删不恢复；2026-11-16 goal 解封交付三视图桌面 GUI |
| Warp 兼容 | 不拉代码不接；只留「回 `(chain, first-difference, verify matched)`，不回分数」 |
| model 边车 · pricing/greedy · SQL 子集 · Euler6/account/session_ops | 保持冻结 |
| 多设备/携带云端（第 4 类） | 不排期、不预留接口（ADR-0049） |

## 搁置 / 只做设计

- `vacuum`：不做（唯一真删、无逆元；要做先过 ADR-0034 五步 + 对象库引用计数）。
- 换底层语言：不排期；比选语言更划算的是找编译器组件与硬件资料学。
- 记忆系统：只调研+决定（ADR-0040），不展开。

## 质量

`pwsh -File ./scripts/check.ps1`（`TEMP`/`TMP`→`target\_tmp`）。默认门：fmt → build → lib（跳 Euler6）→ workflows / hostile / property / doc_code / replay_undo_equiv / projection_cold_start / projection_compare；`-Full` 加覆盖率与 CRAP；`-Mutants` 加变异。**同一时刻只跑一套测试**（两个 cargo test 争 `target/` 锁会挂死）。
