# Optional static prototypes

Static HTML/CSS only. Source of truth lives here.

| File | Served at (after `web` build) | Notes |
|---|---|---|
| `assay.html` | `/assay` | Assay v0.1 hi-fi design prototype — **not** kernel-backed |

`web/build.mjs` copies `assay.html` into `web/dist/`. Face switcher in the prototype navigates to `/edit` and `/brief` when served from the kernel.

Do not call production APIs from prototypes unless maintainers agree.
