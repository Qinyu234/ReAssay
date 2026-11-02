# Reassay

> **In the long run we are all dead; contracts, traces, and compensation paths survive.**

A contract-first engineering method for agents that will be wrong, interrupted, and rewritten.
Not a framework. Not an SDK. A set of invariants, a kernel slice that runs, and three product faces that grow on top.

**Stance (Windows-shaped):** prefer durable contracts over clever runtimes — like NT’s contract surfaces, driver/registry boundaries, and middleware that survive process death. Assume **text is enough** for the system of record. Images and video get the naive path for now (no special media pipeline).

---

## Three faces

| Face | Role | Copy / invent |
|---|---|---|
| **Edit** | Where you actually edit files | Almost a **VS Code + Copilot sidebar** shape; **intercept edit events** (every change is a contract event, not a silent buffer) |
| **Brief** | A few lines with an agent, then delegate; high automation | Copy current **VS Code agent / chat** structure (including the newer layout) |
| **Assay** | Architecture ablation, testbench, stability — the design focus | **Ours** |

Faces start separate and fuse on purpose later. Product UI is **English only**.

### Assay (focus)

Selectable knobs today (growing):

- **Tool registry** (what may run)
- **Model** — provider, model id, hyperparameters (e.g. thinking)
- **Fork** any moment; **merge** at arbitrary times on a **causal time graph** (each new node **+1**; same step: +1 in fixed order; build the tree, keep ids naive)
- **Backtest-style replay:** pull every call site of a registered script into forks, substitute the causally related script, re-run — auto backtest loops
- **Pointer storage** so history does not explode (share blobs; store edges / pointers, not full copies)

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
