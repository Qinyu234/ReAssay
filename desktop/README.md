# ReAssay Desktop

Edit / Assay / Brief shell per [`../docs/views.md`](../docs/views.md). Brief = central node canvas + left params / right ops rails. UI holds no local truth — panes call the `reassay` kernel through Tauri commands.

## Run

```powershell
cd desktop
npm install
npm run tauri dev
```

## Bundle (Windows NSIS)

```powershell
cd desktop
npm run tauri build
```

Installer lands under `src-tauri/target/release/bundle/nsis/`.
