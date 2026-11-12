# ROADMAP

更新 2026-11-12。权威索引 [`docs/README.md`](docs/README.md)。

## 目标

Kernel 控制验证；Protected＝FS/SQL + 语言预替换；External＝Emitter/Listener。Agent 框架＝预搭建 entity。Euler6；UI＝Assay/Edit/Brief + Session（Evidence Console 视觉）。

## Gate

| gate | 状态 |
|---|---|
| 需求 | 00 / 01 / 12 |
| 设计 | 0015–0037…；0024 rejected |
| 交付 | 见下 |

## 已收束

| ID | 项 | 状态 |
|---|---|---|
| P1–P3 | scrub / Session topbar / 0029 | 已做 |
| P4 | Engine 主路径经 Kernel gate + Bus/HLC（0030） | 已做 |
| P5 | record hash 链（prevHash/hash/verify_chain） | **已做** |
| P6 | Tauri 脚手架 `desktop/`（0035；不在 workspace） | **已做** |
| P7 | danger 销毁执行接线（danger_execute） | **已做** |
| P8 | go/py/ts external_run 事件 | **已做** |
| P9 | Evidence Console token（0037） | 已做 |
| P10 | 系统图 Mermaid `web/design/system-map.html` | **已做** |
| — | PenguinHarness 调研 | 已做 |

## 候补

| ID | 项 |
|---|---|
| — | Tauri 实机 `tauri-shell` 联调 / 签名 |
| — | Evidence Console 更深组件对齐 |
| — | HistoryRange 销毁后 tip 重链策略（现：截断后丢弃后续行） |

## 质量

`powershell -File ./scripts/quality.ps1`。
