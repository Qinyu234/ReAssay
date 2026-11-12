# ROADMAP

更新 2026-11-12。权威索引 [`docs/README.md`](docs/README.md)。  
本轮排期已按提案默认勾选（用户授权推进）。参考调研：[`docs/research/penguin-harness.md`](docs/research/penguin-harness.md)。

## 目标

Kernel 控制验证；Protected＝FS/SQL + 语言预替换；External＝Emitter/Listener。Agent 框架＝预搭建 entity。Euler6；UI＝Assay/Edit/Brief + Session。

## Gate

| gate | 状态 |
|---|---|
| 需求 | 00 / 01 / 12 |
| 设计 | 0015–0023、0025–0036 accepted；0024 rejected；0029＝流水线地图 accepted |
| 交付 | 见下「本轮」 |

## 本轮（进行中）

| ID | 项 | 状态 |
|---|---|---|
| P1 | Assay scrub on Monitor seq（[`0036`](docs/adr/0036-assay-scrub-monitor-seq.md)） | **已做**（`/api/log`·`/api/world` + Assay ◀▶） |
| P2 | Session 并入三脸 topbar | **已做** |
| P3 | 0029 拍板 | **accepted**（地图，非完成证明） |
| — | PenguinHarness 调研 | **已做** → `docs/research/penguin-harness.md` |

## 候补（不自动开工）

P4 Bus/HLC 收束 · P5 hash 链 · P6 Tauri 脚手架 · P7 danger 执行接线 · P8 外语言 run 事件。

## 已交付基线

Kernel 分区 / danger 门 / Euler6 / session_ops / 三脸壳 / 计价 SQL / REUSE 旁侧。

## 质量

`powershell -File ./scripts/quality.ps1`。
