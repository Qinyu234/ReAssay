# Design questions (append-only)

_Contractors and maintainers: add dated entries below. Do not delete answered items; mark **Answered**._

---

### 2026-11-02 — Seed (maintainer)

1. Floating **pet/ball** for human tasks: required in v1 or optional delight later?  
2. Assay graph: prefer time-vertical (git log-like) or free canvas with layout algorithm? **Answered 2026-11-03:** neither is the hero — the axis is the **snapshot chain** with a step scrubber; graphs are supporting view only.  
3. Brief browser panel: embedded webview metaphor vs simple URL preview card? **Answered 2026-11-03:** neither; Browser = read-only snapshot files (`/v1/snapshots/{id}/files/{path}`), no webview.  
4. Dark mode: ship tokens only, or full mockups in v1 package? **Still open** (light-first shipped).

---

### 2026-11-02 — Assay v0.1 drop (design)

Assumptions made in `prototypes/assay.html` that need maintainer confirmation:

1. **Layout default:** shipped time-vertical-friendly free canvas with a `Layout: time ↓ / free ⤢` toggle. Is time-vertical the correct default, or should free canvas lead?
2. **Operator loop:** budget / rate / max-depth modeled as sliders with a live run card. Is "max depth (forks)" a real loop constraint, or invented? Remove if not in kernel vocabulary.
3. **Promote affordance:** "Promote to Edit / Brief" assumes a node can become a published task — does that match the task-fabric model, or is promotion a different verb?
4. **Peek strip:** bottom diff peek is collapsed by default to keep one composition per viewport. Acceptable, or should node detail live in the right rail instead of the inspector card?
5. **Node drag:** nodes are freely repositionable (view-only layout state, not persisted semantics). Confirm dragging has no contract meaning.

**Deferred (maintainer 2026-11-02):** owner could not answer these while the third-face thesis was still forming. v0.1 remains useful (gap to target — not thrown away).

**Resolved by the implemented face (2026-11-03, [interaction-spec.md](interaction-spec.md) §1):**

1. Layout default — **no canvas**: the snapshot chain + scrubber is the primary surface.
2. Operator loop — budget/depth sliders were **not** carried over; dimensions are read-only in v1, and only real grants/approvals appear under Policy.
3. Promote affordance — **not implemented**; the face is read-only (writes stay in Edit/other faces).
4. Peek strip — replaced by the changed-path list + inline parent→step diff in the stage.
5. Node drag — **not implemented** (no graph canvas in v1).

---

### 2026-11-02 — Assay interaction thesis (maintainer / product owner)

**Context:** Owner has not yet found what makes the third face *superior* as currently shown; displayed mode ≠ ideal.

**Working target (not a finished UI spec):**

1. Select **variable dimensions**  
2. Select / **search task sets**  
3. **Eval** system as a primary Assay job  
4. **Policy** optimization against that setup  
5. **Replay every step’s real-time change** — metaphor: **police reviewing surveillance / CCTV**

**Implications for design:** next Assay round should wireframe *replay + dimensions + task set + eval + policy*, not refine free-canvas nodes. Open seed Q2 (“time-vertical vs free canvas”) is the wrong question until replay is primary.

**Still open (narrower, when owner is ready):**

1. What is one concrete “dimension” in v0 (budget? model? tool registry? prompt policy?) — **partly answered 2026-11-03:** the replay demo uses the capability set and path prefixes as read-only axes; a real optimization axis is still open.  
2. Eval: human rubric vs automated score vs both? **Still open** — the face currently shows derived execution counts only and says so.  
3. Replay grain: instruction / tick / tool-call / file-diff — **answered 2026-11-03:** the scrub unit is a **snapshot step** (the chain from `/v1/view`); per-step details are its `changes` plus aligned facts/executions.
