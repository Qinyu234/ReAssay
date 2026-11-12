# ROADMAP

更新 2026-11-12。权威索引 [`docs/README.md`](docs/README.md)。

## 目标

Kernel 控制验证；Protected＝FS/SQL + 四语言 compiler（预替换）；External＝Emitter/Listener（event 必）。模拟账户→工作区→session→Euler6 流程。Agent 产品面仍未定。

## Gate

| gate | 状态 |
|---|---|
| 需求 | 00 / 01 / 12 |
| 设计 | 0015–0023、0025–0028、0030–0033 accepted；0024 rejected；0029 proposed |
| 交付 | kernel 分区注册 · compilers 预替换 · src/data · model/sql 边车 |

## 已交付

0030–0033 · `src/kernel`（compilers + timetravel 三验收）· `src/account`（Euler_6 e2e）· `data/fs|sql`。

## 下一步

0029 评审；agent 产品面另议。

## 质量

`powershell -File ./scripts/quality.ps1`。核心零依赖；删除优先。
