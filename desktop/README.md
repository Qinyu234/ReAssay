# `desktop/` — Electron desktop shell

**Status:** replaces the Tauri/WebView2 shell (2026-11-02). Electron (Chromium),
same family as VS Code. It does not copy the frontend or the kernel: it starts
Python's local HTTP service, then loads that URL in a BrowserWindow.

```text
electron .
  |- find repo root (REASSAY_ROOT or walk up for pyproject.toml)
  |- uv run python -m reassay.kernel --state <state> --paths <paths> --bootstrap-grants
  |- wait for <state>/server.json
  |- window.loadURL(http://127.0.0.1:<port>)
  |- on exit: taskkill /T the child process tree, delete server.json
```

## Layout

| Path | Role |
|---|---|
| `main.mjs` | Electron main: spawn, wait, navigate, cleanup |
| `loader/` | Splash page until the kernel is ready |
| `build.ps1` | `npm install` if needed, then `npm start` |
| `package.json` | `electron` devDependency |

## Prerequisites

- Node.js (`npm`);
- `uv` on PATH (starts the kernel);
- built `web/dist` (checked into the repo).

No Rust, no WebView2 Medium-IL relabel. Electron avoids the DSH Low-IL × WebView2
`E_ACCESSDENIED` path that forced the old Tauri staging copy.

## Run

```powershell
cd desktop
.\build.ps1
# or:
npm install
npm start
```

Optional env:

```powershell
$env:REASSAY_ROOT = "D:\ReAssay"          # usually auto-detected
$env:REASSAY_STATE = "C:\path\to\state"   # default <repo>\.reassay
$env:REASSAY_PATHS = "docs"               # prefixes separated by ;
```

`--bootstrap-grants` seeds `human:web` write/exec grants once if `grants.jsonl` is missing.

## Not

- Not an installer / packaged `.exe` yet (dev `electron .` only; packaging later);
- Does not bundle Python: needs the repo + `uv`;
- Holds no semantics: the window is `web/dist` over the same HTTP contract.

## Why Electron

VS Code-as-IDE and in-app browser are expected later; sharing Chromium/Electron
avoids a second desktop runtime and the WebView2 integrity trap under DSH.
