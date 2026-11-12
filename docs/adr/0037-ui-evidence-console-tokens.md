# ADR-0037 UI 视觉：Archify Evidence Console token（单向）

状态：accepted

## 背景

三脸 IA 有效，观感不足。Archify（[`tt-a1i/archify`](https://github.com/tt-a1i/archify)）`DESIGN.md`＝「Evidence Console」：暗色仪器、mono、语义色。ROADMAP **P9**；0015 REUSE 格式。

## 决定

1. **借**：色板 / 字阶 / 圆角 / 140–200ms 动效口径 → 映射进现有 `web/static/style.css` 的 `--surface-*` / `--signal-*` 等变量。  
2. **默认暗色**（Evidence Console）；`data-theme="light"` 为同位词表浅色。  
3. **语义色**绑分区：focus/nav＝cyan；FS/ok＝green；SQL＝violet（仅标签/边，不作整页主题）；danger/auth＝rose；External＝slate。  
4. **不借**：Archify CLI/viewer/图引擎、整仓、CDN 字体包（用系统 `ui-monospace` 栈）。  
5. **IA 不变**：Assay/Edit/Brief/Session 路由与 API 不动。

## 后果

- 落点：`style.css` + 各 face 默认 `data-theme`；调研旁注可后补。  
- STOP：把产品面改成 Archify 图编辑器。
