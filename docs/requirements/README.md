# Requirement layer (FRET process)

2026-11-19. **This layer answers "what the software should do", and walks all six FRET steps: elicitation → ambiguity analysis → semantics → traceability → verification → consistency.**

The previous version borrowed only FRET's notation: one unambiguous FRETish sentence plus four column pointers. What was missing were the three parts of the process that really matter — the controlled vocabulary (ambiguity can only be detected with it), semantics (temporal shape), and verification (requirements actually being run). This version fills them in, and turns "can the requirement be executed" into a runnable monitor.

## 1. The six steps and their criteria

| Step | Artifact | Machine criterion | What goes red |
|---|---|---|---|
| ① elicitation | [`features.md`](features.md), one sentence per row | Parses into the four fields scope/condition/component/behavior | The sentence cannot be split |
| ② ambiguity analysis | [`vocabulary.md`](vocabulary.md) | Every content word is in the table and has an observable anchor; no vague modality | `FRET-002` / `FRET-003` |
| ③ semantics | [`semantics.md`](semantics.md) | Exported by `render_semantics`, **byte-for-byte** identical to the file | A sentence was changed without re-exporting |
| ④ traceability | Feature/code/witness in the nine-column table | Page exists, symbol exists, test contains `#[test]`, no orphan page | Either end does not recognise the other |
| ⑤ V&V | `监视` → `src/requirement.rs`; `测试` → witness test | One-to-one; the monitor runs **non-empty** on a real session and all pass | An empty run does not count as passing |
| ⑥ consistency analysis | [`contradictions`](../../src/requirement.rs) | Same condition and behavior with opposite polarity = contradiction; same condition, behavior, and polarity = duplicate | `FRET-010` / `FRET-011` |

## 2. Sentence form (the FRETish subset used by this project)

```text
<scope> <condition>, the <component> shall <behavior>.
```

- The scope is only `When` (trigger point), `While` (interval persistence), `Where` (under a state), or `If`; the component is only `kernel`/`interface`.
- `shall` is mandatory and must appear **exactly once**; `should`/`may`/`might`/`could` and "as much as possible", "roughly", "usually" are all forbidden — vague modality is the first source of misalignment.
- One sentence per row, ending with a period; no "and" lists, no "etc.".

## 3. The nine columns

| Column | Owner | What it checks |
|---|---|---|
| ID | Continuity | `R01`… unique and contiguous (no gaps, no repeats) |
| Requirement (FRETish) | Steps 1/2 | Four fields splittable, pattern valid, all content words in the vocabulary |
| Component | Sentence form | Only `kernel`/`interface`, matching the word in the sentence |
| Scope | Sentence form | Matching the scope word at the start of the sentence |
| Timing | **Declaration** (not derivable) | `响应` = eventually happens after the condition; `不变式` = always holds during the condition |
| V&V | Declaration | `监视` (has a monitor) or `测试` (witness test); not both |
| Feature | Step 4 | The `F##` page exists; conversely, every page's feature is referenced |
| Code | Step 4 | `src/x.rs::symbol`: the file exists, the symbol exists |
| Witness | Step 4 | `tests/y.rs` exists and contains `#[test]` |

Why `时序` must be declared: the same sentence `When X, the kernel shall Y`, where `Y` is "an action that will happen" or "a property to be maintained", has a completely different temporal shape (`G(cond → F Y)` versus `G(cond → Y)`). The machine cannot guess it, so it is written as a column and [`render_semantics`](../../src/requirement.rs) generates the shape.

## 4. The vocabulary is the ambiguity analysis

FRET's ambiguity check relies on "every variable/condition has a definition". The equivalent here: **every content word must have a row**, stating its kind (event/state/action/entity/field/qualifier) and what it observes in the code. A word not in the table = ambiguity, and `FRET-003` goes red immediately. This is stronger than "don't write vague words": the defining feature of a vague word is that it has no anchor.

FRET in the tool is **interactive questioning** (it asks you "what is a record"); here there is no human to ask, so it is made into a gate: if the ambiguity is not resolved, the requirement does not enter the repo.

## 5. Verification: monitors run on the real world

Ten requirements have `监视` as their V&V: nine object-level (`r01`…`r17`) plus one ledger self-check (`r20`). Each has a function of the same name in
`src/requirement.rs`; the input is `Evidence` — the chain, replay results, projection folds, and read events collected in one session.

```text
reassay req check <root>     # pass/fail/skip per row; exits 1 on fail
```

**`skip` does not count as passing**: it means this session did not trigger that requirement. The gate uses one development session that **covers all ten** (write → change → run tool → undo → denied → issue id → record → log check); any single skip turns `tests/requirements_fret.rs` red —
so the sentence "the requirements have been verified" has a concrete meaning: those ten executors all ran non-empty.

## 6. Commands

```text
reassay req list                    # compact view of the nine columns
reassay req lint                    # ambiguity + contradiction diagnostics; exits 1 if non-empty
reassay req semantics               # export semantics (redirect into semantics.md)
reassay req formalize '<sentence>'  # single sentence: four fields + three shapes + undeclared words, ask before writing to the table
reassay req record <root>           # record the requirement set on the chain (requirement/1)
reassay req check <root>            # run the monitors against the real world
reassay req check <root> --record   # run and record the verdicts on the chain (requirement-check/1)
reassay req status <root>           # has it been recorded, is it this version, how far does it cover
```

The requirement tables are compiled into the binary with `include_str!`: if the documentation changes without a recompile, `req list` and `features.md` will tell different stories,
so there is only one read path.

## 7. The ledger: verdicts must land on the chain

FRET's verdicts stay in the session and are gone once spoken. This repo records them as facts on the chain ([`F20`](../features/F20-requirement-ledger.md)):

- `requirement/1`: the set digest, count, and ID list; `requirement-check/1`: the per-row pass/fail/skip of one check.
- `req status` reads only the chain and answers "has it been recorded / is it this version / how far does it cover"; changing the requirement table → `stale=true`.
- `R20` ledger self-check: after a requirement set enters the chain there must be a check record with the same digest and no failures.
- **`skip` does not count as passing**: `passed=n/m` is the coverage; IDs that were not triggered are listed separately.

This is the only **closed loop** in the whole process: not "I verified it", but a check record on the chain that can be replayed, undone, and diffed.

The FRET pipeline itself (ANTLR grammar, the four formalizations, Kind2 realizability, the diagnostic engine) is described in
[`research/fret-pipeline.md`](../research/fret-pipeline.md); which parts were borrowed and which were not is also written there.

## 8. Layers

```text
00-goal         why
requirements/   what to do (FRET six steps, machine-checked)
features/       how done is counted (one capability + falsifiable acceptance per page)
contract.md     mechanism (single source of truth)
ROADMAP         progress
```

## 9. Boundaries (what is not done)

- **No model checking**: no Kind2/nuXmv integration, no automatic realizability decision; step 6 checks only syntax-level contradictions, not semantic exclusivity.
- **No full past-time LTL**: `不变式` gets both `G`/`H` versions; `响应` gets future tense only (a response has no pure past-tense equivalent), and the file writes "—" rather than inventing one.
- The phrases in the semantics are the requirement's original phrases, not atomic propositions; the mapping from original phrases to observables lives in the vocabulary, not in the LTL string.
- Requirements are not scheduled and contain no implementation details; implementation choices still belong to ADRs (after the fact).
- The requirement layer does not cover the 5×2 fixtures or desktop details — those are **acceptance means**, not requirements themselves.

## 10. Two tiers: the R table and the P table

Rules owned by this page: [P07][P08][P09][P10][P11][P12][P17] — they all say "how the requirement layer itself counts as compliant";
the executors are `tests/requirements_fret.rs` and `tests/doc_code.rs`.

| Table | What it says | Component | V&V | Meaning of column 7 |
|---|---|---|---|---|
| [`features.md`](features.md) | What the **runtime** should do | `kernel`/`interface` | monitor/test | `F##` page (P11) |
| [`project.md`](project.md) | What the **artifacts and process** should do | `project` | test | the document that owns this rule |

The two tables share the same sentence form, the same vocabulary, and the same parser (`src/requirement.rs`); the ID prefixes are separate (`R##`/`P##`) and each is contiguous (P08).
`req check` runs only the R table — a P row's input is the shape of the repository, while a monitor's input is session evidence (`Evidence`), and the session cannot see "how big this document is";
the coverage of `req status` therefore also counts only R rows.

Why the P table exists: the R table can only constrain the behavior of kernel/interface; the remaining rules (how big a document is, whether a pointer resolves, whether IDs are contiguous)
used to be scattered in prose, where readers could only rely on their own discipline. The P table applies the same "one FRETish sentence + executor + witness" to the repository itself,
so **normalization** is no longer a style request but a dozen-odd tests that go red.

The F layer (`docs/features/`) also has one rule: `需求：[R##]` at the end of every page (P16). It is a reverse pointer — the R table says "which page
carries this requirement", and the page says "which requirement I carry"; neither end can break, or `every_feature_page_cites_its_requirement` goes red.

The `代码` column of the P table is held to the same measure (P17): every `tests/x.rs::fn` written in a row must really exist.
Without this rule, a P row's "executor" degrades into self-description — as unacceptable as an R row whose pointers are not checked (P11 rules R rows, P17 rules P rows).

## 11. All documents converted to FRETish

Active documents (root `README.md`/`ROADMAP.md`/the `docs/` level) have only two kinds of sentences left: **descriptive sentences** and **pointer sentences** (`[P##]`/`[R##]`).
Rules live only in the two tables, therefore:

1. Active documents contain no modal words (`必须`/`不得`/`禁止`/`只能`/`一律`/`不许`/`不允许`/`shall`/`should`) —
   an occurrence is a second set of rules outside the chain (P13).
2. Every active document points at at least one requirement (P13); column 7 of every P row points back to the document that owns it, and that document contains this `[P##]` (P11).
3. Active documents are ≤4KB (P01). When rules get heavier, push them down to `docs/detail/` instead of growing the `docs/` level.

Scope: **active documents are mandatory** (machine criteria below); `docs/detail/`, `docs/adr/`, `docs/research/`, `docs/archive/`,
`docs/features/` are the explanation and evidence layers, they carry no rules, so they are not converted; only `features/` is required to cite its requirement on every page (P16).

Criteria: `tests/doc_code.rs::active_docs_cite_requirements` (P13) and `tests/scope.rs` (P14/P15).
The former checks four things at once: zero modal words in active documents, at least one pointer per document, every pointer resolving to a table row, and both ends of every P row's pointer present.

## 12. Known weaknesses (found by an independent audit, registered but not scheduled)

2026-11-19, checked line by line by a read-only audit that **did not look at author intent**: of 17 P rows, 6 are "real proofs", 10 "partial", and 1 "does not hold".
The one that did not hold (P13) has been fixed — the `**规则**：①…⑤` paragraph in `docs/README.md` was five imperative sentences without IDs,
and the test only blacklisted nine modal words so it let them through; that paragraph has been deleted and rule placement is now carried by that responsibility table. What remains is a width problem:

| Row | Weakness | Fallback |
|---|---|---|
| P02 | Links with spaces in the address and reference-style `[x][y]` are not parsed | review |
| P04 | Only checks that the "capability" and "falsifiable acceptance" sections exist, not whether acceptance is really falsifiable | review |
| P06 | Only checks "documented → code accepts", not "code accepts → document does not say" (`read-tree` leaked this way, now fixed) | the one-way check still exists |
| P08 | Extended to both tables; continuity is still "sequence number", not "semantics" | — |
| P10 | Extended to both tables; "exactly one" is paired by ID, not by semantics | — |
| P11 | `body.contains(symbol)` matches names in comments; P rows are covered by P17 | review |
| P12 | Creates staleness by "deleting a requirement"; in-place word edits are not directly tested | review |
| P14 | Only looks at the shape of `[dependencies]`; `[target.'cfg(…)'.dependencies]` and `[patch]` can bypass | review |
| P15 | Only scans five directories; `.c` under the root and `desktop/` is out of view | review |
| P17 | `#[test]` in the file plus the substring `fn name(` counts as existing; a same-named helper can slip through | review |

How to read this: these are not "later", they are **the current credibility boundary of this table**. The audit gave only one actionable fix —
add a negative fixture to every row (turn proxy metrics into real falsifiers); that is the next cut, not this round.
