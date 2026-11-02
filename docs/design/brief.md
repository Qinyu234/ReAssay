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
| **Assay** | Optimization lab: graphs, ablation, backtest | Highest product differentiation — **must not look like the current ops/snapshot UI** |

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

### Assay (critical — redesign from scratch)

**Product owner almost rejects the current Assay-facing presentation** (legacy `/` snapshot/facts/tasks console must not be the design target).

Assay is about **optimization** as the core unit (including performance optimization):

- **Graphs:** structure, operations, display (often git-derived nodes; irreversible git ops are soft hygiene when full local history can recompute).  
- **Backtest:** model-operated loops need an **operator** role (budget / rate / tool registry / “new model fitness” — still open; design for the role, not a finished algorithm).  
- Tool registry + model knobs remain selectable.  
- Serial node numbers are secondary; pointer-style history storage is a backend concern — UI should assume deep history without dumping every blob.

Deliver **wireframes + visual system** for Assay as a **lab / graph / optimization** surface — not a commit browser with a task dropdown.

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
- Goal / Eval / Policy productization (post-foundation).  
- Packaging / installers / marketing site (unless separately contracted).

---

## 7. Success criteria

1. A stranger can switch Edit / Brief / Assay and know which job they are in within 3 seconds.  
2. Edit feels like a serious editor + side dialog, not a form that “writes a path.”  
3. Brief feels like a thin agent station (project/session/composer/browser), not a second IDE.  
4. Assay feels like an **optimization / graph lab**, and shares **zero** visual identity with the legacy snapshot ops console.  
5. All visible strings English; tokens documented; light theme complete; dark tokens sketched.

---

## 8. Contacts & review

- Maintainer review on structure + face semantics (this brief).  
- Design review on composition, type, color, motion (2–3 intentional motions max per face).  
- File questions in [questions.md](questions.md). Hand back per [deliverables.md](deliverables.md).
