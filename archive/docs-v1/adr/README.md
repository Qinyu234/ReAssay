# ADR index

Updated 2026-11-15. Indexes current decisions only. Process drafts are in git.

**Feature ordering is not in ADRs** — see [`../02-priority.md`](../02-priority.md). ADRs are **after-the-fact decision records**; reading the work does not require them. **One topic per ADR**; mechanisms / standard comparisons / open issues / unscheduled design drafts do not go into ADRs and have split into [`../contract.md`](../contract.md) / [`../detail/reference-es.md`](../detail/reference-es.md) / [`../detail/open-questions.md`](../detail/open-questions.md) / [`../views.md`](../views.md) (responsibility table in [`../README.md`](../README.md)). Background cites only 00/01/02. The former "≤4096B + structural-authority exception" clause is cancelled with the split: long content is no longer admitted by exception, but is **not allowed to be written into an ADR**.

| Group | ADR |
|---|---|
| **Boundary** | [`0009`](0009-subtree.md) workspace = subtree · [`0006`](0006-rust.md) the only language = Rust |
| **Instruction and reversibility** | [`0016`](0016-minimal-agent-rewind.md) script surface = existing instruction surface · [`0019`](0019-event-instruction-stream.md) events + instructions in one stream · [`0025`](0025-append-only-log-epov.md) Log EPOV · [`0028`](0028-fs-graph-sql-subsyntax.md) FS graph SM / SQL sub-syntax · [`0030`](0030-kernel-meta-registry.md) Kernel meta registry · [`0031`](0031-two-worlds-event-mandatory.md) three layers · [`0033`](0033-kernel-zones-registry.md) zones and pre-substitution · [`0034`](0034-dangerous-operation-auth.md) dangerous five steps · [`0039`](0039-decision-points-in-chain.md) decision points into the chain · [`0041`](0041-atomic-call-time-and-commutativity.md) τ and commutativity · [`0041a`](0041a-grammar-vs-atoms.md) grammar vs atoms |
| **Memory** | [`0040`](0040-agent-memory.md) three layers + 4KB records (memory lives in the world; no separate API) |
| **A/B** | [`0014`](0014-two-arm-trial-slice.md) two-arm slice · [`0017`](0017-ab-target.md) bullseye AB0 |
| **Engineering** | [`0001`](0001-three-gates.md) three gates · [`0015`](0015-build-or-reuse.md) REUSE/BUILD/STOP · [`0032`](0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md) reuse boundaries · [`0038`](0038-delete-render-layer.md) delete the render layer (0035/0036/0037 deprecated with it) · [`0042`](0042-ordering-module-reuse.md) ordering module BUILD · [`0043`](0043-reversibility-model-boundary.md) the model boundary of reversibility · [`0044`](0044-registration-is-a-role.md) registration = declaring a role (downgraded by 0045 to an entry identity check) · [`0045`](0045-projection-first.md) projection first (structural authority; mechanism in `../contract.md`) · [`0046`](0046-three-views.md) three-view decision summary (not scheduled; design draft in `../views.md`) · [`0047`](0047-equivalence-and-observation.md) equivalent information and the observation boundary (constraint, not scheduled) · [`0048`](0048-command-level-replay.md) decision and boundary of instruction-level backtest (mechanism in `../detail/contract-replay.md`) · [`0049`](0049-grammar-and-proof.md) decisions on the grammar layer / formal verification / component boundaries (mechanism in `../detail/contract-grammar.md`, open items in `../detail/open-questions.md`) · [`0050`](0050-sed-only-line-edits.md) the surface shrinks: `sed -i` is the only line editor (`edit`/`insert`/`truncate` deleted) · [`0051`](0051-content-anchored-inverse.md) a line edit's inverse is anchored by content, not by line number |
| **Frozen** | [`0018`](0018-agent-three-blocks.md) Agent three blocks · [`0020`](0020-context-in-fs.md) context in FS · [`0022`](0022-light-mcp.md) lightweight MCP · [`0027`](0027-sql-event-log-profile.md) SQL event store · [`0029`](0029-kernel-compilers-draft.md) pipeline three compilers · [`0026`](0026-v1-modules.md) seven modules |
| **Deprecated** | [`0024`](0024-port-unification.md) Port kernel |

The "Frozen" group = not on the T0 path and with no two-arm evidence; kept as is per [`02-priority.md`](../02-priority.md) T3.

The absent numbers 0002-0005, 0007-0008, 0010-0013, 0021, 0023 are process drafts, not kept in the current index; do not fill the gaps, do not reorder.

## Current authority chain

[`00-goal`](../00-goal.md) (goal) → [`0045`](0045-projection-first.md) (structure: record/view/operation) → [`0048`](0048-command-level-replay.md) (backtest unit and record shape) → [`0049`](0049-grammar-and-proof.md) (grammar layer and known gaps) → [`02-priority`](../02-priority.md) (ordering) → [`0044`](0044-registration-is-a-role.md) (entry identity check, downgraded) → [`0017`](0017-ab-target.md) (A/B bullseye, frozen).

Of these, **the single source of truth for mechanism detail is [`../contract.md`](../contract.md)**; the ADR chain expresses only the order of decisions and their corrections, not where the content lives.

Historical ADR bodies are not rewritten; the places amended by 0045 are annotated at their tops. 0045–0049 were split and trimmed on 2026-11-15: only decisions and boundaries remain, and **the original section numbers are always kept as pointers**, so historical references to `0045 §8/§9`, `0048 §2`, `0049 §6` etc. remain valid.

**2026-11-15 basis amendment (user)**: ES → **Event Sourcing + CQRS**; withdraw "do not borrow the CQRS dual model (unnecessary for a single machine)". Basis and wiring see [`../detail/reference-es.md`](../detail/reference-es.md); the conclusion sentence of `0045 §8` and `0045 §10` are annotated accordingly. **The authority chain and section numbers are unchanged**; historical ADR bodies are not rewritten.

**2026-11-16 semantic alignment**: deprecate invented first-class names such as `world`; the narrative switches to industry terms (see [`../detail/reference-es.md`](../detail/reference-es.md) §0). Historical ADRs containing conflicting wording **have their bodies left unrewritten**, with only a terminology note added at the top.
