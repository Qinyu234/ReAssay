# web/ — Assay · Edit · Brief · Session

**设计权威**：git `d5f4cf9` Go+htmx 三脸 IA（游标 / checkpoint / 两臂 scrub）。  
原模板快照：[`design/go-static/`](design/go-static/)。  
现行可跑面：`faces/{assay,edit,brief,session}.html` + `static/{style.css,theme.js,app.js,htmx*,session.js,minimal.css}`——接 `reassay-model ui` API；深度 scrub 待 ROADMAP P1。

```bash
cargo run -p reassay-model -- ui
# http://127.0.0.1:8787/        Assay
# http://127.0.0.1:8787/edit    Edit
# http://127.0.0.1:8787/brief   Brief
# http://127.0.0.1:8787/session Session (Reset/Branch/Compact)
```

桌面壳选型 Tauri（[`docs/adr/0035`](../docs/adr/0035-desktop-shell.md)）；脚手架未建。排期见 [`../ROADMAP.md`](../ROADMAP.md) 提案。
