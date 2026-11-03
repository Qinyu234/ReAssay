# Reassay — UI/UX design brief (for external collaborators)

**Status:** active  
**Updated:** 2026-11-02  
**Product UI language:** English only  

---

## 1. One-line product

> In the long run we are all dead; contracts, traces, and compensation paths survive.

Reassay is a **contract-first** local agent system: durable traces, compensation paths, and text as the system of record. It is **not** a chat toy and **not** a generic “AI dashboard.”

Windows-shaped mindset: contracts like NT / registry / middleware boundaries that survive process death. Images/video: naive handling only (no media-product scope).

---

## 2. What you are designing

Three **faces** (modes/regions), English chrome, shareable task fabric:

| Face | Job | Design priority |
|---|---|---|
| **Edit** | Where humans actually edit files | High — first real product face |
| **Brief** | Short delegate to an agent; high automation | High — keep **minimal** |
| **Assay** | Optimization / eval / policy with **step replay** (surveillance metaphor) | Highest differentiation — **must not** be ops console **or** free-canvas “graph lab” for its own sake |

Faces start separate and fuse later. Shared: **human task inbox** (collapsible) in top bar and/or sidebar and/or floating ball/pet.

**Executor non-discrimination:** human, model, and registered tools are peers on the same task fabric. Published tasks are choosable from all three faces.

---

## 3. Brand & tone

- Name: **Reassay** (faces labeled exactly: Edit, Brief, Assay).  
- Tone: precise, calm, engineering-serious — not playful SaaS, not “AI purple glow.”  
- Avoid: purple-on-white / indigo gradient clichés; cream+terracotta “AI brochure”; dense broadsheet; emoji-heavy chrome; rounded-full pill spam; multi-layer neon shadows.  
- Prefer: clear typography hierarchy, restrained color, one composition per viewport (not a metric dashboard unless Assay explicitly needs a graph).  
- Dark mode: desired later; deliver light-first tokens that can invert cleanly.

---

## 4. Face summaries (detail in faces.md)

### Edit

- Mental model close to **VS Code + Copilot sidebar**.  
- Editor center; file tree; **right-column dialog**; **selection → contextual chat**.  
- Human edits: selected region **delete / replace**; at caret **insert**.  
- Undo is **inverse instructions**, not a silent private buffer as authority.  
- Engineering spike at `/edit` exists for behavior reference only.

### Brief

Minimal structure only (do not recreate a full IDE inside Brief):

- **Project + session**  
- Center column with **bottom composer**  
- **Model** picker (provider / model / hyperparameters such as thinking)  
- Right: **browser** + **readable files**  

Strip org/workspace chrome and long “therapy chat” as the home experience.

### Assay (critical — direction corrected 2026-11-02)

**Status (2026-11-02):** product owner **could not yet answer** Assay v0.1 micro-questions — third-face superiority was still forming. **Assay v0.1 is useful** but had a clear gap to the ideal interaction.

> **Implementation status (2026-11-03):** the gap is closed enough to build on — `/assay` now implements surveillance-style replay over the snapshot chain, with task set / read-only dimensions / evidence / eval placeholder. See [interaction-spec.md](interaction-spec.md) §1. The v0.1 prototype stays as visual reference, not as the target.

**Negative references (do not chase as the hero):**

- Legacy `/` ops / snapshot console  
- Free-canvas “graph lab” / node-drag as the *whole* product story (v0.1 explores this; valuable, incomplete)

**Working ideal (owner language, 2026-11-02):** Assay should feel like **reviewing surveillance footage** — scrub a run and **replay each step’s real-time change**, while steering optimization:

| Capability | Intent |
|---|---|
| **Variable dimensions** | Choose which axes can vary (what you are optimizing over) |
| **Task set** | Select / search the collection of tasks under study |
| **Eval** | Evaluation system as a first-class surface (not a buried panel) |
| **Policy** | Optimize policy against those tasks + eval |
| **Step replay** | Scrub timeline; inspect **what changed at each step** as it played out |

Optimization remains the core *job*; the core *interaction* is **evidence replay + controlled variation**, not graph aesthetics. Graph/git structure may exist underneath as storage/view options — it is **not** the product metaphor to sell.

**Design next:** keep v0.1 assets; evolve toward surveillance/replay + dimensions/tasks/eval/policy (close the gap). Edit/Brief design can continue in parallel. Do not throw away v0.1.

---

## 5. Shared chrome

- Face switcher: Edit | Brief | Assay.  
- Collapsible **Human tasks** list (assigned to humans). Placement: top and/or sidebar and/or floating affordance (ball/pet — tasteful, optional, not mascot spam).  
- Connection / sync status without ops jargon when possible.

---

## 6. Out of scope for design contractors

- Kernel protocol changes, new HTTP resources, auth model.  
- Inventing Chinese UI or dual-locale product.  
- Replacing instruction grammar (`edit` / `insert` / `write` / …).  
- Inventing kernel Goal/Eval/Policy **protocols** (engineering later) — but Assay **UI** may and should assume Eval + Policy as visible jobs.  
- Packaging / installers / marketing site (unless separately contracted).

---

## 7. Success criteria

1. A stranger can switch Edit / Brief / Assay and know which job they are in within 3 seconds.  
2. Edit feels like a serious editor + side dialog, not a form that “writes a path.”  
3. Brief feels like a thin agent station (project/session/composer/browser), not a second IDE.  
4. Assay feels like **surveillance-style step replay** over a chosen task set, with clear places to pick **dimensions**, run **eval**, and steer **policy** — zero identity with legacy ops `/`, and not a graph playground for its own sake.  
5. All visible strings English; tokens documented; light theme complete; dark tokens sketched.

---

## 8. Contacts & review

- Maintainer review on structure + face semantics (this brief).  
- Design review on composition, type, color, motion (2–3 intentional motions max per face).  
- File questions in [questions.md](questions.md). Hand back per [deliverables.md](deliverables.md).
