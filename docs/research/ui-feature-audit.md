# UI feature audit: views.md as the sole design baseline

Updated 2026-11-17. An audit record; not scheduled.

**The only design baseline is [`../views.md`](../views.md).** `ui-user-preferences` (character), `ui-modern-web` (platform), `desktop-gap` (inventory), `research/` (reference) are not designs and are not audited.

Sources: `views.md` × implementation × reference. Verdicts: ✅ met ⚠️ not met ⬜ missing 🔥 fake implementation ❌ design error.

## 0. The number-one design error: "allowed operations" locks down features

User correction 2026-11-17: **allowed operations follow the user, not the view—features are not restricted by the view.** The mechanism owner is [`../contract.md`](../contract.md) §1: "**permission is not a static property of a component but the result of `can(op,V)`**" (detail in [`../detail/can-op-v.md`](../detail/can-op-v.md) §4).

The "Allowed operations" column in `views.md` §2 says: Edit "the only command entry", Assay "read-only, no writes", Brief "tune parameters, no chain writes". Binding operations as static view properties is what the contract denies; per the contract the three views differ in **the information subset they consume**, not in "who is allowed to do what". The table below records that mismatch only; the shape column is the contract's.

| ❌ Current design text | Contract's shape |
|---|---|
| Assay read-only | The same `can(op,V)`; if the user has the right they can write in Assay; views only consume different information subsets |
| Brief tunes parameters, does not write the chain | Whether the chain is written is decided by `can(op,V)`, not forbidden because "you are in Brief" |
| Edit is the only entry | Entry uniqueness is a mechanism property, not a view property; any view goes through the same command path |

**Knock-on**: the items below that cite "allowed operations" (E1 "A is the only entry", layer A "read-only", layer B "no chain writes") are **void**—they are the erroneous downstream, not an audit baseline. Recorded here only; `views.md` is not changed (revision needs the user's decision).

**User ruling 2026-11-18 (already in code)**: there is exactly one permission subject, `user_id`, **passed in by the interface with each instruction** (CLI `--user`, the desktop's `user_id` per command); if the core does not receive it, execution is refused and no environment variable is read—**it now passes straight through**. Views carry no permission: the UI has removed the `permission_id` input, replaced by a `user_id` field sent with every command. The "Allowed operations" column in `views.md` §2 is still the old wording; revising it is pending (this page does not decide it). Mechanism: [`../contract.md`](../contract.md) §1 and [`../detail/can-op-v.md`](../detail/can-op-v.md) §4.

## 1. Three-view audit

| # | views.md | Implementation | Verdict |
|---|---|---|---|
| E1 | ~~Only write entry~~ **void, see §0** | Save→stored event | — |
| E2 | No border/no toolbar in the main area | script bar permanently below the editing area | ⚠️ |
| E3 | Two columns + **logical-line anchoring** | Two columns present; textarea has no line-level coordinates | ⬜ |
| E4 | margin rail holds annotations; annotations entering the chain is the Edit→Assay contract | rail exists; its content is denial/record summaries, not annotations | ⚠️ |
| A1 | Assay center single-column evidence stream | single-column stream | ✅ |
| A2 | Nord+SMUI audit panel, icon+text | hand-written HTML, not repo components | ⚠️ |
| A3 | `incomparable` as a first-class status line rather than a popup | mixed into the text stream | ⚠️ |
| A4 | Three prohibitions: no score / no win-lose / no best-pick (0046 §5) | outputs restorable/incomparable/path | ✅ |
| A5 | Two-arm comparison, first difference | compare_roots / trial_diff | ✅ |
| B1 | central n8n dot-grid + left/right periphery | layout present, nodes laid out linearly | ⚠️ |
| B2 | Build/run dual-state toggle | two buttons + data-mode | ✅ |
| B3 | Run state **shows where blocking landed** | fake blocking removed (2026-11-18): the chain has no blocking records, so run state no longer marks nodes or adds `.blocked`; real wiring waits for retry/advance to enter the chain (D1) | ⬜ |
| B4 | Build state places modules / sets ports / conditional edges | none, blocked on D1 | ⬜ |
| B5 | plan = port graph (authoritative shape) | R3 preview connected; not editable or persistable | ⚠️ |
| B6 | Fit canvas / retry / advance | disabled placeholders | ⚠️ |

## 2. Full recording contract (§3 of [`views-design.md`](../detail/views-design.md))

| # | Rule | Implementation | Verdict |
|---|---|---|---|
| R1 | Observable state transitions enter the chain | partial (node/edge changes missing) | ⚠️ |
| R2 | The canvas is a fold projection; the graph is not persisted | yes | ✅ |
| R3 | Annotations enter the chain | none (same as E4) | ⬜ |
| R4 | A retry is a new record carrying the previous id | none, blocked on an undecided ruling | ⬜ |

## 3. Inconsistency review

The review column records audit reasoning only; design fixes belong to [`../views.md`](../views.md) / [`../detail/views-design.md`](../detail/views-design.md), mechanism to [`../contract.md`](../contract.md).

| # | Inconsistency | Review |
|---|---|---|
| E2 | No toolbar in the main area vs. a permanently resident script bar | Fold low-frequency operations into an on-demand panel |
| E4 | rail shape right, semantics wrong | Holds summaries instead of annotations, the easiest way to misjudge "done" |
| E3 | Logical-line anchoring vs. no line-level coordinates | Taking logical lines is a deliberate deviation from the sentence level (owner: [`views-design.md`](../detail/views-design.md) §2.1); anchors rely on line-level facts on the chain (not defined) |
| B3 | Fake blocking | 🔥 Shows a state that is not on the chain, violating zero local truth; the user ruling of 2026-11-18 chose "do not show", and run state no longer marks blocking or alters the canvas |
| A2 | Components not in the repo | shadcn blocks are borrowable, not mandatory; "borrowable but not borrowed" is not a violation |
| A3 | incomparable is not a separate line | A design detail of `views.md`; the open item (D3, `Incomparable` + four-field merge) is separate in [`../detail/open-questions.md`](../detail/open-questions.md) |

## 4. Boundaries

Audit and review only; does not change decisions, schedule, or authoritative documents. Ruling venues: design→`views.md`, mechanism→`contract.md`, ordering→`02-priority.md`, character→`ui-user-preferences.md`.
