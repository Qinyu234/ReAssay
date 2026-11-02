# `desktop/loader/` — startup splash

Static page shown after Electron opens, before the Python service is ready.

- `index.html` is the only entry; `main.mjs` loads it via `loadFile`, then
  navigates to `http://127.0.0.1:<port>` once `server.json` appears;
- No build step, no Node required to edit copy;
- Failures call `window.reassayError(message)` from the main process.

Entry: [`desktop/`](../README.md) · [kernel notes](../../docs/03-kernel.md).
