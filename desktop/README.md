# ReAssay Desktop

Edit / Assay / Brief shell per [`../docs/views.md`](../docs/views.md).

Brief = central node canvas + left params / right ops rails. **Build mode** = module / architecture canvas (n8n-style dotted grid). **Runtime mode** = blockage highlights. UI holds no local truth — panes call the `reassay` kernel through Tauri commands.

Frontend prefs: [`../docs/detail/ui-user-preferences.md`](../docs/detail/ui-user-preferences.md). Platform how-to: [`../docs/detail/ui-modern-web.md`](../docs/detail/ui-modern-web.md). Usage gap vs views: [`../docs/archive/desktop-gap.md`](../docs/archive/desktop-gap.md). Taste: [`../shared/UI/README.md`](../shared/UI/README.md).

## Run

```powershell
cd desktop
npm install
npm run tauri dev
```

## Run without a folder dialog (demo / screenshot / regression)

The app opens a workspace only through the native picker. For reproducible launches the shell
reads three boot hints from the process environment (nothing is written to the chain, no state is kept):

```powershell
$env:REASSAY_ROOT = 'C:\path\to\workspace'   # opened on startup
$env:REASSAY_VIEW = 'edit'                   # edit | assay | brief
$env:REASSAY_PATH = 'src/app.py'             # workspace-relative path to open in Edit
.\src-tauri\target\release\reassay-desktop.exe
```

`cargo build --release` alone is not enough — the bundled frontend is only used when the `custom-protocol`
feature is on, which `npm run tauri build -- --no-bundle` (or `npx tauri build --no-bundle`) sets.
A plain `cargo build` links against `devUrl` and shows `ERR_CONNECTION_REFUSED` on localhost:1420.

## Alpha channel (portable, one command)

```powershell
pwsh -File scripts/dist.ps1        # from the repo root; -NoBuild re-packages, -Channel beta makes another
```

Packages `dist/alpha/` (gitignored, rebuilt from source):

| File | Meaning |
|---|---|
| `reassay.cmd` | the entry point — the only command you need to remember |
| `reassay-desktop.exe` | the GUI, same binary as `npx tauri build --no-bundle` |
| `reassay.exe` | the kernel CLI |
| `manifest.json` | channel, stage, promise, kernel and desktop versions, commit, dirty flag, sha256 per file |

**Channel and stage differ.** The channel (`dist/alpha`) is the slot the files are published in; the stage is what
the build promises (`-Stage`, default `pre-alpha`). The current build re-registers on every launch, so the honest
statement is `channel: alpha, stage: pre-alpha, promise: none` — the folder name is not a claim.

| Stage | Promise |
|---|---|
| `pre-alpha` | none: the world is rebuilt from scratch; nothing is preserved across launches |
| `alpha` | sandbox: the world is discardable and may be reset; no compatibility promise |
| `beta` | durable: accounts and chains survive restarts and in-place updates |
| `rc` | frozen: no new event kinds, signed in-place update, downgrade refuses |

```powershell
dist\alpha\reassay.cmd                          # workspace picker
dist\alpha\reassay.cmd C:\path\to\workspace     # open that workspace
dist\alpha\reassay.cmd C:\path\to\workspace brief
dist\alpha\reassay.cmd cli list C:\path\to\workspace
```

Packaging refuses while the app is running — the exe is locked by its own process.

## Bundle (Windows NSIS)

```powershell
cd desktop
npm run tauri build
```

Installer lands under `src-tauri/target/release/bundle/nsis/`.
