# ROADMAP

更新 2026-11-13。**功能排序见 [`docs/02-priority.md`](docs/02-priority.md)**；本文只记进度。

## 当前

**T0 体感对齐**——让 FS 操作与 bash 无差异（8 项缺口见 02-priority）。

## 已完成（历史）

P1–P10 · Penguin 调研 · D1–D4 桌面与三脸 UI（2026-11-13 整层删除，恢复见 git `40ea10b`）· `src/agent.rs` 三动词夹具（已归并到 `machine`）。

## 冻结

`model` 边车 · `pricing`/`greedy` · SQL 子集 · `machine` 图 SM · Euler6/account/session_ops · 渲染层（须先有两臂记录）。

## 质量

`powershell -File ./scripts/quality.ps1`（本机 `TEMP` 对子进程不可写：跑测试前把 `TEMP`/`TMP` 指到仓内目录，否则全部伪红）。
