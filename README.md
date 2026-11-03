# Reassay

> **In the long run we are all dead; contracts, traces, and compensation paths survive.**

A contract-first engineering method for agents that will be wrong, interrupted, and rewritten.
Not a framework. Not an SDK. A set of invariants, a kernel slice that runs, and three product faces that grow on top.

**Stance (Windows-shaped):** prefer durable contracts over clever runtimes — like NT’s contract surfaces, driver/registry boundaries, and middleware that survive process death. Assume **text is enough** for the system of record. Images and video get the naive path for now (no special media pipeline).

---

## Three faces (+ two tool faces)

| Face | Role | Shape |
|---|---|---|
| **Edit** | Real file editing (`/edit`) | VS Code structure (48 activity bar / 300 sidebar / 35 tabs / 22 status bar) + right dialog; selection delete/replace + caret insert → `edit`/`insert`; **undo = inverse instruction** |
| **Brief** | Short delegate, high automation (`/brief`) | Minimal: **workspace + session**, real instruction stream, bottom composer, **model** picker (placeholder in this build), right **browser + readable files** |
| **Assay** | Optimization evidence (`/assay`) | **Surveillance-style replay** over the snapshot chain: scrub a run, see the real diff at each step; task set, read-only dimensions, policy summary, eval placeholder ([docs/design/interaction-spec.md](docs/design/interaction-spec.md)) |

**Tool faces:** `/search` (U-3: every content that ever existed, with its tick) and
`/authority` (approvals, grants, tokens). `/` is the legacy ops console — engineering
reference, not a face direction.

Faces start separate and fuse on purpose later. Product UI is **English only**.
**Executor does not discriminate** human / model / registered tools: published tasks are choosable on all faces; a collapsible **human task inbox** lives in the top bar.
Kernel seams stay two interfaces: instruction text in, execution record out. Faces compile gestures into that seam; they do not invent a second dialect.

### Assay (focus)

- **Core unit: optimization** (including performance work).
- **Core interaction (owner correction 2026-11-02):** scrub a run and replay each step's real-time change — evidence replay under controlled variation, **not** graph aesthetics. Graph/git structure can exist underneath; it is not the product metaphor.
- Surfaces: **dimensions** (read-only axes in this build), **task set**, **evidence**, **eval** (placeholder until a frozen case table exists), **policy** (grants + approvals, edited in Access).
- Series / serial node numbers are secondary; **pointer storage** keeps history from exploding.
- Tool registry + model knobs remain selectable; the model picker is a labelled placeholder in this build.

## 30-second map

| Want | Go |
|---|---|
| Judgment / invariants | [docs/01-requirements.md](docs/01-requirements.md) |
| Layers | [docs/02-architecture.md](docs/02-architecture.md) |
| Assembly | [docs/04-design.md](docs/04-design.md) |
| What the kernel does | [docs/03-kernel.md](docs/03-kernel.md) |
| Two interfaces | [docs/06-interface.md](docs/06-interface.md) |
| Module map | [docs/05-module-map.md](docs/05-module-map.md) |
| Experience criteria | [docs/08-experience.md](docs/08-experience.md) |
| **UI/UX design brief (external)** | [docs/design/](docs/design/README.md) |
| Evidence | [docs/research/](docs/research/README.md) |
| Doc index | [docs/README.md](docs/README.md) |

Read order when new: **01 → 02 → 04 → 03**.

---

## Quick start

```powershell
uv sync
uv run python -m pytest -q

# local HTTP (binds 127.0.0.1; URL + token in <state>/server.json)
uv run python -m reassay.kernel --state .reassay --paths docs --bootstrap-grants --open
```

Desktop (Electron shell — same kernel HTTP):

```powershell
cd desktop
.\build.ps1
```

Frontend rebuild (when changing `web/`):

```powershell
cd web
npm install
npm run build
```

Optional Postgres ledger tests: set `REASSAY_TEST_PG_DSN`, then pytest (tests skip cleanly without it).

---

## Layout

```text
src/reassay/kernel/   runnable kernel slice
web/                  Edit / Brief / Assay UI (English); dist checked in
desktop/              Electron shell (spawn kernel, load URL)
docs/                 living design (01 = sole judgment source)
docs/design/          external UI/UX collaboration workspace
tests/                pytest
scripts/              mutation / fuzz helpers
research/             reference trees (read-only, not in build)
.dsh/skills/          collaboration skills (not product)
```

Judgment lives only in **01**. Other docs cite; they do not fork the rules.
Archive and specs are frozen. Product chrome does not speak Chinese.

---

## License

TBD.
