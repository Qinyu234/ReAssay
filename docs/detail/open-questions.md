# Open Items and Gap Register

Updated 2026-11-16. **Registered only: not scheduled, not resolved, no solution presumed.** Split out of, and merged from, the "open", "gap" and "candidate requirement" paragraphs of [`0046`](../adr/0046-three-views.md) / [`0047`](../adr/0047-equivalence-and-observation.md) / [`0048`](../adr/0048-command-level-replay.md) / [`0049`](../adr/0049-grammar-and-proof.md); duplicates (pre-image bound to tip, arm-sequence references) have been merged into one entry. Current mechanism see [`contract.md`](../contract.md); feature ordering only in [`02-priority.md`](../02-priority.md). Banned terminology see [`reference-es.md`](reference-es.md) §0.

**Semantic alignment (2026-11-16 wave 2, already in code)**: `trial::PathBytes`, projection field / `--json` key `contents`, on-disk type `StoredEvent` (≠ the standard Command, ≠ `std::process::Command`).

## A. The complementary mechanism of grammar × formal proof

The user stated explicitly on 2026-11-15 21:11 that "the concrete mechanism has not been written well"; the following does not invent a mechanism on their behalf; not scheduled, and **no `specs/` is created**.

| # | Open item | Source |
|---|---|---|
| A1 | How the grammar layer produces provable propositions, and how proof objects bind to the schema version | [`0049 §4`](../adr/0049-grammar-and-proof.md) |
| A2 | Whether proof artifacts are compile-time objects outside the chain or facts inside it (if they pass admission and stay outside the chain, P0 is broken) | same |
| A3 | How old proofs are invalidated after a grammar change | same |
| A4 | On failure, reject the append and record a `denial`, or fail at compile time | same |
| A5 | The introduction order and minimal cut for TLA+ / Lean | same |
| A6 | **Formalising the "correctness proof" itself** (a property proof for the core `schema + append + fold`) | user 2026-11-15: "will consider a formal correctness proof in the future; this complexity is a bit high, will consider it later" |

A5 was previously recorded only as a viewpoint, not a plan: `specs/append.tla`, three variables `chain/tip/pending`, three actions `Append/Reject/Fork`, two invariants `NoFork` + `DenialReplayable`. Lean's prerequisite = pre-image bound to tip (see B2), otherwise the first output exposes this hole rather than a theorem; `tests/replay_undo_equiv.rs` is the executable version of the inverse law — promoting that test to a theorem, not inventing something new.

**A6 is not the same thing as A1–A5**: A1–A5 ask "how grammar and proof complement each other, and what the mechanism is"; A6 asks "whether to give the core itself a formal correctness proof". A5's minimal cut can serve as A6's prerequisite, but the user explicitly said A6 is **high complexity and to be considered later** ⇒ not scheduled, no tool selection, no `specs/`, and no promotion of A5's viewpoint to a settled plan.

## B. Replay / A/B related

| # | Open item or prerequisite | Source |
|---|---|---|
| B1 | **How another arm's stored-event sequence is referenced as an on-chain object** (changing the configuration = changing the stored-event sequence itself; the fork point must be reproducible). The comparison object is still the first byte difference of (path, bytes), not extended to the three layers "definition graph + execution record + protected contents" | [`0046 open item ②`](../adr/0046-three-views.md), [`0047 open item ④`](../adr/0047-equivalence-and-observation.md), [`0048 §1`](../adr/0048-command-level-replay.md) |
| B2 | tip / disk consistency assertion: **STOP** — the user ruled "disk modification trusts OS kernel interception"; this repo makes no assertion | [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md) |
| B3 | The gap between `trial::first_difference`'s two-valued outcome and `incomparable` | [`0047 §8`](../adr/0047-equivalence-and-observation.md) |

No longer in this repo's scope, no longer open: "the recordable read-interface shape" and "external return-value binding granularity" exited with program-level backtesting; [`0047`](../adr/0047-equivalence-and-observation.md) §2–§6 are kept as program-level backtest analysis.

## C. Events and observations

| # | Open item | Source |
|---|---|---|
| C1 | Whether an observation is a payload field or an independent kind | [`0047 open item ①`](../adr/0047-equivalence-and-observation.md) |
| C2 | How the four `EventKind` categories are split / deprecated | [`0047 open item ②`](../adr/0047-equivalence-and-observation.md) |

## D. Views

| # | Open item | Source |
|---|---|---|
| D1 | Whether Brief "advance" writes protected contents and what its inverse is (build / run dual state and the port-graph canvas are **already ruled**; whether advance writes to disk is still pending a ruling) | [`0046 open item ①`](../adr/0046-three-views.md); [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md) |
| D2 | Disambiguating the line-level instruction `Edit` from the view `Edit` (`04-implementation-notes.md:27`) | [`0046 open item ③`](../adr/0046-three-views.md) |
| D3 | How `Incomparable(Missing[])` merges with the `reassay model` four-field projection | [`0046 open item ④`](../adr/0046-three-views.md) |

## E. Known gap register (register only, not scheduled)

Source: [`0049 §6`](../adr/0049-grammar-and-proof.md).

| Gap | Evidence |
|---|---|
| The grammar seals verbs only, not arguments | `src/machine.rs:240 argv: Vec<String>` free strings; `mcp_tools.rs:23 bash_template: Option<String>` loadable from JSON ⇒ what the agent "borrows" would be the opaque single step itself; real sealing requires typed argv and no free templates. **This is the only place where strict registration is not yet implemented** |
| Context is not under absolute control | `client.rs:93-96` hard-coded system message (not in protected contents, no F/B, undeletable); `src/context.rs:152-161` `greedy_choice` automatically decides Reuse/Fresh, `drop_most_expensive_exchangeable` drops blocks by budget; `:97-103` / `:141-166` / `:109` rewrite messages per endpoint (Anthropic rewrites Tool into a `[tool]` user message and hard-codes `max_tokens:2048`; DeepSeek injects `thinking:disabled`) |
| Local inference can only be disguised | `pricing/endpoint.rs:53-76` `Endpoint` a 23-item closed enum with no `Local`/`Custom`; `client.rs:248-270` only DeepSeek / DashScope have `*_BASE_URL` overrides; `:223-245` `resolve_api_key` requires a non-empty key ⇒ it can only be disguised as DeepSeek, and the collapsed fact's backend/model/template/tokenizer binding is all wrong ⇒ `incomparable`. What really needs to be compatible is not the URL but binding these dimensions into an in-chain fact |
| The direction to relax | Grammar limits "what can be done", not "the factual dimensions that must be bound into a fact"; otherwise disguise is forced |
| The two acl tables are not unified | `acl/<u64>` (F19/R21/R28: write / delete / revoke / execute, by which `Engine::authorize` judges) and `acl::path_op_allowed` (F09: a **preset** that only special-cases `root` and otherwise judges by the `PermissionId` string, `src/acl.rs:31`; `Caps::default_open()` hands the machine `root_permission()`, `src/capability.rs:94`) are **two** key spaces. Measured 2026-11-19: this is **not** a bypass — every FS step goes through `engine.execute` (`src/machine.rs:473`), so `acl/<u64>` gates script writes too and revoking `write` in the permission card does block them; what the second table adds for the desktop is nothing, because its default is root. Judging in one place still requires ruling S1 (the permission carrier) and whether `permission_id` switches to a numeric id |
| Requirement text names a deleted verb | R16's predicate defines `edit` as "`fs.sed_subst` / `sed -i Nc,TEXT`" — fixed 2026-11-19 in the vocabulary; the requirement sentence itself says "the edit path" and means the [F16](../features/F16-edit.md) view, not the verb |

**Closed 2026-11-19**: "after `undo`, writing the same path again leaves the path invisible" is fixed as [R30](../requirements/features.md) / [F30](../features/F30-rewrite-after-revert.md) — the write clears the hidden marker, and `verify` agrees again. The reason it was registered rather than patched stands: the requirement and its witness came first, the code second.

**Candidate action (not scheduled)**: the hard-coded system message in `crates/reassay-model/src/client.rs:93-96` ("No pipes, no &&/||, no cargo/curl/python") is a natural-language prohibition that relies on model obedience and is re-injected on every request — the worst form of the after-the-fact layer (not that the check happens late, but that no check happens at all, only a request that the other party not do it). Per the grammar-layer principle it should be **deleted outright** rather than rewritten or strengthened; the interception grammar itself is already the only expressible shape. See [`0049 §3`](../adr/0049-grammar-and-proof.md).

## F. Candidate real requirement: delete one message outright (not scheduled, not confirmed)

Source: [`0048 §5`](../adr/0048-command-level-replay.md).

Pain point: a wrong assumption pollutes the following rounds, and repeated "don't do that" corrections consume the context budget with noise. The requirement is to directly modify or delete a given assistant message and re-run from that point, rather than appending prohibitions.

80% already exists in the repo: `src/message.rs:64-65` each message is an independent file `{CTX_ROOT}/{dialogue}/{seq:06}.{role}`; `:143 delete_block` = `Command::rm`; `:139 append_block` = `Command::redirect`; `SedSubst/SedInsert/SedDelete` line-level edits, all with inverses. What is missing is **orchestration**: locate by `dialogue+seq`, batch-`undo` the instructions with seq≥k back to the re-run start, then automatically re-run and compare.

Two hard constraints: `:120 next_seq = max+1` ⇒ after deleting a middle message, a direct append lands at the end, so **deleting a single message does not work**; the following blocks must be deleted too; `complete.rs:133` executes the script first and only at `:135-137` writes the conversation ⇒ the operation must include an instruction-side F/B rollback.

**The precise meaning of "delete outright"**: a real deletion inside protected contents (the model can no longer read it), but not in the chain (append-only; the deletion itself is an `rm` append carrying an inverse). Control and auditability hold at the same time.

**Falsifiable acceptance (six steps)**: ① locate `dialogue+seq` and read the body back → ② `undo` each instruction with seq≥k so that `workspace.snapshot()` returns to before round k → ③ `SedSubst` the change or `delete_block` a real delete, removing every correction / apology block → ④ re-run forward from that point, and the final protected contents are byte-identical to "giving the right information from the start and running once" (`first_difference == None`) → ⑤ the control group keeps appending "don't do that" and still relapses → ⑥ `verify_chain` passes, and the old wrong trajectory is still queryable on the chain.

Four boundaries: no re-sampling after the operation (otherwise the new collapse may err again); if the source of the error is upstream in the context, swapping the assistant message only swaps one collapse result; "don't do that" mixes wrong facts (deletable) with real constraints (not deletable, they belong in schema/admission), so triage is required before the operation; cutting everything from k also hits correct changes unrelated to the error, so the rollback scope must be decided by dependencies.

**The precise meaning of "the flow can be optimised"**: the optimisation object changes from prompt wording to "the operation point on the historical trajectory + the way it is operated"; deleting round k / editing round k / deleting up to round m are each a runnable experiment, the metric = first difference of the final protected contents, step count, context bytes, bill and time, and the comparison = the two arms' first difference.

## G. The mechanism of task registration is undecided (to be developed, but the shape was not given)

The user gave **task registration (A/B-able, to be developed)** on 2026-11-15 together with three checking requirements: ① whether the whole-chain checkpoints exist **as declared**; ② appendonly protection; ③ whether **the whole script** is brought into FS/SQL protection. But **the declared shape of a checkpoint was not given**. The observable behaviour and the three falsifiable criteria are registered as [`features.md`](features.md) F15 / B11 / S12; the following mechanisms **are not invented on their behalf**, and F15 does not fix the wire shape.

| # | Open item | Source |
|---|---|---|
| G1 | The **carrier and format of the checkpoint declaration**: an on-chain object, a field of the task definition, or an independent record kind | user's framing 2026-11-15; [`features.md`](features.md) F15 |
| G2 | The **granularity** of checkpoints: per instruction / per pipeline segment / per **monitoring point** / per port condition (not in the "fact collapse" framing). User 2026-11-16: **the most basic checkpoint ≈ a performance test** (isomorphic with the mechanism) — whether it becomes a **default kind** still belongs to this item, no secret decision | same; adjacent to [`contract-replay.md`](contract-replay.md) §3; F11; [`lang-verify-toolkit.md`](lang-verify-toolkit.md) |
| G3 | The enumeration framing of "**the whole script**": how the path set is delimited; whether compile artifacts and external-tool scripts count (borders group H) | same |
| G4 | The final relation between a task as an on-chain object and **B1 above**, "how another arm's stored-event sequence is referenced as an on-chain object". **This item does not dissolve B1**: F15 provides registration and validation, not a ruling on the arm-sequence shape | this document B1, [`0046 open item ②`](../adr/0046-three-views.md) |
| G5 | On registration failure, reject the append and record a `denial`, or fail at compile time / entrance time | isomorphic with A4, but scoped to task registration; [`contract-grammar.md`](contract-grammar.md) §2 |

**Boundary**: F15's "A/B-able" only means the shape of the comparison unit, and **does not unfreeze** the strategic freeze in `02-priority.md`; the `S5 → S10` gate is unchanged.

## H. Recoverability of compiled / performance code artifacts (future, not scheduled)

User 2026-11-15: "for compiler languages like C++, I suggest performance code must be explicitly considered, **otherwise explicitly keep the IR and the binaries, not just the cmake version and parameters**, though of course I am not considering this complexity now". User 2026-11-16 added: **cpp is not allowed to exist in the codebase** → group H is upgraded to **forbidden to include** (not scheduled, no interface reserved, no toolchain wired, the `(path, bytes)` model unchanged).

| # | Register entry | Note |
|---|---|---|
| H1 | Recording only build parameters is not enough to restore | compiler version / flags / environment differences make the same source produce different bytes; recording the `cmake` version and parameters ≠ recording (path, bytes) bytes. If protected contents are replayed at instruction level forward/inverse, the artifact bytes must be self-sufficient |
| H2 | Two optional boundaries (**not chosen**) | ① bring compiled artifacts into the `(path, bytes)` world / a unified recording protocol; ② do not include them, and instead keep the **IR and the binaries** as explicit facts. Neither is scheduled |
| H3 | Relation to F15 | F15 ③ "the whole script within the protection domain" covers scripts only; whether compiled artifacts count as "scripts" is undecided, on the border of G3 and H |

Group H does not conflict with [`features-build-reuse.md`](features-build-reuse.md) §2.4's STOP "program-level backtesting": this is about **artifact recoverability**, not re-executing a program or judging program equivalence ([`0047`](../adr/0047-equivalence-and-observation.md) already ruled the latter undecidable).

## I. Formal toolchain and CNL-ising agent output (direction, not scheduled)

User 2026-11-15 22:52 gave a four-layer mapping (TLA+ / Kani·Verus / Cedar·Lean / LLM assistance + human audit) and raised "for our operations a clearer business language is needed; the development of CNL must not be underestimated, and engineering practice should start thinking about CNL-ising agent output". **External verification and alignment archived** in [`research/cnl-and-formal-methods.md`](../research/cnl-and-formal-methods.md) (2026-11-16 added §3.1 narrowing suggestion for the object scope: take declarative output, not all output; §3.2 feature artifact landing and a correction suggestion for the "CNL rate" shape; §3.3 the spec-chain hub and the SBVR expression / verification tension); this group **only registers open items**: not scheduled, no tool selection, no `specs/`, no new feature, no new dependency, no code change.

| # | Open item | Source / border |
|---|---|---|
| I1 | Whether CNL is a candidate for G1's "carrier and format of the checkpoint declaration"; the object scope (all output / declarative output / structured tool calls) has been narrowed by archived §3.1 to the **suggestion "declarative output = task checkpoint declarations + A/B admission rules"**, because ① all output has no primary support and conflicts both with not discriminating on intelligence and with F08's grammar layer, and ③ belongs to the grammar layer, not CNL. 2026-11-16 adds the **most upstream landing = the feature design artifacts themselves** (I8). **The narrowing is a suggestion awaiting user confirmation and does not dissolve G1**; F15's wire shape does not change because of it | user's framing; this document G1 / I8; [`F15`](../features/F15-task-registry.md); [`research/cnl-and-formal-methods.md`](../research/cnl-and-formal-methods.md) §3.1 / §3.2 |
| I2 | Who defines CNL's **grammar and parser**, and whether it is in-house: SBVR gives only business vocabulary and rule semantics and explicitly excludes language analysis from its scope; ACE / FRETISH each have a grammar but neither is a general standard that can be adopted directly. **The first question was ruled on 2026-11-19**: the requirement layer ([`requirements/`](../requirements/README.md)) uses a FRETish subset + an in-house parser [`src/requirement.rs`](../../src/requirement.rs) (scope word one of four, component word one of two, only `shall`, controlled vocabulary), **no external tools**; the same day FRET's upstream pipeline was verified, borrowing the flow but not the runtime ([`research/fret-pipeline.md`](../research/fret-pipeline.md) §5). Still **not ruled**: which grammar the feature-layer artifacts (I8) and the SBVR modal subset (I11) use, and whether to wire Kind2-class model checking (currently syntactic-level contradictions only) | archive §2; [`contract-grammar.md`](contract-grammar.md) §2 grammar layer; [`requirements/README.md`](../requirements/README.md) §9 |
| I3 | CNL's **compilation target and binding**: → checkpoint properties / TLA+ specs / Cedar policies / Lean models; whether the compilation result is a compile-time object outside the chain or an in-chain fact, and what version it binds | isomorphic with **A2** "whether proof artifacts belong inside or outside the chain" and A3 "old proofs invalidated after a grammar change" |
| I4 | **The framing of "run-time guarding" is undecided**: mainstream TLA+ is design-time specs + TLC; trace checking is an instrumented side channel / after-the-fact, conflicting with `contract-grammar` §2 "must not be made into an after-the-fact gate". This repo's chain is already a complete trace and needs no instrumentation. How design time / pre-append admission time / side channel divide the work is undetermined | archive §1, §4; [`contract-grammar.md`](contract-grammar.md) §2; A1 / A5 |
| I5 | **Business language must not become a second truth outside the chain**: SBVR describes itself as a business language independent of information-system design, and Cedar puts policies in a static policy set; copying that would break the replayability of the `can(op,V)` decision. For CNL declarations as derived / compilation intermediates, how their version and compilation result bind to the chain is undetermined | archive §4; **A2**, **B1**, [`0038`](../adr/0038-delete-render-layer.md), [`0044`](../adr/0044-registration-is-a-role.md) |
| I6 | **Who bears the maintenance cost**: CNL lowers the audit cost per declaration but adds the ongoing maintenance cost of grammar / dictionary / checking tools; APOLLO-style repair covers the sampling cost of proof generation, not spec and grammar maintenance. Who maintains the dictionary and grammar, and how the human audit checklist for agent-generated proofs (`assume` / `admit` / `external_body` / `axioms` / modified specs) lands, are both undetermined | archive §1, §3 |
| I7 | **Same-name disambiguation**: Cedar Analysis's `Incomparable` (two policy sets each allowing some requests the other does not) and this repo's `Incomparable(Missing[])` (incomparable because fields are missing) are **the same name for different things**; registered only, this repo's semantics unchanged | archive §1; this document B3, [`0047`](../adr/0047-equivalence-and-observation.md) §8 |
| I8 | **Write feature design artifacts in CNL** (user suggestion 2026-11-16: convenient for testing / recording / long-term maintenance, provided it is "not a fastfood / slop project"). Aligns with the most upstream landing of §3.1 ② and [`features/README.md`](../features/README.md) §0 items 3 / 5. **Grammar undecided**: Gherkin/BDD (secondary source) gives only the Given/When/Then shape, with semantics carried by step-definition glue, so parser and grammar are not self-sufficient; whether to adopt some controlled shape, and whether to generate executable tests, are both undecided and **do not dissolve I2 / I3** | archive §3.2; this document I1 / I2 / I3; [`features/README.md`](../features/README.md) §0 |
| I9 | **The "CNL rate" as a form of health review** (same user note). The archived §3.2 narrowing suggestion = keep the health intent, take a **two-valued judgement + missing list** (which features' acceptance criteria are not yet controlled declarations, listing the gaps one by one), **no continuous rate computed, no thresholds, no admission gate, no ranking**: ① Goodhart (a measure ceases to be valid once it becomes a target, secondary source), ② isomorphic with F07's `Incomparable(Missing[])` listing gaps without scoring / F13's zero score. **The narrowing is a suggestion awaiting user confirmation**; it changes no criterion in §1, adds no feature, is not scheduled, selects no tool | archive §3.2; [`features.md`](features.md) F07 / F13; [`0017`](../adr/0017-ab-target.md) (the three prohibitions apply only at the A/B target layer; not directly violated here) |

| I10 | **spec-chain boundary** (user 2026-11-16: features carry PRD proposals / ADR design and are the shared roadmap index for development and verification tests). the feature serving as a **hub index** holds, but two things are not crossed over: ① **ADRs are not moved upstream** — SDD puts design decisions into an upstream spec, whereas this repo's [`adr/README.md`](../README.md) states that an ADR is an **after-the-fact decision record** and "an ADR is not the only truth"; ② "roadmap" is not progress — [`features/README.md`](../features/README.md) §0 item 6 states that progress lives only in `ROADMAP.md`. How PRD / feature / test bind to each other (mutual ID references / single source) is undetermined | archive §3.3; [`features/README.md`](../features/README.md) §0; [`adr/README.md`](../README.md) |
| I11 | **The borrowing boundary and decidability of SBVR-type CNL**: the mechanism is real (fact types = noun concepts + verb concepts; structural rules = alethic `necessary/possible`, operative rules = deontic `obligatory/permitted`; declarative + semantic formulations → logical form), but SBVR calls itself *greatest expressivity of any OMG modeling language*, which is **the opposite direction** to this repo's [`contract-grammar.md`](contract-grammar.md) §2 "deliberately limiting expressiveness in exchange for decidability". Borrow only the semantic skeleton, **not maximal expressiveness**; which modal subset to borrow, how to preserve decidability, and who owns the parser (bordering I2) are undecided. **Does not dissolve I2 / I3 / I5**, changes no criterion in §1, creates no `specs/` | archive §3.3, §2; this document I2 / I3 / I5; [`contract-grammar.md`](contract-grammar.md) §2 |

**Boundary**: group I is a direction register, not a plan. The strategic A/B freeze, `0017`'s three prohibitions and `0038`'s STOP are not lifted; **A6** (formal correctness proof) is still not scheduled, and **A5**'s TLA+/Lean minimal cut is still a viewpoint, not promoted to a plan; the feature pages under [`features/`](../features/README.md), the B1–B11 of [`features-build-reuse.md`](features-build-reuse.md) §2.3, and the counts and conclusions of §4's S1–S12 and §5's inventory snapshot in [`features-modules.md`](features-modules.md) are all unchanged by this group.

## V. Per-language verification tools (means ruled by design, executor not ruled)

User 2026-11-16: verification tools = the centre of gravity of per-language development; mut + fuzz + CRAP, formal methods, bit, staging, lint, registration precompilation, checkpoint ≈ performance. Rulings see [`lang-verify-toolkit.md`](lang-verify-toolkit.md) / decision-plan. The following **does not rule on their behalf**:

| # | Open item |
|---|---|
| V1 | Whether lint goes into CI; per-language parser choice; whether it merges with group I's CNL |
| V2 | The full boundary of the five-language compiler pre-substitution adapter relative to the current T0b (0033 vs shadow merge) |
| V3 | Whether per-language mut / fuzz is done at all, and in which language first |

**Boundary**: host `mutate` / `crap` / in-repo fuzz **continue REUSE**; this group starts no executor.

## W. Problems the actual 5×2 run surfaced (2026-11-18; unruled items registered only)

The actual run see `cargo run --example lang5x2`; the four fixed items are recorded in [`ROADMAP.md`](../../ROADMAP.md). The following **does not rule on their behalf**:

| # | Open item |
|---|---|
| W1 | **Whether a failing script-running tool aborts the script**: `python x.py` tolerates a non-zero exit (the script continues), while `go run` / `java` / `node` do not (the script stops). bash always continues, whereas this repo's "stop on a bad line" leans fail-fast; both framings are defensible, not ruled |
| W2 | **Interpreter resolution**: on this machine `python` on PATH is a WindowsApps stub (exit 9009), and the kernel cannot tell "there is a python that can install things" from "there is a python that can run". `scripts/check.ps1` already has a `Resolve-Python` workaround, but "who resolves the interpreter and whether the result enters the chain" is not ruled; the two py cells of 5×2 currently rely on the real interpreter being put on PATH externally |
| W3 | **Whether `./NAME`'s argv counts as protected contents**: for now it is only "run an artifact" (`Exec` + ACL); arguments are not reinterpreted and do not enter the chain. If A/B or checkpoints are later to be done by argv, the arguments would have to be bound into facts |
| W4 | **Where the toolchain cache lives**: the `go` cache is already pinned to `<state>/deps/go` (outside the world, content-addressed). `javac` / `rustc` have no equivalent cache, and `rustc` recompiles everything every time. Whether cache directories should be unified, and whether they count as evidence of "what has been installed", is not ruled |
| W5 | **The five languages leave different things in the world**: in the same agent build, `rustc` puts `tools.exe` into the world, `javac` puts `Tools.class` into the world, `go run` leaves nothing, and `python` / `node` leave nothing either (`__pycache__` is the derived surface). This is not a bug (artifacts counting as world contents is already ruled in §2.5), but if 5×2 is to compare across languages (F07 / F13), "different world contents" and "the same task" are two different things — whether to declare artifacts as the derived surface is not ruled |
| W6 | **Tool self-rejection of ciphertext leaves no trace on the chain**: the agent rejecting `.env` by path name appears only in `RunReport.log`, not in the `denial` stream (`denial` records only entrance rejections). Also: the world rejects path segments starting with a dot, so a `.env` **cannot exist** in the world, and the contract "grep / glob results skip ciphertext" cannot be tested in 5×2 — either create a ciphertext file (pushing the world model) or admit that it holds only on a real disk |
| W7 | **The ten cells share one world, so cells are order-coupled**: the `out/*.txt` written by a language that ran earlier is seen by the `glob` of a language that runs later (measured: node's `glob *.txt` has two extra lines). Currently worked around by narrowing the pattern to `note*.txt`. Whether each cell should get an independent world (or be undone after each run) is not ruled; an independent world would degrade "undo" into single-cell self-certification |
| W8 | **The shape and cost of `go run`**: `go run .` relinks inside the shadow on every call (6 calls, about 77 seconds this time, eighty percent of the ten-cell total). Switching to `go build -o bin .` and then `./bin` would be faster, but that is **another shape under test** (`./NAME` rather than `go run`); which one 5×2 should test is not ruled |
| W9 | **Failing steps record exit codes in two ways**: tools that tolerate failure (`python` / `curl`) put it in the log line, where an `exit=` field could be added; tools that do not tolerate failure turn the whole step into an `error` line, and the exit code appears only in the error text `exit 2: …`. The same thing in two shapes, whose root cause is W1's split on tolerance — rule W1 first and then unify; do not patch half of it |
| W11 | **Every line edit parses, splices and rewrites the whole file** — measured 2026-11-19 on the release binary, 200 `sed -i` edits, `verify` replaying forward-inverse-forward three times per record: 17 ms on a 20-line file, 153 ms on a 2 000-line file (same record count, 100× the data). The content-anchored scan added by [`0051`](../adr/0051-content-anchored-inverse.md) is inside the noise; the rewrite is the cost, and it predates that ADR. The named fix is a document model with a rope or a line index instead of "parse → splice → render" per edit. **Not scheduled**: correctness came first (that was the ruling), and 150 ms for 200 edits is not yet paid for. Optimise only after measuring again on a real workload |

**Closed 2026-11-19**: W10 (line-number-addressed inverses) is ruled and landed — the inverse of a line edit is `fs.sed_restore`, anchored by content, with the line number kept only as a tie-break hint ([`0051`](../adr/0051-content-anchored-inverse.md), [R31](../requirements/features.md), [F31](../features/F31-edit-revert-anchored.md)). The inverse grew, as [R31]'s ruling allows; a block that no longer exists is refused through the denial path. Recoverable reverts after a *conflicting* edit would need per-line identity in the document model — not scheduled.

## S. Ciphertext / secrets (principles ruled, wire not given)

User 2026-11-16: the key to ciphertext = **kernel management**; the project **secret permission type** (suggested: reference NT); during processing the kernel **substitutes**; plaintext only reaches the **final recipient** (sent by it when a direct pass is impossible) or an **authorised user**. Principles and the transitional gate see [`secrets-kernel.md`](secrets-kernel.md). **Not invented on their behalf**:

| # | Open item |
|---|---|
| S1 | The **carrier** of the "secret" permission type: a project settings field vs an extension of `permission_id` vs a separate ACE table; how it unifies with F09 path×op |
| S2 | The **substitute**'s shape: a placeholder string / an opaque handle / a content hash; whether it enters the chain as a fact or is run-time only |
| S3 | The criterion for **cannot go straight through**: which edges (model / external tool / cross-machine) are forbidden to carry plaintext |
| S4 | The **authorised user** enumeration and grant / revocation; whether it can be replayed into `can(op,V)` |
| S5 | Whether the current root / `is_secret_path` coarse gate **weakens or removes the escape hatch** under the target shape |

**Boundary**: no substitution engine implemented; no NT SID / SDDL brought into the repo; no raising `0044` Rights to a permission source.

## Boundary

Not scheduled, no code changes. The strategic A/B freeze, [`0017`](../adr/0017-ab-target.md)'s three prohibitions and [`0038`](../adr/0038-delete-render-layer.md)'s STOP are not lifted; [`0045`](../adr/0045-projection-first.md)'s projection cold-start acceptance is still the prerequisite for unfreezing.
