# Controlled vocabulary

2026-11-19. FRET's ambiguity analysis requires every content word to have an **anchor**: a word is either a structural word in the sentence form (a/the/shall/…),
or it is in the table below with a writable statement of what it observes in the code. A word not in the table = ambiguity, and the gate goes red immediately (`FRET-003`).

The `词` column separates variants of the same stem with `/` (`append / appended`); `src/requirement.rs` performs the normalization.
The `类` column has only six values: `事件` (a row on the chain), `状态` (a property that can be true or false), `动作` (an operation that changes the world or the chain),
`实体` (a thing in the world), `字段` (a segment of a record), `限定` (a word that bounds scope/order). `组件` (kernel/interface)
is not in this table — it is a field of the sentence form and is governed by the `组件` column.

| 词 | 类 | 可观察 |
|---|---|---|
| requirement / requirements | 实体 | A row in the requirement table, and the `requirement/1` record on the chain |
| check / checks | 实体 | The `requirement-check/1` record: per-row results of one check |
| skip | 字段 | Third verdict state: this session did not trigger the requirement (not a pass) |
| record / records / recorded / recording | 事件 | A line of `events.jsonl`: `kind` + `payload` + `hash` |
| append / appends / appended / appending | 动作 | A new line at the chain tail, `seq` +1, `prev_hash` linked to the old tip |
| chain | 状态 | `seq` contiguous, `prev_hash` linked, content re-hashed |
| append-only | 状态 | The bytes of existing rows do not change (prefix hash unchanged) |
| recomputable | 状态 | `verify` replays the world and matches the snapshot byte for byte |
| log / logs / logged / logging | 动作 | Append a record to the chain |
| change / changes / changed | 实体 | A write already on the chain (`StoredEvent`) |
| revert / reverted / reverts | 动作 | Execute again through the inverse (`undo`) |
| compensate / compensating / compensated | 动作 | Append an inverse record without rewriting history |
| instruction | 事件 | A record with `kind=instruction` (forward/inverse pair + actor) |
| request | 实体 | An instruction waiting to be executed |
| refuse / refused / refuses | 动作 | The gate rejects before entering the chain (`deny`) |
| denial | 事件 | A record with `kind=denial` |
| attempt / attempted / attempts | 动作 | Initiate an operation; segment 1 of the denial payload records the rejected path |
| reason | 字段 | Segment 2 of the denial payload (the refusal reason) |
| read / reads | 事件 | The `event/read/1` record |
| observe / observed / observes | 动作 | Read the world once, recording only a digest |
| digest | 字段 | Segment 1 of the read payload: 16 hex characters |
| length | 字段 | Segment 2 of the read payload: byte count |
| only | 限定 | The shape has no other field/branch |
| grow / grows / growing | 动作 | `seq` increases monotonically |
| derive / derived / derives | 动作 | `Projection::fold` derives it from the chain |
| view / views | 实体 | A projection (three views), not on the chain |
| out | 限定 | Not inside that set |
| projection / projections | 实体 | `Projection` (a read-only view of the chain) |
| open / opened / opens | 动作 | Open a projection (read-only) |
| read-only | 状态 | The world is not written while open |
| write / writes / wrote / written / writing | 动作 | World bytes change |
| world / worlds | 实体 | A set of `(relative path, bytes)` |
| compare / compared / compares | 动作 | Compare two worlds (`compare` / `trial`) |
| report / reported / reports | 动作 | Output one verdict line |
| restore / restorable / restored | 动作 | Can restore the difference (`restore`) |
| difference / differences | 实体 | A difference item in `Comparability` |
| missing | 状态 | One side lacks a field/file |
| list | 实体 | The missing list |
| script | 实体 | A `machine` script |
| line / lines | 实体 | One line of a script |
| unbounded | 状态 | Exceeds the line/byte limit |
| admission | 时点 | The admission check before entering the chain (`admits`) |
| path / paths | 实体 | A relative path in the world |
| operation | 实体 | The verb of a `StoredEvent` |
| decide / decided / decides | 动作 | `acl::path_op_allowed` decides |
| acting | 限定 | The identity of the actor |
| user / users | 实体 | `user_id` (`u64`, `0` is kernel) |
| tool | 实体 | An external process (`python`/`go`/`node`/`rustc`/`java`) |
| run / runs / ran / running | 动作 | `run_in_shadow` starts one |
| execute / executes / executed | 动作 | Execute inside the shadow |
| shadow | 实体 | Shadow directory (only the difference is kept after the run) |
| merge / merged / merges | 动作 | Write the difference as fs primitives |
| monitoring | 实体 | The set of monitoring points |
| point / points | 实体 | A `seq` on the chain |
| choose / chosen / chooses | 动作 | Write the choice as a record |
| take / taken / takes | 动作 | Take a recorded value |
| choice | 实体 | A recorded choice |
| input | 实体 | The input in a record |
| fork | 实体 | A fork point |
| replay / replayed / replays | 动作 | Replay record by record from the fork point |
| first | 限定 | The earliest occurrence |
| differ / differing / differs | 动作 | Bytes differ |
| bytes | 实体 | File bytes |
| measure / measured / measures | 动作 | `trial::snapshot` samples |
| itself | 实体 | The same world |
| task | 实体 | A task registered in `tool_map` |
| register / registered / registers | 动作 | `tool_map::record` |
| validate / validated / validates | 动作 | Check that the referenced thing exists |
| checkpoint | 实体 | The artifact of `checkpoint::save` |
| exist / exists / existed / existing | 状态 | The file is present |
| protected | 限定 | The reserved path `acl/` |
| content | 实体 | File content |
| accept / accepted / accepts | 动作 | Allow into the chain |
| edit | 动作 | `fs.sed_subst` / `sed -i Nc,TEXT` line-level editing |
| evidence | 实体 | Records on the chain (read-only) |
| serve / served / serves | 动作 | Return read-only |
| brief | 限定 | One of the three views (Brief) |
| draw / drawn / draws | 动作 | Render one screen |
| interface | 实体 | The desktop/CLI projection surface |
| render / rendered / renders | 动作 | Output text |
| other | 限定 | The rest |
| keep / keeps / kept / keeping | 动作 | Keep unchanged |
| free | 状态 | The object is absent from the set |
| two | 限定 | One on each side |
| create / created / creates | 动作 | Issue a new id |
| escalate / escalated / escalates | 动作 | Escalate (issue a new id + zero the old one) |
| assign / assigned / assigns | 动作 | Write `acl/<id>` |
| fresh | 限定 | An id never used before |
| id / ids | 实体 | The `user_id` value; or an `R##`/`P##` in the requirement table |
| zero / zeroed / zeros | 动作 | Write as an empty file |
| previous | 限定 | The old id |

## Words used by the project layer (P table)

The P table talks about **artifacts and process**, so most of these words anchor in `tests/` rather than `src/`: that is their executor.
This is not treating tests as truth — tests are the only runnable evidence that "this rule still holds"; the rule itself is still the FRETish sentence in the document.

| 词 | 类 | 可观察 |
|---|---|---|
| project | 实体 | This repository (`docs/` + `src/` + `tests/` + `scripts/`) |
| kernel | 实体 | The `reassay` package (`src/`); excluding the two sidecar crates |
| active | 限定 | The active layer: root `README.md`/`ROADMAP.md` + the md files directly under `docs/` |
| document / documents / documented | 实体 | An md file under `docs/`; `tests/doc_code.rs` reads it line by line |
| four | 限定 | The only integer in the 4096-byte limit (`active_docs_stay_under_four_kilobytes`) |
| kilobytes | 实体 | 1024 bytes as the unit; 4096 = four |
| link / links | 实体 | The address in md where `]` is immediately followed by `(`; `docs_links_resolve` resolves it |
| resolvable | 状态 | `dir.join(target).exists()` |
| file / files | 实体 | A regular file in the working tree |
| cite / cites / cited | 动作 | Write `[P##]`/`[R##]`/`ADR-####` in a document |
| decision | 实体 | An ADR in `docs/adr/` |
| present | 状态 | The file exists (the assertion target of `adr_references_exist`) |
| feature / features | 实体 | One page of `docs/features/F##-*.md`; column 7 of the R table points to it |
| page / pages | 实体 | `docs/features/F##-*.md` |
| give / gives | 动作 | Write that section into the page |
| capability | 实体 | The `## 能力` section of a feature page |
| falsifiable | 限定 | The numbered items under `## 可证伪验收` |
| acceptance | 实体 | The commands and test names in that section |
| section | 实体 | A section starting with `## ` |
| verb / verbs | 实体 | The first word in `machine::surface_verbs()` |
| table / tables | 实体 | A line in md starting with a pipe; or a `ServiceTable` |
| parser | 实体 | `machine::parse` |
| agreement | 状态 | The two sets are equal: the difference set is empty |
| git | 实体 | The subcommand table of `external::classify_git` |
| subcommand | 实体 | The word after `git` |
| admit / admits / admitted / admitting | 动作 | `classify_git` accepts it (`Ok`) |
| code | 实体 | Source text in `src/` or `tests/` |
| parse | 动作 | `parse_sentence` splits into four fields |
| field / fields | 实体 | One of scope/condition/component/behavior |
| unique | 状态 | No duplicate ID in the set |
| contiguous | 状态 | `R01..Rnn` has no gaps; same for `P01..Pnn` |
| sentence | 实体 | The original FRETish sentence of a table row |
| regenerate | 动作 | `req semantics` rewrites the whole export file |
| semantics | 实体 | `semantics.md` (temporal shapes) |
| byte | 实体 | One byte of the export file; compared byte by byte |
| monitor / monitors / monitored | 实体 | One entry in `monitors()`, with the same ID as the requirement |
| pair / pairs / paired | 动作 | Pair one-to-one with `monitor.id` |
| exactly | 限定 | Quantity equals 1 |
| name | 动作 | Write a resolvable pointer such as `src/x.rs::fn` or `F##` |
| symbol | 实体 | The fn name in `src/x.rs::fn`; the source text must contain `fn name(` |
| test / tests | 实体 | A `#[test]` function in `tests/*.rs` |
| set | 实体 | One `Set`: R table + P table + vocabulary |
| mark | 动作 | Set `Status.stale` to true |
| stale | 状态 | The digest does not match the `requirement/1` record on the chain |
| state / states / stated | 动作 | Write a normative sentence in a document |
| rule | 实体 | One normative sentence = one table row |
| build / builds / built | 动作 | `cargo build` compiles the working tree |
| depend / depends / depending | 动作 | The dependency closure of `Cargo.toml` |
| network | 实体 | Outbound connections (sockets) |
| external | 限定 | Anything outside the `[dependencies]` of the `reassay` package; currently that is empty |
| client | 实体 | An HTTP client such as `reqwest`/`hyper` |
| crate | 实体 | A dependency line in `Cargo.toml` |
| fixture / fixtures | 实体 | Sample files under `fixtures/` |
| include / includes / included | 动作 | The working tree has a file with this suffix |
| c | 实体 | A translation unit with the `.c`/`.cpp`/`.h` suffix |
| translation | 实体 | A C/C++ compilation unit |
| unit | 实体 | A `.c`/`.cpp` file |

## Words used by the product layer (R21–R26)

This layer's words are about **real use** (accounts, projects, references, design, acceptance). They are held to the same measure as the two layers above: every word needs an anchor,
otherwise nobody can verify that requirement.

| 词 | 类 | 可观察 |
|---|---|---|
| root | 限定 | The first account; `acl/1` lists every action |
| account / accounts | 实体 | The `user/1` record: `id` + name + whether root |
| grant / grants / granted | 动作 | Write the protected `acl/<id>` file |
| every | 限定 | All members of the set, no exceptions |
| action / actions | 实体 | `user::Action`: write/remove/undo/exec |
| bind / binds / bound | 动作 | Write two values into the same `project/1` record |
| name / names | 实体 | Segment 1 of the `project/1` record |
| owner | 实体 | Segment 2 of the `project/1` record: `user_id` |
| workspace | 实体 | The workspace root (root of the protected tree) |
| referenced / referencing | 动作 | A link/import pointing at the target appears in the source file |
| another | 限定 | Another one different from the subject |
| add / adds / added / adding | 动作 | Append a `spec/1` record |
| shape | 实体 | The four FRETish fields: scope/condition/component/behavior |
| word / words | 实体 | A content word in the sentence other than a structural word |
| design | 实体 | A group of modules plus their specs and source decisions |
| require / requires / required | 动作 | The gate checks that the condition holds before admitting |
| source / sources | 实体 | The `source/1` record: `BUILD`/`REFER`/`REUSE` + reason |
| refer / refers / referred | 动作 | Design-time decision: write to its shape without depending directly on it |
| reuse / reuses / reused | 动作 | Landing-time decision: depend directly on the existing implementation |
| review / reviews / reviewed | 动作 | The design gate goes through the decisions one by one before admitting |
| preset | 实体 | The preset flow in Brief: design → execute → acceptance |
| verifier | 实体 | The acceptance arm that only gets the acceptance criteria and the chain |
| criterion / criteria | 实体 | One falsifiable acceptance condition |
| colour / colours | 实体 | The colour of a state: `background-color`, `border-color`, `color` in the stylesheet |
| fade / fades / faded / fading | 动作 | The value arrives through a `transition` of at least 120ms instead of jumping |
| gradually | 限定 | Over a transition, never at once |
