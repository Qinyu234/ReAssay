# ROADMAP

更新 2026-11-13。索引 [`docs/README.md`](docs/README.md)。

## 目标

Kernel 控验证；Protected＝FS/SQL+语言预替换；External＝event。Agent＝预搭建 entity。指令面＝一道 bash 形脚本（两臂同用）。无渲染层。

## 已收束

P1–P10 + Penguin 调研。

## 已删

D1–D4（Tauri 桌面 + 三脸 UI + 设计快照 + `web/`）与 ADR-0035/0036/0037：外壳与设计稿先于实验结果，属面扩张未举证，2026-11-13 整层删除；可恢复见 git `40ea10b`。

## 候补

两臂接入 model 边车（同一 seed 子树 + 不同 context/工具集）；HistoryRange 截断后 tip 重链。

## 质量

`powershell -File ./scripts/quality.ps1`（本机 `TEMP` 对子进程不可写：跑测试前把 `TEMP`/`TMP` 指到仓内目录）。
