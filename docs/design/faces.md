# Face specifications — Edit · Brief · Assay

**Authority:** product stance is [`../00-product.md`](../00-product.md). Living UI: `go/static/`.  
**Updated:** 2026-11-09.

---

## Edit

VS Code–shaped, then subtract. Living face: `go/static/edit.html`.

| Area | Content |
|---|---|
| Left | File tree of the tracked world at the current checkpoint |
| Center | Editor (monospace); every edit auto-records as one instruction |
| Right | **Instruction trace** (forward / undo / checkpoint) — not a second product |
| Top | Face switcher + connection status |

**Interactions:**

- Select region → delete or replace (destructive clarity).  
- Caret insert.  
- Undo = replay the recorded inverse through the **same instruction door** (re-authorize, re-record).  
- No explicit Save as the hero gesture.

**Do not:**

- Make “path + textarea + Write button” the hero.  
- Human-task inbox, automation chrome, or a full Copilot product clone.  
- Invent a second instruction dialect beside the kernel grammar.

---

## Brief

Vibe dialog, not an instruction console and not a second IDE. Living face: `go/static/brief.html`.

| Area | Content |
|---|---|
| Left / nav | **Sessions** = journal frames (workspace identity), not a task inbox |
| Center | Message stream + **bottom composer** |
| Right | **Reader** — readable files for the selected frame |
| Chrome | **Model** picker (honest stub until a model is wired) |

**Do not:**

- Duplicate full Edit IDE.  
- Heavy multi-tenant org chrome or infinite side tabs.  
- Pretend a model answered when none is connected.  
- Make “submit a kernel command” the home gesture.

---

## Assay

Four capabilities. Feel: **CCTV / evidence review**. Living face: `go/static/assay.html`.

| Capability | Job | Feel / surface |
|---|---|---|
| **History** | Scrub the checkpoint chain; inspect what changed at a step | Step seek — read-only, never writes history |
| **Reuse** | Treat recorded instructions + outcomes as facts to reuse | Instructions table (text entered the door × version that ran × result) |
| **Backtest** | Same checkpoint, swap **one registered version**, compare | Paired test / `/v1/replay` — temporary two arms |
| **Evidence** | Attribute divergence; never pick a winner | Report with `attribution` only (`selection` forbidden) |

**Not Assay product surfaces** (external caller strategy — may appear as fixture/cut stubs only):

- Task set · Dimensions · Policy · Eval / statistical selection (cut; see `09`)

**What “good” looks like:**

- First viewport: scrub evidence and see causality — not a decorative node graph or KPI dashboard.  
- Variation is over **registered capability versions**, not invented Task/Policy chrome.  
- Deep history via pointers; no firehose of every blob.

**Do not design Assay as:**

- Legacy ops console (`/` snapshot list + facts dump)  
- Generic analytics dashboard  
- Chat-only “lab”  
- Graph canvas as the whole story  
- An optimization-policy control panel (that is external strategy)

Series/serial ids: low visual priority.

---

## Cross-face

- Shared shell and brand: Assay · Edit · Brief switcher; connection status.  
- Switching faces must not feel like opening a different product.  
- No mandatory shared “human tasks” inbox — tasks/compositions belong to external callers.  
- Gestures always compile into the single instruction door when they mutate the world.
