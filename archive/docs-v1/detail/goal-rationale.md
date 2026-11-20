# Goal: Design-Phase Stress-Test Record (split out)

Split out from [`../00-goal.md`](../00-goal.md) "Design-phase confirmation". This round rewrites no Goal / constraints / Non-goals body; the items below only confirm what still holds. Mechanisms and ordering are not changed in this document.

## Design-phase confirmation (2026-11-16)

The design phase starts from the stress test below; the rulings only confirm that the Goal still holds.

| Item | Stress question | Ruling |
|---|---|---|
| **The single goal** | Is it still the one sentence we want to sell / want to build? | **Holds.** Product = a lightweight single-machine experiment environment; truth = append-only; views purely derived; permission = `can(op,V)`; not locked into the existing Agent Framework ecosystem. |
| **G1 ↔ G3 ↔ G4** | Under tension, is "projection first" still the right order? | **Holds.** G1 needs comparable objects, which requires a disposable, rebuildable `V` first; G3 requires requirement signals to come from missing cells of the projection rather than from imagination; G4 requires the extension boundary to be controllable — the conjunction of all three ⇒ project first, then fork / A/B (ordering see [`02-priority.md`](../02-priority.md)). G1's strategic freeze is not a capability gap. |
| **Reversibility = constraint** | Is it still "good enough is enough", and not a positioning? | **Holds.** Extreme reversibility is not the goal; good enough = inspect / roll back / replay / open a new experiment on top of history. |
| **Non-goals 1–6** | Framework / plugin / enterprise / fully autonomous / abstraction first / feature completeness | **All retained.** Same direction as Feature Restraint and delete-first. |
| **Non-goal 5 ↔ F15** | Does "no abstraction first" conflict with task registration? | **Change no Non-goal, do not promote F15 to a Goal.** F15 is the shape of the comparison unit (see [`features.md`](features.md)); it does not unfreeze A/B; build no infrastructure while there is no consumer — the checkpoint wire is still in [`open-questions.md`](open-questions.md) group G, undecided, and is not secretly built. |
| **Non-goals 7–8** | ES+CQRS borrowing the core / not borrowing the envelope and Saga etc. | **Holds.** The only self-made pieces = `denial` + `can(op,V)`; CQRS read/write responsibility separation is already borrowed (see [`reference-es.md`](reference-es.md) §0). |
| **Non-goals 9–11** | Scoring is not a positioning; single machine is a simplification condition; multi-device is not reserved for | **Holds.** The three prohibitions apply only at the A/B target layer; the extension dimension is not hard-coded because of single machine; multi-device is not scheduled and no interface is reserved. |

**This round adds no Goal.** Industry-reference alignment see [`goal-industry-alignment.md`](../research/goal-industry-alignment.md); design closure see [`02-priority.md`](../02-priority.md).
