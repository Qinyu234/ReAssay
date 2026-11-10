# Reassay — UI/UX design brief (for external collaborators)

**Status:** active  
**Updated:** 2026-11-09  
**Product UI language:** English only  
**Authority:** [`../00-product.md`](../00-product.md) · living UI in `go/static/`

---

## 1. One-line product

> ReAssay is a registration-oriented, reversible execution and experimentation system.

Finite registered instructions, append-only Event / Forward / Backward histories, controlled replay across capability versions. Primary objective: **system optimisability** — not an agent framework, not a chat toy, not a generic AI dashboard.

Honest shape: single-machine, text-first, minimal core. Data sovereignty is a capability outcome, not the product name.

---

## 2. What you are designing

Three **faces**, English chrome, Go + htmx (server-driven; no npm/CDN):

| Face | Job | Design priority |
|---|---|---|
| **Assay** | History · reuse · backtest · evidence (CCTV scrub) | Highest differentiation |
| **Edit** | Edit the world via auto-recorded instructions | High — VS Code subtract |
| **Brief** | Vibe dialog + frame reader | High — keep **minimal** |

Faces share brand and switcher. They do **not** share a mandatory task inbox. Task / Composition / Policy are **external caller strategies**; the kernel does not productize them.

Human, model, and registered tools are peers only in the sense that world-mutating gestures go through the **same instruction door** and registration/authorization.

---

## 3. Brand & tone

- Name: **Reassay** (faces labeled exactly: Assay, Edit, Brief).  
- Tone: precise, calm, engineering-serious — not playful SaaS, not “AI purple glow.”  
- Avoid: purple/indigo gradients; cream+terracotta brochure; dense broadsheet; emoji chrome; rounded-full pill spam; multi-layer neon shadows.  
- Prefer: clear type hierarchy, restrained color, **one composition per viewport**.  
- Tokens: `assets/tokens/tokens.json` → `go/static/style.css` (light-first; dark is a sketch).

---

## 4. Face summaries (detail in faces.md)

### Assay

Four capabilities only:

1. **History** — checkpoint scrub, step change (read-only).  
2. **Reuse** — recorded instructions and results.  
3. **Backtest** — same checkpoint, one registered version swapped.  
4. **Evidence** — attribution report; never selection.

Not product: Task set / Dimensions / Policy / Eval. Fixture panels may show cut stubs. Metaphor: surveillance replay, not graph lab or ops console.

### Edit

- Tree + editor + live instruction trace.  
- Undo = inverse instruction back through the door.  
- Drop human-task inbox and automation chrome.

### Brief

- Sessions (frames) + bottom composer + model stub + reader.  
- Vibe dialog — not an instruction console, not a second IDE.  
- No model → honest denial; never fake an agent reply.

---

## 5. Shared chrome

- Face switcher: Assay | Edit | Brief.  
- Connection / format status.  
- Theme toggle OK.  
- No required floating pet / human-task ball in v1.

---

## 6. Out of scope for design contractors

- Kernel protocol changes, new HTTP resources, auth model.  
- Chinese UI or dual-locale product.  
- Replacing instruction grammar.  
- Inventing Goal/Eval/Policy as kernel product surfaces.  
- Restoring the frozen TypeScript `web/` runtime (`archive/web-prototype.tar.gz` is reference only).  
- Packaging / installers / marketing site (unless separately contracted).

---

## 7. Success criteria

1. A stranger can switch Assay / Edit / Brief and know the job within 3 seconds.  
2. Edit feels like a serious editor with an instruction trace, not a path-write form.  
3. Brief feels like a thin vibe station, not a second IDE.  
4. Assay feels like **surveillance-style step replay + paired evidence** over registered versions — zero identity with legacy ops, not a Task/Policy console.  
5. All visible strings English; tokens documented; light theme complete.

---

## 8. Contacts & review

- Maintainer review on structure + face semantics (this brief).  
- Design review on composition, type, color, motion (2–3 intentional motions max per face).  
- File questions in [questions.md](questions.md). Hand back per [deliverables.md](deliverables.md).
