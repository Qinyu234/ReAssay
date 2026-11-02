# Reassay

> **In the long run we are all dead; contracts, traces, and compensation paths survive.**

A contract-first engineering method for agents that will be wrong, interrupted, and rewritten.
Not a framework. Not an SDK. A set of invariants, a kernel slice that runs, and three product faces that grow on top.

**Stance (Windows-shaped):** prefer durable contracts over clever runtimes — like NT’s contract surfaces, driver/registry boundaries, and middleware that survive process death. Assume **text is enough** for the system of record. Images and video get the naive path for now (no special media pipeline).

---

## Three faces

| Face | Role | Shape |
|---|---|---|
| **Edit** | Real file editing (`/edit`) | Selection delete/replace + caret insert → `edit`/`insert`; **undo = inverse instruction**; right dialog; selection chat |
| **Brief** | Short delegate, high automation (`/brief`) | Minimal: **project + session**, center **bottom dialog**, **model** picker, right **browser + readable files** |
| **Assay** | Ablation / bench / stability (`/assay` design proto) | Graphs + optimization; v0.1 UI prototype static; kernel lab later ([docs/design/](docs/design/README.md)) |

Faces start separate and fuse on purpose later. Product UI is **English only**.
**Executor does not discriminate** human / model / registered tools: published tasks are choosable on all three faces; a collapsible **human task inbox** lives in the top bar, sidebar, and/or floating ball/pet.

### Assay (focus)

- **Core unit: optimization** (including performance work)
- **Critical surface:** graph structure, graph ops, graph display (display often = **git nodes**; git allowlist forbids irreversible ops)
- **Backtest:** model-driven — needs an **operator**; pull call-sites → fork → substitute → re-run
- Series / serial node numbers are secondary; **pointer storage** keeps history from exploding
- Tool registry + model knobs (provider / model / hyperparameters) remain selectable

Kernel seams stay two interfaces: instruction text in, execution record out. Faces compile gestures into that seam; they do not invent a second dialect.

---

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
