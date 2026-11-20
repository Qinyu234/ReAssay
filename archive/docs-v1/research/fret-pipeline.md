# The full FRET pipeline (externally verified)

2026-11-19. **Records external facts and mappings only; makes no decisions.** The subject is NASA's [FRET](https://github.com/NASA-SW-VnV/fret) (*Formal Requirements Elicitation Tool*, Apache-2.0, released up to v3.1 on `master`). Every conclusion here comes from the repository source and README; links at the end of each section.

## 1. In one sentence

FRET is not a "requirements-checking plugin" but **a pipeline from controlled English to formal models, and then to decidability and tests**:
FRETish sentence → ANTLR grammar parse → several formalizations (future tense / past tense / Lustre) → dependency graph → consistency and realizability checking (Kind2) → counterexample trace and requirement-level tests.

Its value is not in "looking well written" but in that **every requirement is compiled into something a model checker can consume**, and one check answers two different questions: are these requirements **self-contradictory** (satisfiability), can **anyone satisfy** these requirements (realizability).

## 2. Repository structure (`api.github.com/repos/NASA-SW-VnV/fret/contents/`)

| Path | Content |
|---|---|
| `fret-electron/` | Electron app: `app/` (React renderer + main), `app/cli/` (command line), `app/parser/` (FRETish → semantics), `analysis/` (dependency / diagnosis / realizability), `model/`, `controller/`, `docs/_media/userManual.md` (the user manual is the only authoritative document) |
| `tools/LTLSIM/` | `ltlsim-core` (local npm package, LTL trace simulation) + `ltlsim-electron`; `fret-electron/package.json` pulls it in via `file:../tools/LTLSIM/ltlsim-core` |
| `tools/Scripts/` | packaging / install scripts |
| `caseStudies/` | case studies |
| `PUBLICATIONS.md` | publication list (27 KB) |

Key dependencies (`fret-electron/package.json`): `antlr4@4.8.0` (grammar-driven parsing, not regex), `commander@12` (CLI), `d3` (requirement/component graphs), `ltlsim-core`, `mathjs`, `xml2js`, `csv`, `jszip`.

## 3. The six-step flow

### ① Elicit: write FRETish sentences

Restricted English, five parts: **scope + trigger condition + component + shall + behavior**, plus "timing modifiers" (`immediately` / `eventually` / `within …`).
Manual: `fret-electron/docs/_media/userManual.md`.

### ② Parse: ANTLR grammar → AST

`antlr4@4.8.0` appears among the runtime dependencies; the parser is in `app/parser/`. A parse failure yields **a diagnostic with positions**, not a thrown exception.

### ③ Semantics: one sentence compiles into **several shapes**

`compile(sentence)` in `app/parser/FretSemantics.js` returns `collectedSemantics`, producing four at once:

| Key | Shape | CLI selection |
|---|---|---|
| `ftInfAUExpanded` | Future tense, infinite semantics (`until` expanded) | `-l ft-inf` (default) |
| `ftExpanded` | Future tense, finite semantics | `-l ft-fin` |
| `ptExpanded` | Past tense | `-l pt` (outputs SMV by default) |
| `CoCoSpecCode` | **Lustre** (CoCoSpec dialect) | `-l pt -lang lustre` |

> This is the hinge of the whole flow: **the same natural-language sentence has different shapes under different logics/languages**, and the author must confirm which one they want. FRET does not choose for you; it lays out the candidates.

### ④ Dependencies: variable/component graph between requirements

`analysis/Dependency.js`, `DependencyMap.js`, `DependencySet.js`, `DependencyVisitor.js`, `connected_components.js`.
Purpose: group requirements by shared variables/components; the later realizability checks run at component granularity, and diagnosis can say "this group of requirements is mutually relevant".

### ⑤ Decide: realizability + consistency (Kind2 / JKind)

`analysis/realizabilityCheck.js` hands the Lustre file to an external solver:

```text
kind2 --lus_main <file> --enable CONTRACTCK --json <file.lus>
# exit codes: 0 realizable / 40 unrealizable / 30 unknown
```

It pulls two kinds of results from Kind2's JSON stream at the same time:

- `realizabilityCheck`: **does an implementation of these requirements exist**; when unrealizable it carries a `deadlockingTrace` (counterexample trace) and runtime.
- `satisfiabilityCheck`: **are these requirements self-contradictory**; `unsatisfiable` is judged directly as `UNREALIZABLE`.

So `UNREALIZABLE` has two sources and diagnosis must distinguish them—this is an easy place to copy incorrectly.

### ⑥ Diagnosis and tests

- `analysis/DiagnosisEngine.js` (38 KB) + `DiagnosisWorker.js`: the landing point of `--diagnose`, attributing unrealizability to specific requirements (which one to delete/change to restore realizability).
- `analysis/testrun.js` + `tools/LTLSIM`: requirement-level test case generation; the README says "with coverage metrics".
- `app/cli/listCLI.js`: project/component listing.

### Command surface (`app/cli/fretCLI.js`, commander)

```text
fretcli list [project]
fretcli formalize '<FRETish>' [-l ft-inf|ft-fin|pt] [-lang smv|lustre]
fretcli realizability <project> <component> [--solver kind2|jkind] [--timeout 900] [--diagnose] [--json [file]]
```

`formalize` **accepts only a single sentence** and prints the formalization; it needs no project. `realizability` needs a project and component (because dependency grouping is required). This neatly separates the "light" from the "heavy".

## 4. Mapping to this repo

| FRET | This repo ([`requirements/`](../requirements/README.md)) | Where it differs |
|---|---|---|
| FRETish five parts | Four parts (scope/condition/component/behavior) + a `时序` column | We have no `immediately/eventually/within` modifiers; timing is declared in a column |
| ANTLR grammar | Hand-written parser [`src/requirement.rs`](../../src/requirement.rs) | Much smaller grammar; no external toolchain ([`I2`](../detail/open-questions.md)) |
| Four formalizations | `G/H/F` three lines of text (`semantics.md`) | Only "shape"; no Lustre/SMV export |
| Dependency graph | None (replaced by the `Feature` column and the feature graph) | Requirement-level variable dependencies are not built |
| Kind2 checking | None | **No semantic consistency/realizability checking**; only the syntax-level `FRET-010` |
| Diagnosis engine | None | — |
| Requirement-level tests | **Monitor** (`req check`) | It "runs against the real world", not "generates cases against a model" |
| Ledger | **Unique to this repo**: `requirement/1` + `requirement-check/1` enter the chain ([F20](../features/F20-requirement-ledger.md)) | FRET has no chain; check results live only in the session |

## 5. Why FRET was not simply installed

`npm i` + `electron-builder` + `kind2`/`jkind` + an SMT solver (Z3/CVC4) is a **four-layer external dependency tree**, and Kind2's exit-code semantics change between versions (the source leaves a comment about this). This repo's test is "every conclusion can be reproduced on this machine"; nailing such a tree into the gate would turn gate failures from "our code is wrong" into "some binary was installed wrong".

The borrow / not-borrow decision that follows from this cost evidence is registered as [`I2`](../detail/open-questions.md); this section keeps only the cost facts behind it.

- Cost of the full install: the four-layer tree above, plus ANTLR, Lustre export, Kind2 checking, the diagnosis engine and requirement-level case generation.
- Smallest external surface if it is ever wired: `fretcli formalize '<sentence>'` — one sentence in, formalization out, stateless, suitable for wrapping as a single external tool call (the same shadow path as `python`/`go`), without installing Electron or Electron's Kind2. Whether to wire it is part of [`I2`](../detail/open-questions.md).

## 6. Where check results belong: this part is this repo's own answer

FRET's check results stay in the session; this repo's ledger puts them on the chain — capability and acceptance in [`F20`](../features/F20-requirement-ledger.md), the requirement-set spec in [`requirements/README.md`](../requirements/README.md) §7. This page does not restate that record shape.

Only then is "verified" a checkable, revocable, diffable, replayable fact rather than a self-report. This is also **the cross-industry reusable part**: any industry that delivers software needs the closed loop "requirement → check → evidence", and the last link of that loop is exactly what is most often missing.

## 7. References

- Repository and README: <https://github.com/NASA-SW-VnV/fret>, <https://raw.githubusercontent.com/NASA-SW-VnV/fret/master/README.md>
- CLI: <https://raw.githubusercontent.com/NASA-SW-VnV/fret/master/fret-electron/app/cli/fretCLI.js>
- Formalization choices: <https://raw.githubusercontent.com/NASA-SW-VnV/fret/master/fret-electron/app/cli/formalizeCLI.js>
- Realizability: <https://raw.githubusercontent.com/NASA-SW-VnV/fret/master/fret-electron/analysis/realizabilityCheck.js>
- Dependencies and versions: <https://raw.githubusercontent.com/NASA-SW-VnV/fret/master/fret-electron/package.json>
- Manual: <https://github.com/NASA-SW-VnV/fret/blob/master/fret-electron/docs/_media/userManual.md>
- Tutorial (NTRS): <https://ntrs.nasa.gov/api/citations/20220009659/downloads/tutorial20220502a.pdf>
