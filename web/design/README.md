# web/design — 已验收 UI 设计快照

来源：`git show d5f4cf9:go/static/*`（Go + htmx 三脸 + steps/cursor）。

| 文件 | 角色 |
|---|---|
| `go-static/assay.html` | Assay：checkpoint 链 + steps 游标 + 两臂 |
| `go-static/edit*.html` | Edit：VS Code 形编辑/trace |
| `go-static/brief.html` | Brief：最小对话/实体 |
| `go-static/steps.html` 等 | htmx 片段 |

现行 `web/faces/*` 复用同一 topbar/faces IA 与 `static/style.css`，数据改走 Rust UI API。完整 Go 模板行为**尚未**全部迁入——见 ROADMAP P1。
