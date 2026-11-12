# web/ — Assay · Edit · Brief · Session

**IA**：git `d5f4cf9` 三脸（Assay scrub / Edit / Brief）+ Session。  
**视觉**：Archify Evidence Console token 单向导入（ADR-0037 · [`VISUAL.reuse.md`](VISUAL.reuse.md)）；暗色默认。  
原 Go 模板：[`design/go-static/`](design/go-static/)。  
可跑面：`faces/*` + `static/{style.css,theme.js,app.js,…}` → `reassay-model ui`。

```bash
cargo run -p reassay-model -- ui
# http://127.0.0.1:8787/        Assay
# http://127.0.0.1:8787/edit    Edit
# http://127.0.0.1:8787/brief   Brief
# http://127.0.0.1:8787/session Session (Reset/Branch/Compact)
```

桌面壳选型 Tauri（[`docs/adr/0035`](../docs/adr/0035-desktop-shell.md)）；脚手架未建。排期见 [`../ROADMAP.md`](../ROADMAP.md) 提案。
