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

**Redesign mandate:** greenfield vs legacy `/`. Assay v0.1 was **useful but gap-from-target** — reuse what worked; the IA is now replay + dimensions / task set / eval / policy.

> **Implementation status (2026-11-03):** `/assay` is **kernel-backed**; layout and data mapping are in [interaction-spec.md](interaction-spec.md) §1. The static v0.1 stays under `prototypes/` as visual reference only.

**Owner correction (2026-11-02):** superiority of the third face is **not yet articulated as “graph lab.”** Desired shape is closer to **CCTV / evidence review**:

| Area | Content |
|---|---|
| Primary | **Step replay scrubber** — play/pause/seek a run; show **real-time change at each step** (what moved, what was written, what was decided) |
| Selection | **Variable dimensions** (axes under optimization) + **task set** search/select |
| Systems | **Eval** surface + **Policy** optimization controls |
| Supporting | Published tasks still pickable across faces; compare runs without dumping serial vanity ids |

**Core unit (job):** optimization (incl. performance).  
**Core interaction (feel):** surveillance-style replay of step changes under controlled variation.

**What “good” looks like:**

- First viewport: choose *what* you are looking at (task set / dimensions) and *scrub* evidence — not a decorative node graph.  
- Replay makes step causality obvious (police reviewing monitors).  
- Eval and policy are findable without leaving the Assay job.  
- Deep history via pointers; no firehose of every blob.

**Do not design Assay as:**

- Snapshot list + facts log + pending strip (legacy `/`)  
- Generic analytics KPI dashboard  
- Chat-only “lab”  
- Graph canvas as the *only* story (v0.1 is a useful slice; not sufficient alone)  
- A prettier restyle of the ops workbench

Series/serial ids: low visual priority. Graph views may remain as one supporting view — not the whole brand of the face.

---

## Cross-face

- Same **Human tasks** inbox semantics everywhere.  
- Switching faces must not feel like opening a different product (shared shell, shared brand).  
- Published tasks selectable from Edit, Brief, and Assay.
