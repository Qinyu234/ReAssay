# web/design — 已验收 UI 设计快照

来源：`git show d5f4cf9:go/static/*`（Go + htmx 三脸 + steps/cursor）。

| 文件 | 角色 |
|---|---|
| `go-static/assay.html` | Assay：checkpoint 链 + steps 游标 + 两臂 |
| `go-static/edit*.html` | Edit：VS Code 形编辑/trace |
| `go-static/brief.html` | Brief：最小对话/实体 |
| `go-static/steps.html` 等 | htmx 片段 |

现行 `web/faces/*` 复用同一 topbar/faces IA 与 Evidence Console tokens。  
系统图：[`system-map.html`](system-map.html)（P10，静态 SVG；`/map`）。  
Go 模板行为深度 scrub 见 Assay + 0036。
