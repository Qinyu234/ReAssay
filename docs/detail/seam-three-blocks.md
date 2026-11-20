# Three-Block Seam Shape Table (emits / records)

Updated 2026-11-16. **A design draft: not an ADR, not scheduled — design ≠ acceptance.**  
Authoritative progress see [`../ROADMAP.md`](../../ROADMAP.md); ordering see [`02-priority.md`](../02-priority.md); mechanism see [`contract.md`](../contract.md); terminology see [`reference-es.md`](reference-es.md) §0.

The user's three parts: `model server` / `context worker` / MCP (the user's new meaning) = **`CommandCompiler`**. The request/tool surface is separately called the **MCP request surface** (≠ the third part). The three parts are Bus `Endpoint` labels ([`0030`](../adr/0030-kernel-meta-registry.md)), **not** registry entries. Pipeline map see [`0029`](../adr/0029-kernel-compilers-draft.md).

**What this table answers**: what each part **emits** outward and what it must **records**, so that the projection's `emits/records` can **cover it completely and stay continuous and unbroken** (one of the prerequisites for unfreezing A/B; projection cold start has already passed).

## 0. Discipline

1. **Truth only in the event store**; UI / projection / sidecar caches are disposable.  
2. **Narrative uses standard terms**: stored event / observation / denial / projection; the in-repo type name `StoredEvent` ≠ the standard Command.  
3. **No secret decisions**: the F15 wire (G1–G5) and Brief D1 (whether advance writes the world) are still open; already ruled: F08 compile gate, F09 path×op, tip = trust the OS, plan = port graph, F15 **loose assembly** — see [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md).  
4. **Not borrowed**: CloudEvents envelope, a second runtime, score-based selection, treating a sidecar HTTP as chain truth.  
5. **PI**: only "the contract shape that is small enough to still work" may be borrowed as reference; packaging PI/Cordis hierarchies into this repo's structure is forbidden ([`research/goal-industry-alignment.md`](../research/goal-industry-alignment.md)).

## 1. The four seams (three parts + the request surface)

| Part | Endpoint label | In-repo landing (clue) | Responsibility in one sentence |
|---|---|---|---|
| **Context worker** | `ContextCompiler` | `context` / `message` / `complete::compile_dialogue` | compiles dialogue blocks into **information-equivalent** messages for sending; does not reason, does not write protected-content primitives |
| **Model server** | `ModelServer` | `crates/reassay-model` (the frozen surface can be bypassed); `complete` inbound | assembles the full text → reasons → returns text / tool intent; **not** the F06 projection |
| **CommandCompiler** (the user's new MCP meaning) | `CommandCompiler` | `complete::apply_assistant` / `machine` / `instruction` | after the model returns → the registered primitive sequence (stored event); rejectable |
| **MCP request surface** (the old meaning converges here) | (request/tool surface, not one of the three parts) | `mcp::message` / `mcp::run_script` / CLI `agent` | the entrance triggered by humans/tools; the intercepting script surface ([`0022`](../adr/0022-light-mcp.md)) |

Data flow (structure, not a new protocol):

```text
MCP request surface ──script/text──► Context worker ──messages──► Model server
                                                                       │
                    ┌──────────────────────────────────────────────────┤
                    ▼                                                  ▼
              observation into chain                            CommandCompiler
              (outbound/external digest)                               │
                                                                       ▼
                                                            stored event / denial
                                                                       │
                                                                       ▼
                                                 Event store ──fold──► Projection
```

## 2. The emits / records main table

Column meanings:

- **emits**: the outward products **allowed to appear** at that part's boundary (to downstream or to humans), not local private stuff.  
- **records (must)**: shapes that must enter the event store (or land on disk as protected-content facts); if missing, the seam is "broken".  
- **records (forbidden)**: must not masquerade as truth or enter the comparison domain.  
- **projection coverage**: how the four F06 fields or the verify counts see it; "continuous" = adjacent parts' records are traceable through the same `seq` total order.

### 2.1 Context worker

| | Shape |
|---|---|
| **emits** | an information-equivalent list of message blocks (role + body byte intent); optional `DialogueChoice` (Reuse/Fresh) |
| **records (must)** | no mandatory standalone kind: if context selection affects reproducibility, it must be explainable in the following model turn's observation or in the dialogue fact; **must not** live only in memory |
| **records (forbidden)** | writing pricing / greedy choices as comparison-domain truth; a second dialogue store |
| **projection coverage** | does not directly occupy the four fields; continuity relies on the downstream model turn's `outbound`/`external` + dialogue `(path,bytes)` |
| **in-repo evidence** | `context::compile`; a new dialogue name when Fresh |

### 2.2 Model server

| | Shape |
|---|---|
| **emits** | assistant text (or a tool-call intent string); length and `permission_id` observable |
| **records (must)** | ① observation: `outbound` contract=`model/complete` payload contains `user_bytes` + permission; ② observation: `external` with the same contract contains `assistant_bytes` + permission (**a digest, not the full text**); ③ collapsed fact: assistant (and user) full text into the dialogue file = protected-content bytes ([`contract-replay.md`](contract-replay.md) §3) |
| **records (forbidden)** | treating model logits / vendor traces as chain truth; replacing append-only with a sidecar DB |
| **projection coverage** | the dialogue path enters `contents`; observations enter the verify counts (`outbound_events` / `external_events`) and do **not** enter the `first_difference` comparison domain |
| **in-repo evidence** | `complete.rs` does `engine.event`×2 first, then `append_block`; the known ordering inversion see [`contract-replay.md`](contract-replay.md) §3 (script before the full text) — **an attribution gap, not quietly fixed in this table** |

### 2.3 CommandCompiler (the user's new MCP meaning)

| | Shape |
|---|---|
| **emits** | a deterministic script / `StoredEvent` sequence (previewable via `plan::compile`) |
| **records (must)** | each successful step: `kind=instruction` + forward/inverse; rejections: `denial` (capability / run-time rejection; **F08 grammar / compile hard failure = the whole segment does not run and no denial is written**); external tools: `fs.*` stored events after shadow merge + the necessary observations |
| **records (forbidden)** | unregistered primitives writing to disk directly; treating `Unsupported` as a successful emit |
| **projection coverage** | the four fields `tip` / `contents` / `verbs` / `denials`; cold-start continuation depends only on the projection |
| **in-repo evidence** | `apply_assistant` → `machine::run_planned`; `mcp::run_script` |

### 2.4 MCP request surface

| | Shape |
|---|---|
| **emits** | user text → dialogue user block; or a script string → the parsed Step stream |
| **records (must)** | `mcp::message`: the user block enters the chain (FS dialogue file); `run_script`: the same instruction/denial rules as CommandCompiler |
| **records (forbidden)** | the request surface privately holding a second truth; bypassing `Engine`/`Caps` |
| **projection coverage** | same as 2.3; message only adds dialogue contents |
| **in-repo evidence** | `mcp.rs`; CLI `mcp-message` / `agent` |

## 3. The falsifiable criterion for "complete coverage and continuous unbroken"

Any one of the following failing ⇒ the seam is broken (A/B must not be unfrozen):

1. **Total order**: for any model turn, outbound → external → (collapsed dialogue fact) → derived instruction must be traceable by `seq` in `records` and acyclic.  
2. **Digest ≠ truth**: observations such as `assistant_bytes=N` **cannot** replace the dialogue file bytes; when the dialogue fact is missing, the projection `contents` must not pretend the turn is complete.  
3. **Compile boundary**: every write effect that CommandCompiler emits must be attributable to a registered `StoredEvent` variant; illegal shapes fail hard at the `admit_compiled` entrance and write no denial (F08 already ruled).  
4. **Projection closure**: with the F06 projection alone (+ re-mounting contents) it must be possible to continue the **deterministic** suffix after that turn; replaying model sampling is not required.  
5. **Three prohibitions**: seam records **do not** introduce score, win/loss, or automatic-selection fields ([`0017`](../adr/0017-ab-target.md)).

**Coverage check (delivered by this document)**: all four parts in the main table have emits/records (must/forbidden)/projection coverage; aligned with `complete`/`mcp`/`projection` evidence; open conflicts are externalised to the decision plan.

## 4. Mapping to projection fields

| Projection field | Seam source |
|---|---|
| `tip` | the last `seq`+`hash` after any part appends |
| `contents` | protected-contents fold = the result of applying stored events + collapsed dialogue files etc. as `(path,bytes)` |
| `verbs` | surface verbs that CommandCompiler / the request surface may emit (static table) |
| `denials` | rejections entering at the request surface or during Compiler run time |

Observation (outbound/external/decision/read) **counts** toward verify counts and does **not** occupy the four fields on its own — "coverage" = explainable from the chain, not inflation of the four fields.

## 5. Explicitly not doing (this design)

- Not unfreezing A/B, forking, F14 A/A.  
- F09: the `src/acl.rs` path×op presets are already BUILD; the complete `can(op,V)` wired to Engine is still deferred.  
- Not inventing the F15 task wire (loose assembly / registration verifiable; group G not closed).  
- Not fixing the complete ordering inversion (only naming it).  
- Not unfreezing `reassay-model` into a mandatory runtime.  
- Not adding CloudEvents / a standalone message-bus product.

## 6. Revisions

| Date | Note |
|---|---|
| 2026-11-16 | First draft: responding to ROADMAP's "three-block seam shape table"; design closed, the implementation gate opens separately |
