# ReAssay Desktop

Edit / Assay / Brief shell per [`../docs/views.md`](../docs/views.md).

Brief = central node canvas + left params / right ops rails. **Build mode** = module / architecture canvas (n8n-style dotted grid). **Runtime mode** = blockage highlights. UI holds no local truth — panes call the `reassay` kernel through Tauri commands.

Frontend prefs: [`../docs/ui-user-preferences.md`](../docs/ui-user-preferences.md). Platform how-to: [`../docs/ui-modern-web.md`](../docs/ui-modern-web.md). Usage gap vs views: [`../docs/desktop-gap.md`](../docs/desktop-gap.md).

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
