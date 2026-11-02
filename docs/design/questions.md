# Design questions (append-only)

_Contractors and maintainers: add dated entries below. Do not delete answered items; mark **Answered**._

---

### 2026-11-02 — Seed (maintainer)

1. Floating **pet/ball** for human tasks: required in v1 or optional delight later?  
2. Assay graph: prefer time-vertical (git log-like) or free canvas with layout algorithm?  
3. Brief browser panel: embedded webview metaphor vs simple URL preview card?  
4. Dark mode: ship tokens only, or full mockups in v1 package?

---

### 2026-11-02 — Assay v0.1 drop (design)

Assumptions made in `prototypes/assay.html` that need maintainer confirmation:

1. **Layout default:** shipped time-vertical-friendly free canvas with a `Layout: time ↓ / free ⤢` toggle. Is time-vertical the correct default, or should free canvas lead?
2. **Operator loop:** budget / rate / max-depth modeled as sliders with a live run card. Is "max depth (forks)" a real loop constraint, or invented? Remove if not in kernel vocabulary.
3. **Promote affordance:** "Promote to Edit / Brief" assumes a node can become a published task — does that match the task-fabric model, or is promotion a different verb?
4. **Peek strip:** bottom diff peek is collapsed by default to keep one composition per viewport. Acceptable, or should node detail live in the right rail instead of the inspector card?
5. **Node drag:** nodes are freely repositionable (view-only layout state, not persisted semantics). Confirm dragging has no contract meaning.

**Superseded / deferred (maintainer 2026-11-02):** owner **cannot answer** these while the third-face interaction thesis is unsettled. v0.1 graph-lab metaphor is **not** the ideal. See next entry. Do not block Edit/Brief on these five.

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

1. What is one concrete “dimension” in v0 (budget? model? tool registry? prompt policy?) — pick a single axis for the first replay demo.  
2. Eval: human rubric vs automated score vs both?  
3. Replay grain: instruction / tick / tool-call / file-diff — which scrub unit first?
