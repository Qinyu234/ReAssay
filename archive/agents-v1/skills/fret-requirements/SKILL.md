---
name: fret-requirements
description: |
  FRET-style requirement loop for ReAssay: write a scoped, unambiguous FRETish sentence, check it against the controlled vocabulary, run it as a monitor over the real world, and record the verdict in the chain. MANDATORY before claiming a task "done" or "verified".
  Trigger for: adding/changing a requirement, writing a spec, claiming "this is verified / covered / done", reviewing whether a feature is actually required, or when a change touches docs/requirements/.
  Do NOT trigger for: pure refactors with no behavior change, formatting, dependency bumps, or debugging a single failing unit test (use the test itself).
---

# FRET requirement loop

A requirement is not prose. In this repo it is **a sentence the machine can parse, a rule the machine can check, and a record in the chain**. Four commands, in order. Skipping a step is visible: the ledger goes stale.

## Step 0 — read the current state

```sh
reassay req list        # 20 requirements, nine columns each
reassay req lint        # ambiguity + contradiction diagnostics; non-empty output = red
reassay req status <root>   # is the ledger recorded, current, covered?
```

If `status` says `stale=true`, the requirement table changed since the last recorded check. If `passing=false`, some requirement is uncovered or failing — do not claim done.

## Step 1 — write the sentence (FRETish subset)

```text
<scope> <condition>, the <component> shall <behavior>.
```

- **Scope** is exactly one of `When` / `While` / `Where` / `If`. `When` = at each point the condition holds; `While` = for the whole interval.
- **Component** is exactly `kernel`, `interface`, or `project` (`project` = the artifact/process tier: docs, tables, gates).
- Exactly one `shall`, ending with a period, one requirement per sentence.
- Never: `should`, `may`, `might`, `could`, 尽量, 大致, 通常. Vague modality is the first source of misalignment.
- Every content word must be **declared** in `docs/requirements/vocabulary.md` with an observable. If your word is not there, do not write the requirement yet — first say what it is observed as. That is the ambiguity analysis.

Check the sentence before writing anything:

```sh
reassay req formalize 'When a tool runs, the kernel shall execute it in a shadow.'
```

It prints the four fields, the declared terms, and the three shapes:

```text
不变式  G (「…」→ 「…」)        # holds for as long as the condition holds
响应    G (「…」→ F 「…」)      # eventually happens, after the condition
过去时  H (「…」→ 「…」)        # past-time reading
```

`G`/`H`/`F` are notations over the sentence's own phrases, not atomic propositions. Pick the shape you actually mean: "keep X" is an invariant, "record/log/report X" is a response. This is the one thing the machine cannot infer — decide it, then write it in the `时序` column.

If `formalize` prints `FRET-003 未声明词`, add the term to the vocabulary table with `类` (事件/状态/动作/实体/字段/限定) and **what code path observes it**. An undeclared word is not a style issue; it means nobody can check that requirement.

## Step 2 — put it in the table

Pick the tier first: **R** if it is about what the software does at runtime (component `kernel`/`interface`), **P** if it is about the artifact and the process (component `project` — docs stay small, links resolve, ids stay contiguous). Both tables are nine columns and share one parser.

Add one row to `docs/requirements/features.md` (R) or `docs/requirements/project.md` (P):

| 列 | 值 |
|---|---|
| ID | next `R##` / `P##`, contiguous per table |
| 需求 | the sentence |
| 组件 / 范围 | must match the sentence |
| 时序 | `响应` or `不变式` |
| V&V | `监视` (needs a monitor fn, R only) or `测试` (needs a witness test) |
| Feature | R: an existing `F##` page, claimed by nobody else. P: **the document that owns the rule** |
| 代码 | `src/file.rs::symbol` (R) or `tests/file.rs::test_fn` (P) that really exists |
| 见证 | `tests/…rs` containing `#[test]` |

The gate `tests/requirements_fret.rs` checks all of it, including the reverse direction: **every feature page must be claimed by a requirement** (no orphan pages). `tests/doc_code.rs` checks the P direction: the owning document must contain that `[P##]` tag.

## Step 2b — the document that owns it

A rule written in prose is a rule nobody checks. So active documents (`README.md`, `ROADMAP.md`, `docs/*.md`) contain only two kinds of sentence: **description**, and **pointer** (`[P##]` / `[R##]`). Ten modal words are banned there — `必须 / 不得 / 禁止 / 只能 / 一律 / 不许 / 不允许 / shall / should` — because each one is a second rulebook outside the table. When you catch yourself writing one: add a row, then cite its id.

## Step 3 — make it executable

For `监视`, add a monitor in `src/requirement.rs` (`fn rNN(&Evidence) -> Verdict`) and list it in `monitors()` with `observes` naming the vocabulary terms it reads. Three rules:

1. `Skip` when the trigger never happened — never `Pass`. A vacuous pass is a lie.
2. Observe only what `Evidence` actually carries (chain records, replay result, projection fold, read events). Do not read the filesystem from a monitor.
3. The test requires every monitor to be **non-vacuously triggered** by one documented development session. If your new requirement cannot be triggered there, extend that session — that is the point: the requirement must be verifiable by using the software.

Regenerate the semantics artifact — it is byte-compared:

```sh
cargo run --quiet -- req semantics > docs/requirements/semantics.md
```

## Step 4 — run it and record the verdict

```sh
reassay req check <root> --record
reassay req status <root>
```

`check --record` does: run monitors → record `requirement/1` (if stale) → record `requirement-check/1` → re-run and report (now including the ledger self-check `R20`).

- `req status` exits non-zero when `stale=true` or `passing=false`.
- **`skip` is not a pass.** `passed=n/m` is the coverage line; the uncovered IDs are listed.
- The ledger self-check `R20` is not recorded inside its own check — it judges the ledger, so it cannot be part of it.

## Failure playbook

| 看到 | 意思 | 该怎么办 |
|---|---|---|
| `FRET-002` | 含糊情态 | 换成 `shall` 的确定程度，或拆成有界行为 |
| `FRET-003` | 未声明词 | 先给这个词一个可观察落点 |
| `FRET-010` / `FRET-011` | 两条需求矛盾／重复 | 删一条；重复不是"更保险" |
| `R01..R17 skip` | 这次会话没触发它 | 补一次真实操作，别把 skip 当通过 |
| `R20 fail` | 记了需求没记检查，或检查有 fail | 修完再 `--record` |
| `stale=true` | 改过需求表 | 重新 `check --record` |

## What this buys

`git blame` tells you who changed a line. The ledger tells you **which requirements were verified, against which version of the spec, by which run** — and it is replayable, diffable and undoable because it lives in the chain, not in a session log. See [`docs/research/fret-pipeline.md`](../../../docs/research/fret-pipeline.md) for where each step came from (NASA FRET) and what was deliberately not borrowed.
