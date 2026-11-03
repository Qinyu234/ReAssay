# Optional static prototypes

Static HTML/CSS only. Source of truth lives here.

| File | Served at (after `web` build) | Notes |
|---|---|---|
| `assay.html` | 不再直接提供 | Assay v0.1 hi-fi design prototype（**历史参考**）。2026-11-03 起 `/assay` 由 `web/src/assay/` 的真实面提供，本文件不再被构建复制 |

`web/build.mjs` no longer copies this file; it builds `web/src/assay/main.ts` instead. Keep the prototype for visual reference only.

Do not call production APIs from prototypes unless maintainers agree.
