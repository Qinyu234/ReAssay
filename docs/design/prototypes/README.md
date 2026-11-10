# Optional static prototypes

Static HTML/CSS only. Visual reference — **not** the product runtime.

| File | Role |
|---|---|
| `assay.html` | Assay v0.1 hi-fi (historical). Living face: `go/static/assay.html` |
| `assay-replay.html` | Local assay-replay sketch (if present). Does not ship in the binary |
| `two-arm.html` | Cursor-first two-arm sketch (2026-11-10): one `seq` cursor, arrows + Ctrl-K, rows = steps, world delta only at the cursor. Static, mock data |

The TypeScript `web/` tree is frozen in `archive/web-prototype.tar.gz`. Do not call production APIs from prototypes unless maintainers agree.
