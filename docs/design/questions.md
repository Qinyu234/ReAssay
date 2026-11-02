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
