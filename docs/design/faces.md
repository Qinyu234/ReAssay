# Face specifications — Edit · Brief · Assay

## Edit

| Area | Content |
|---|---|
| Left | File tree / open tabs (VS Code-like density OK) |
| Center | Editor (monospace), dirty/sync affordance |
| Right | **Dialog** column (ongoing conversation about the file / task) |
| Overlay | **Selection chat** when text is selected |
| Top | Face switcher + human task inbox |

**Interactions to design (not pixel-perfect engineering):**

- Select region → delete or replace (destructive clarity).  
- Caret insert.  
- Undo/redo as first-class (visually: history of inverse ops optional later).  
- Sync / pending state when local edits await contract commit.

**Do not:** make “path + textarea + Write button” the hero (legacy ops smell).

---

## Brief

| Area | Content |
|---|---|
| Left / nav | **Project** list + **session** list only |
| Center | Message stream + **bottom composer** |
| Right | **Browser** panel + **readable files** |
| Chrome | **Model** picker (provider, model, thinking/effort) |

**Do not:** duplicate full Edit IDE; heavy multi-tenant org chrome; infinite side tabs.

---

## Assay

**Redesign mandate:** treat Assay as a greenfield surface. The product owner **almost rejects** today’s Assay-facing presentation. Legacy `/` (snapshot / facts / pending / ops console) is a **negative reference** — zero visual lineage, zero information architecture copy.

| Area | Content |
|---|---|
| Primary | **Graph** canvas (nodes/edges; git-flavored history as *one* view of structure, not the whole product) |
| Secondary | Optimization / **operator** controls (tool registry, model knobs, backtest run budget / rate) |
| Supporting | Task pick across faces; compare / fork affordances |

**Core unit:** optimization (quality, budget, rate, tool set, model fitness, …).

**What “good” looks like (targets for designers):**

- First viewport reads as a **lab / graph workspace**, not a console log.  
- Operator role is visible (someone/something steers backtest loops) without burying the graph.  
- Deep history is assumed; UI must not dump every serial blob — pointers / focus, not a firehose.  
- Graph ops and display are first-class; serial node numbers stay secondary.

**Do not design Assay as:**

- Snapshot list + facts log + pending strip (legacy `/`)  
- Generic analytics dashboard with KPI cards  
- Chat-only “lab”  
- A prettier restyle of the current ops workbench

Series/serial ids: low visual priority.

---

## Cross-face

- Same **Human tasks** inbox semantics everywhere.  
- Switching faces must not feel like opening a different product (shared shell, shared brand).  
- Published tasks selectable from Edit, Brief, and Assay.
