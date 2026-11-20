# Feature index (wiki)

2026-11-18. **One page per feature**; this page is the index and the dependency graph. Rules as in
[`features.md`](../detail/features.md).

Every page ends with a line `需求：[R##]` pointing back to its own FRETish row — that line is the rule
[P16] owned by this page; the rule sentence itself lives in [`requirements/`](../requirements/README.md)
and is not restated in this wiki.

## 0. Usage rules

1. **One ID per feature**; development tasks, test cases and acceptance verdicts all cite the same ID.
2. **Register first, then act**: a new capability first gets a page (with at least one falsifiable acceptance item), then spawns subtasks and tests; **code without a feature ID is not a delivery**.
3. **The acceptance criterion is single and falsifiable**: "looks like it runs" or "roughly consistent" is no substitute for a byte-for-byte / strictly-equal criterion.
4. **The surface only shrinks**: a feature adds only what is necessary; capabilities on the STOP list must not creep back in under the name of "framework".
5. **Development and testing at the same granularity**: every page has at least one positive case + one negative case; the criteria come from the same "falsifiable acceptance" section.
6. **This wiki is not progress** — progress lives only in [`ROADMAP.md`](../../ROADMAP.md).

## 1. Index

| ID | One-liner | Dependencies | Page |
|---|---|---|---|
| F01 | Append-only record chain; recomputable, tampering detectable | — | [F01](F01-event-store.md) |
| F02 | Paired reversible records; undo = append a compensation | F01 | [F02](F02-reversible-events.md) |
| F03 | Negative space in the chain: refusals also leave a record | F01 | [F03](F03-denial-in-chain.md) |
| F04 | Bounded observation: reads and external observations record only a digest | F01 | [F04](F04-bounded-observation.md) |
| F05 | Pure derived views: discardable and rebuildable | F01 | [F05](F05-pure-projection.md) |
| F06 | Read-only projection; cold-start resumption | F05 | [F06](F06-readonly-projection.md) |
| F07 | Restorable / incomparable + missing list | F06 | [F07](F07-comparable-or-not.md) |
| F08 | Syntax-level admission: illegal shapes are inexpressible | F01 | [F08](F08-syntax-admission.md) |
| F09 | Whether an operation is allowed: path×op, target `can(op,V)` | F06 | [F09](F09-path-op-decision.md) |
| F10 | Re-expressing external effects: shadow runs, diffs merged as primitives | F01、F08 | [F10](F10-external-effects.md) |
| F11 | Checkpoint selection (compare only after a human chooses) | F01 | [F11](F11-checkpoint-choice.md) |
| F12 | Mid-point fork + record-level replay | F06、F11 | [F12](F12-fork-and-replay.md) |
| F13 | (path, bytes) first difference + strict verification | F01 | [F13](F13-first-difference.md) |
| F14 | Faithful A/A baseline | F12、F13 | [F14](F14-aa-baseline.md) |
| F15 | Task registration and checkpoint-existence validation | F01、F10 | [F15](F15-task-registry.md) |
| F16 | Edit: the only regular entry point for writing protected content | F06、F08 | [F16](F16-edit.md) |
| F17 | Assay: a read-only evidence stream | F06、F07 | [F17](F17-assay.md) |
| F18 | Brief: dot-grid canvas (build / run) | F06 | [F18](F18-brief.md) |
| F19 | Identity and authorization: `u64`, `acl/<id>`, escalation zeroes the old id | F09、F01 | [F19](F19-identity.md) |
| F20 | Requirement ledger: requirements and checks enter the chain, digests aligned | F01、F05 | [F20](F20-requirement-ledger.md) |
| F21 | First account registration: issue number 1, full rights, on chain | F19 | [F21](F21-root-account.md) |
| F22 | Project = workspace + name + owner | F21、F01 | [F22](F22-project.md) |
| F23 | Reference tree: who references whom (reverse index) | F05、F01 | [F23](F23-reference-tree.md) |
| F24 | The project's own FRETish specs enter the chain | F20、F01 | [F24](F24-design-spec.md) |
| F25 | Design-phase BUILD / REFER / REUSE decision | F24 | [F25](F25-design-source.md) |
| F26 | Landing-phase BUILD / REUSE decision (REFER converges) | F25 | [F26](F26-landing-source.md) |
| F27 | Preset: execution arm + clean acceptance arm | F22、F26、F10 | [F27](F27-clean-verify.md) |
| F28 | Root account edits the permission table (writes the table + `grant/1` trace) | F19、F21 | [F28](F28-root-grant.md) |
| F29 | Colour fades instead of flashing (photosensitivity, reduced motion) | F18 | [F29](F29-colour-fades.md) |
| F30 | A path written again after a revert is visible again | F02 | [F30](F30-rewrite-after-revert.md) |
| F31 | An earlier line edit reverts onto its own lines (content-anchored) | F02 | [F31](F31-edit-revert-anchored.md) |

## 2. Graph

Edges = the "Dependencies" column above; a level = that node's longest dependency path (0-based). What follows
is a **view** of those edges, not a second truth — `tests/doc_code.rs` checks: IDs unique,
dependencies present, no cycles, level numbers consistent with the index.

```text
层 0   F01
层 1   F02  F03  F04  F05  F08  F11  F13
层 2   F06  F10  F20  F23  F30  F31
层 3   F07  F09  F12  F15  F16  F18  F24
层 4   F14  F17  F19  F25  F29
层 5   F21  F26
层 6   F22  F28
层 7   F27
```

The `S5 → S10` hard dependency (projection before fork; A/B freeze) is a subtask gate owned by
[`features-modules.md`](../detail/features-modules.md) §4; this page does not restate it.

## 3. Other landing points

| Content | Home |
|---|---|
| BUILD / REUSE / STOP, B1–B11, next-cut decision | [`features-build-reuse.md`](../detail/features-build-reuse.md) |
| Modules M1–M7, subtasks S1–S13, built comparison snapshots | [`features-modules.md`](../detail/features-modules.md) |
| Ordering | [`02-priority.md`](../02-priority.md) |
| Mechanisms | [`contract.md`](../contract.md) |
| Open questions | [`open-questions.md`](../detail/open-questions.md) |
