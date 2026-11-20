# 语义（导出物）

**不要手改。** 这份文件由 `src/requirement.rs::render_semantics` 生成：

```text
cargo run --quiet -- req semantics > docs/requirements/semantics.md
```

`tests/requirements_fret.rs` 逐字节比对——改了句式不重新导出，门就是红的。

记号：`G` 全时（always）、`F` 将来某时（eventually）、`H` 过去全时（always in the past）、
`→` 蕴含。尖括号里是需求原句的短语，不是原子命题：每个词的可观察落点见
[`vocabulary.md`](vocabulary.md)，`监视` 的执行体是 `src/requirement.rs` 里的同名函数。

## R01 · 不变式 · 监视

- 句式：When a record is appended, the kernel shall keep the chain append-only and recomputable.
- 组件：kernel · 范围：When
- 谓词：record（事件：A line of `events.jsonl`: `kind` + `payload` + `hash`）；append（动作：A new line at the chain tail, `seq` +1, `prev_hash` linked to the old tip）；keep（动作：Keep unchanged）；chain（状态：`seq` contiguous, `prev_hash` linked, content re-hashed）；append-only（状态：The bytes of existing rows do not change (prefix hash unchanged)）；recomputable（状态：`verify` replays the world and matches the snapshot byte for byte）
- 未来时：`G (「a record is appended」→ 「keep the chain append-only and recomputable」)`
- 过去时：`H (「a record is appended」→ 「keep the chain append-only and recomputable」)`
- 执行：src/requirement.rs::r01

## R02 · 响应 · 监视

- 句式：When a change is reverted, the kernel shall append a compensating instruction.
- 组件：kernel · 范围：When
- 谓词：change（实体：A write already on the chain (`StoredEvent`)）；revert（动作：Execute again through the inverse (`undo`)）；append（动作：A new line at the chain tail, `seq` +1, `prev_hash` linked to the old tip）；compensate（动作：Append an inverse record without rewriting history）；instruction（事件：A record with `kind=instruction` (forward/inverse pair + actor)）
- 未来时：`G (「a change is reverted」→ F 「append a compensating instruction」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：src/requirement.rs::r02

## R03 · 响应 · 监视

- 句式：When a request is refused, the kernel shall log a denial with an attempt and a reason.
- 组件：kernel · 范围：When
- 谓词：request（实体：An instruction waiting to be executed）；refuse（动作：The gate rejects before entering the chain (`deny`)）；log（动作：Append a record to the chain）；denial（事件：A record with `kind=denial`）；attempt（动作：Initiate an operation; segment 1 of the denial payload records the rejected path）；reason（字段：Segment 2 of the denial payload (the refusal reason)）
- 未来时：`G (「a request is refused」→ F 「log a denial with an attempt and a reason」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：src/requirement.rs::r03

## R04 · 不变式 · 监视

- 句式：When a read is observed, the kernel shall log only a digest and a length.
- 组件：kernel · 范围：When
- 谓词：read（事件：The `event/read/1` record）；observe（动作：Read the world once, recording only a digest）；log（动作：Append a record to the chain）；only（限定：The shape has no other field/branch）；digest（字段：Segment 1 of the read payload: 16 hex characters）；length（字段：Segment 2 of the read payload: byte count）
- 未来时：`G (「a read is observed」→ 「log only a digest and a length」)`
- 过去时：`H (「a read is observed」→ 「log only a digest and a length」)`
- 执行：src/requirement.rs::r04

## R05 · 不变式 · 监视

- 句式：While the chain grows, the kernel shall keep derived views out of the chain.
- 组件：kernel · 范围：While
- 谓词：chain（状态：`seq` contiguous, `prev_hash` linked, content re-hashed）；grow（动作：`seq` increases monotonically）；keep（动作：Keep unchanged）；derive（动作：`Projection::fold` derives it from the chain）；view（实体：A projection (three views), not on the chain）；out（限定：Not inside that set）
- 未来时：`G (「the chain grows」→ 「keep derived views out of the chain」)`
- 过去时：`H (「the chain grows」→ 「keep derived views out of the chain」)`
- 执行：src/requirement.rs::r05

## R06 · 不变式 · 监视

- 句式：When a projection is opened read-only, the kernel shall not write the world.
- 组件：kernel · 范围：When
- 谓词：projection（实体：`Projection` (a read-only view of the chain)）；open（动作：Open a projection (read-only)）；read-only（状态：The world is not written while open）；write（动作：World bytes change）；world（实体：A set of `(relative path, bytes)`）
- 未来时：`G (「a projection is opened read-only」→ ¬「write the world」)`
- 过去时：`H (「a projection is opened read-only」→ ¬「write the world」)`
- 执行：src/requirement.rs::r06

## R07 · 响应 · 测试

- 句式：When two projections are compared, the kernel shall report a restorable difference or a missing list.
- 组件：kernel · 范围：When
- 谓词：projection（实体：`Projection` (a read-only view of the chain)）；compare（动作：Compare two worlds (`compare` / `trial`)）；report（动作：Output one verdict line）；restore（动作：Can restore the difference (`restore`)）；difference（实体：A difference item in `Comparability`）；missing（状态：One side lacks a field/file）；list（实体：The missing list）
- 未来时：`G (「two projections are compared」→ F 「report a restorable difference or a missing list」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/projection_compare.rs

## R08 · 响应 · 测试

- 句式：When a script line is unbounded, the kernel shall refuse it at admission.
- 组件：kernel · 范围：When
- 谓词：script（实体：A `machine` script）；line（实体：One line of a script）；unbounded（状态：Exceeds the line/byte limit）；refuse（动作：The gate rejects before entering the chain (`deny`)）；admission（时点：The admission check before entering the chain (`admits`)）
- 未来时：`G (「a script line is unbounded」→ F 「refuse it at admission」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/hostile.rs

## R09 · 不变式 · 监视

- 句式：When a path operation is attempted, the kernel shall decide it by path, operation, and acting user.
- 组件：kernel · 范围：When
- 谓词：path（实体：A relative path in the world）；operation（实体：The verb of a `StoredEvent`）；attempt（动作：Initiate an operation; segment 1 of the denial payload records the rejected path）；decide（动作：`acl::path_op_allowed` decides）；acting（限定：The identity of the actor）；user（实体：`user_id` (`u64`, `0` is kernel)）
- 未来时：`G (「a path operation is attempted」→ 「decide it by path, operation, and acting user」)`
- 过去时：`H (「a path operation is attempted」→ 「decide it by path, operation, and acting user」)`
- 执行：src/requirement.rs::r09

## R10 · 不变式 · 测试

- 句式：When a tool runs, the kernel shall execute it in a shadow and merge only the difference.
- 组件：kernel · 范围：When
- 谓词：tool（实体：An external process (`python`/`go`/`node`/`rustc`/`java`)）；run（动作：`run_in_shadow` starts one）；execute（动作：Execute inside the shadow）；shadow（实体：Shadow directory (only the difference is kept after the run)）；merge（动作：Write the difference as fs primitives）；only（限定：The shape has no other field/branch）；difference（实体：A difference item in `Comparability`）
- 未来时：`G (「a tool runs」→ 「execute it in a shadow and merge only the difference」)`
- 过去时：`H (「a tool runs」→ 「execute it in a shadow and merge only the difference」)`
- 执行：tests/polyglot_lang_tasks.rs

## R11 · 不变式 · 测试

- 句式：When monitoring points are chosen, the kernel shall take the choice as an input.
- 组件：kernel · 范围：When
- 谓词：monitoring（实体：The set of monitoring points）；point（实体：A `seq` on the chain）；choose（动作：Write the choice as a record）；take（动作：Take a recorded value）；choice（实体：A recorded choice）；input（实体：The input in a record）
- 未来时：`G (「monitoring points are chosen」→ 「take the choice as an input」)`
- 过去时：`H (「monitoring points are chosen」→ 「take the choice as an input」)`
- 执行：tests/roadmap_scheduled.rs

## R12 · 响应 · 测试

- 句式：When a fork is taken, the kernel shall replay record by record from the chosen point.
- 组件：kernel · 范围：When
- 谓词：fork（实体：A fork point）；take（动作：Take a recorded value）；replay（动作：Replay record by record from the fork point）；record（事件：A line of `events.jsonl`: `kind` + `payload` + `hash`）；choose（动作：Write the choice as a record）；point（实体：A `seq` on the chain）
- 未来时：`G (「a fork is taken」→ F 「replay record by record from the chosen point」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/projection_cold_start.rs

## R13 · 响应 · 测试

- 句式：When two worlds are compared, the kernel shall report the first differing path and bytes.
- 组件：kernel · 范围：When
- 谓词：world（实体：A set of `(relative path, bytes)`）；compare（动作：Compare two worlds (`compare` / `trial`)）；report（动作：Output one verdict line）；first（限定：The earliest occurrence）；differ（动作：Bytes differ）；path（实体：A relative path in the world）；bytes（实体：File bytes）
- 未来时：`G (「two worlds are compared」→ F 「report the first differing path and bytes」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/projection_compare.rs

## R14 · 响应 · 测试

- 句式：When a world is measured against itself, the kernel shall report no difference.
- 组件：kernel · 范围：When
- 谓词：world（实体：A set of `(relative path, bytes)`）；measure（动作：`trial::snapshot` samples）；itself（实体：The same world）；report（动作：Output one verdict line）；difference（实体：A difference item in `Comparability`）
- 未来时：`G (「a world is measured against itself」→ F 「report no difference」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/property.rs

## R15 · 不变式 · 测试

- 句式：When a task is registered, the kernel shall validate that its checkpoint exists.
- 组件：kernel · 范围：When
- 谓词：task（实体：A task registered in `tool_map`）；register（动作：`tool_map::record`）；validate（动作：Check that the referenced thing exists）；checkpoint（实体：The artifact of `checkpoint::save`）；exist（状态：The file is present）
- 未来时：`G (「a task is registered」→ 「validate that its checkpoint exists」)`
- 过去时：`H (「a task is registered」→ 「validate that its checkpoint exists」)`
- 执行：tests/roadmap_scheduled.rs

## R16 · 不变式 · 监视

- 句式：When protected content changes, the kernel shall accept the change only through the edit path.
- 组件：kernel · 范围：When
- 谓词：protected（限定：The reserved path `acl/`）；content（实体：File content）；change（实体：A write already on the chain (`StoredEvent`)）；accept（动作：Allow into the chain）；only（限定：The shape has no other field/branch）；edit（动作：`fs.sed_subst` / `sed -i Nc,TEXT` line-level editing）；path（实体：A relative path in the world）
- 未来时：`G (「protected content changes」→ 「accept the change only through the edit path」)`
- 过去时：`H (「protected content changes」→ 「accept the change only through the edit path」)`
- 执行：src/requirement.rs::r16

## R17 · 不变式 · 监视

- 句式：While evidence is served, the kernel shall not append to the chain.
- 组件：kernel · 范围：While
- 谓词：evidence（实体：Records on the chain (read-only)）；serve（动作：Return read-only）；append（动作：A new line at the chain tail, `seq` +1, `prev_hash` linked to the old tip）；chain（状态：`seq` contiguous, `prev_hash` linked, content re-hashed）
- 未来时：`G (「evidence is served」→ ¬「append to the chain」)`
- 过去时：`H (「evidence is served」→ ¬「append to the chain」)`
- 执行：src/requirement.rs::r17

## R18 · 响应 · 测试

- 句式：When the brief view is drawn, the interface shall render the projection that the other views read.
- 组件：interface · 范围：When
- 谓词：brief（限定：One of the three views (Brief)）；view（实体：A projection (three views), not on the chain）；draw（动作：Render one screen）；render（动作：Output text）；projection（实体：`Projection` (a read-only view of the chain)）；other（限定：The rest）；read（事件：The `event/read/1` record）
- 未来时：`G (「the brief view is drawn」→ F 「render the projection that the other views read」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/workflows.rs

## R19 · 响应 · 测试

- 句式：When a user is created or escalated, the kernel shall assign a fresh id and zero the previous one.
- 组件：kernel · 范围：When
- 谓词：user（实体：`user_id` (`u64`, `0` is kernel)）；create（动作：Issue a new id）；escalate（动作：Escalate (issue a new id + zero the old one)）；assign（动作：Write `acl/<id>`）；fresh（限定：An id never used before）；id（实体：The `user_id` value; or an `R##`/`P##` in the requirement table）；zero（动作：Write as an empty file）；previous（限定：The old id）
- 未来时：`G (「a user is created or escalated」→ F 「assign a fresh id and zero the previous one」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/permission_table.rs

## R20 · 响应 · 监视

- 句式：When a requirement is recorded, the kernel shall log a check with the same digest.
- 组件：kernel · 范围：When
- 谓词：requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；record（事件：A line of `events.jsonl`: `kind` + `payload` + `hash`）；log（动作：Append a record to the chain）；check（实体：The `requirement-check/1` record: per-row results of one check）；digest（字段：Segment 1 of the read payload: 16 hex characters）
- 未来时：`G (「a requirement is recorded」→ F 「log a check with the same digest」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：src/requirement.rs::r20

## R21 · 响应 · 测试

- 句式：When the root account is registered, the kernel shall assign id one and grant every action.
- 组件：kernel · 范围：When
- 谓词：root（限定：The first account; `acl/1` lists every action）；account（实体：The `user/1` record: `id` + name + whether root）；register（动作：`tool_map::record`）；assign（动作：Write `acl/<id>`）；id（实体：The `user_id` value; or an `R##`/`P##` in the requirement table）；grant（动作：Write the protected `acl/<id>` file）；every（限定：All members of the set, no exceptions）；action（实体：`user::Action`: write/remove/undo/exec）
- 未来时：`G (「the root account is registered」→ F 「assign id one and grant every action」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/users_project.rs

## R22 · 响应 · 测试

- 句式：When a project is created, the kernel shall bind the name and the owner to the workspace.
- 组件：kernel · 范围：When
- 谓词：project（实体：This repository (`docs/` + `src/` + `tests/` + `scripts/`)）；create（动作：Issue a new id）；bind（动作：Write two values into the same `project/1` record）；name（动作：Write a resolvable pointer such as `src/x.rs::fn` or `F##`）；owner（实体：Segment 2 of the `project/1` record: `user_id`）；workspace（实体：The workspace root (root of the protected tree)）
- 未来时：`G (「a project is created」→ F 「bind the name and the owner to the workspace」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/users_project.rs

## R23 · 响应 · 测试

- 句式：When a file is referenced by another file, the kernel shall report the referencing paths.
- 组件：kernel · 范围：When
- 谓词：file（实体：A regular file in the working tree）；referenced（动作：A link/import pointing at the target appears in the source file）；another（限定：Another one different from the subject）；report（动作：Output one verdict line）；path（实体：A relative path in the world）
- 未来时：`G (「a file is referenced by another file」→ F 「report the referencing paths」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/references.rs

## R24 · 响应 · 测试

- 句式：When a requirement is added, the kernel shall validate its shape and its words.
- 组件：kernel · 范围：When
- 谓词：requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；add（动作：Append a `spec/1` record）；validate（动作：Check that the referenced thing exists）；shape（实体：The four FRETish fields: scope/condition/component/behavior）；word（实体：A content word in the sentence other than a structural word）
- 未来时：`G (「a requirement is added」→ F 「validate its shape and its words」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/brief_spec.rs

## R25 · 不变式 · 测试

- 句式：When a design is reviewed, the kernel shall require a build, refer, or reuse decision for every requirement.
- 组件：kernel · 范围：When
- 谓词：design（实体：A group of modules plus their specs and source decisions）；review（动作：The design gate goes through the decisions one by one before admitting）；require（动作：The gate checks that the condition holds before admitting）；build（动作：`cargo build` compiles the working tree）；refer（动作：Design-time decision: write to its shape without depending directly on it）；reuse（动作：Landing-time decision: depend directly on the existing implementation）；decision（实体：An ADR in `docs/adr/`）；every（限定：All members of the set, no exceptions）；requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）
- 未来时：`G (「a design is reviewed」→ 「require a build, refer, or reuse decision for every requirement」)`
- 过去时：`H (「a design is reviewed」→ 「require a build, refer, or reuse decision for every requirement」)`
- 执行：tests/brief_spec.rs

## R26 · 不变式 · 测试

- 句式：When a design is executed, the kernel shall require a build or reuse decision for every requirement.
- 组件：kernel · 范围：When
- 谓词：design（实体：A group of modules plus their specs and source decisions）；execute（动作：Execute inside the shadow）；require（动作：The gate checks that the condition holds before admitting）；build（动作：`cargo build` compiles the working tree）；reuse（动作：Landing-time decision: depend directly on the existing implementation）；decision（实体：An ADR in `docs/adr/`）；every（限定：All members of the set, no exceptions）；requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）
- 未来时：`G (「a design is executed」→ 「require a build or reuse decision for every requirement」)`
- 过去时：`H (「a design is executed」→ 「require a build or reuse decision for every requirement」)`
- 执行：tests/brief_spec.rs

## R27 · 响应 · 测试

- 句式：When a preset runs, the interface shall give the verifier only the acceptance criteria and the chain.
- 组件：interface · 范围：When
- 谓词：preset（实体：The preset flow in Brief: design → execute → acceptance）；run（动作：`run_in_shadow` starts one）；give（动作：Write that section into the page）；verifier（实体：The acceptance arm that only gets the acceptance criteria and the chain）；only（限定：The shape has no other field/branch）；acceptance（实体：The commands and test names in that section）；criterion（实体：One falsifiable acceptance condition）；chain（状态：`seq` contiguous, `prev_hash` linked, content re-hashed）
- 未来时：`G (「a preset runs」→ F 「give the verifier only the acceptance criteria and the chain」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/brief_spec.rs

## R28 · 响应 · 测试

- 句式：When the root account grants an action, the kernel shall write the table and log the grant.
- 组件：kernel · 范围：When
- 谓词：root（限定：The first account; `acl/1` lists every action）；account（实体：The `user/1` record: `id` + name + whether root）；grant（动作：Write the protected `acl/<id>` file）；action（实体：`user::Action`: write/remove/undo/exec）；write（动作：World bytes change）；table（实体：A line in md starting with a pipe; or a `ServiceTable`）；log（动作：Append a record to the chain）
- 未来时：`G (「the root account grants an action」→ F 「write the table and log the grant」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/users_project.rs

## R29 · 响应 · 测试

- 句式：When a colour changes, the interface shall fade it gradually.
- 组件：interface · 范围：When
- 谓词：colour（实体：The colour of a state: `background-color`, `border-color`, `color` in the stylesheet）；change（实体：A write already on the chain (`StoredEvent`)）；fade（动作：The value arrives through a `transition` of at least 120ms instead of jumping）；gradually（限定：Over a transition, never at once）
- 未来时：`G (「a colour changes」→ F 「fade it gradually」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/ui_motion.rs

## R30 · 响应 · 测试

- 句式：When a path is written after a revert, the kernel shall keep the path in the world.
- 组件：kernel · 范围：When
- 谓词：path（实体：A relative path in the world）；write（动作：World bytes change）；revert（动作：Execute again through the inverse (`undo`)）；keep（动作：Keep unchanged）；world（实体：A set of `(relative path, bytes)`）
- 未来时：`G (「a path is written after a revert」→ F 「keep the path in the world」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/workflows.rs

## R31 · 响应 · 测试

- 句式：When an edit is reverted, the kernel shall restore the lines the edit changed.
- 组件：kernel · 范围：When
- 谓词：edit（动作：`fs.sed_subst` / `sed -i Nc,TEXT` line-level editing）；revert（动作：Execute again through the inverse (`undo`)）；restore（动作：Can restore the difference (`restore`)）；line（实体：One line of a script）；change（实体：A write already on the chain (`StoredEvent`)）
- 未来时：`G (「an edit is reverted」→ F 「restore the lines the edit changed」)`
- 过去时：—（响应式没有纯过去时等价式）
- 执行：tests/workflows.rs

## 项目层（P 表）

## P01 · 不变式 · 测试

- 句式：When an active document is written, the project shall keep it under four kilobytes.
- 组件：project · 范围：When
- 谓词：active（限定：The active layer: root `README.md`/`ROADMAP.md` + the md files directly under `docs/`）；document（实体：An md file under `docs/`; `tests/doc_code.rs` reads it line by line）；write（动作：World bytes change）；keep（动作：Keep unchanged）；four（限定：The only integer in the 4096-byte limit (`active_docs_stay_under_four_kilobytes`)）；kilobytes（实体：1024 bytes as the unit; 4096 = four）
- 未来时：`G (「an active document is written」→ 「keep it under four kilobytes」)`
- 过去时：`H (「an active document is written」→ 「keep it under four kilobytes」)`
- 执行：tests/doc_code.rs

## P02 · 不变式 · 测试

- 句式：When a document links to a file, the project shall keep the link resolvable.
- 组件：project · 范围：When
- 谓词：document（实体：An md file under `docs/`; `tests/doc_code.rs` reads it line by line）；link（实体：The address in md where `]` is immediately followed by `(`; `docs_links_resolve` resolves it）；file（实体：A regular file in the working tree）；keep（动作：Keep unchanged）；resolvable（状态：`dir.join(target).exists()`）
- 未来时：`G (「a document links to a file」→ 「keep the link resolvable」)`
- 过去时：`H (「a document links to a file」→ 「keep the link resolvable」)`
- 执行：tests/doc_code.rs

## P03 · 不变式 · 测试

- 句式：When a document cites a decision, the project shall keep the cited decision present.
- 组件：project · 范围：When
- 谓词：document（实体：An md file under `docs/`; `tests/doc_code.rs` reads it line by line）；cite（动作：Write `[P##]`/`[R##]`/`ADR-####` in a document）；decision（实体：An ADR in `docs/adr/`）；keep（动作：Keep unchanged）；present（状态：The file exists (the assertion target of `adr_references_exist`)）
- 未来时：`G (「a document cites a decision」→ 「keep the cited decision present」)`
- 过去时：`H (「a document cites a decision」→ 「keep the cited decision present」)`
- 执行：tests/doc_code.rs

## P04 · 不变式 · 测试

- 句式：When a feature page is written, the project shall give it a capability section and a falsifiable acceptance section.
- 组件：project · 范围：When
- 谓词：feature（实体：One page of `docs/features/F##-*.md`; column 7 of the R table points to it）；page（实体：`docs/features/F##-*.md`）；write（动作：World bytes change）；give（动作：Write that section into the page）；capability（实体：The `## 能力` section of a feature page）；section（实体：A section starting with `## `）；falsifiable（限定：The numbered items under `## 可证伪验收`）；acceptance（实体：The commands and test names in that section）
- 未来时：`G (「a feature page is written」→ 「give it a capability section and a falsifiable acceptance section」)`
- 过去时：`H (「a feature page is written」→ 「give it a capability section and a falsifiable acceptance section」)`
- 执行：tests/doc_code.rs

## P05 · 不变式 · 测试

- 句式：When a script verb is documented, the project shall keep the parser and the verb table in agreement.
- 组件：project · 范围：When
- 谓词：script（实体：A `machine` script）；verb（实体：The first word in `machine::surface_verbs()`）；document（实体：An md file under `docs/`; `tests/doc_code.rs` reads it line by line）；keep（动作：Keep unchanged）；parser（实体：`machine::parse`）；table（实体：A line in md starting with a pipe; or a `ServiceTable`）；agreement（状态：The two sets are equal: the difference set is empty）
- 未来时：`G (「a script verb is documented」→ 「keep the parser and the verb table in agreement」)`
- 过去时：`H (「a script verb is documented」→ 「keep the parser and the verb table in agreement」)`
- 执行：tests/doc_code.rs

## P06 · 不变式 · 测试

- 句式：When a git subcommand is documented, the project shall keep the admitting code in agreement.
- 组件：project · 范围：When
- 谓词：git（实体：The subcommand table of `external::classify_git`）；subcommand（实体：The word after `git`）；document（实体：An md file under `docs/`; `tests/doc_code.rs` reads it line by line）；keep（动作：Keep unchanged）；admit（动作：`classify_git` accepts it (`Ok`)）；code（实体：Source text in `src/` or `tests/`）；agreement（状态：The two sets are equal: the difference set is empty）
- 未来时：`G (「a git subcommand is documented」→ 「keep the admitting code in agreement」)`
- 过去时：`H (「a git subcommand is documented」→ 「keep the admitting code in agreement」)`
- 执行：tests/doc_code.rs

## P07 · 不变式 · 测试

- 句式：When a requirement is written, the project shall parse it into four fields.
- 组件：project · 范围：When
- 谓词：requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；write（动作：World bytes change）；parse（动作：`parse_sentence` splits into four fields）；four（限定：The only integer in the 4096-byte limit (`active_docs_stay_under_four_kilobytes`)）；field（实体：One of scope/condition/component/behavior）
- 未来时：`G (「a requirement is written」→ 「parse it into four fields」)`
- 过去时：`H (「a requirement is written」→ 「parse it into four fields」)`
- 执行：tests/requirements_fret.rs

## P08 · 不变式 · 测试

- 句式：When requirement ids are assigned, the project shall keep the ids unique and contiguous.
- 组件：project · 范围：When
- 谓词：requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；id（实体：The `user_id` value; or an `R##`/`P##` in the requirement table）；assign（动作：Write `acl/<id>`）；keep（动作：Keep unchanged）；unique（状态：No duplicate ID in the set）；contiguous（状态：`R01..Rnn` has no gaps; same for `P01..Pnn`）
- 未来时：`G (「requirement ids are assigned」→ 「keep the ids unique and contiguous」)`
- 过去时：`H (「requirement ids are assigned」→ 「keep the ids unique and contiguous」)`
- 执行：tests/requirements_fret.rs

## P09 · 不变式 · 测试

- 句式：When a requirement sentence changes, the project shall regenerate the semantics file byte by byte.
- 组件：project · 范围：When
- 谓词：requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；sentence（实体：The original FRETish sentence of a table row）；change（实体：A write already on the chain (`StoredEvent`)）；regenerate（动作：`req semantics` rewrites the whole export file）；semantics（实体：`semantics.md` (temporal shapes)）；file（实体：A regular file in the working tree）；byte（实体：One byte of the export file; compared byte by byte）
- 未来时：`G (「a requirement sentence changes」→ 「regenerate the semantics file byte by byte」)`
- 过去时：`H (「a requirement sentence changes」→ 「regenerate the semantics file byte by byte」)`
- 执行：tests/requirements_fret.rs

## P10 · 不变式 · 测试

- 句式：When a requirement is monitored, the project shall pair it with exactly one monitor.
- 组件：project · 范围：When
- 谓词：requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；monitor（实体：One entry in `monitors()`, with the same ID as the requirement）；pair（动作：Pair one-to-one with `monitor.id`）；exactly（限定：Quantity equals 1）
- 未来时：`G (「a requirement is monitored」→ 「pair it with exactly one monitor」)`
- 过去时：`H (「a requirement is monitored」→ 「pair it with exactly one monitor」)`
- 执行：tests/requirements_fret.rs

## P11 · 不变式 · 测试

- 句式：When a requirement is written, the project shall name an existing feature page, a code symbol, and a test.
- 组件：project · 范围：When
- 谓词：requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；write（动作：World bytes change）；name（动作：Write a resolvable pointer such as `src/x.rs::fn` or `F##`）；exist（状态：The file is present）；feature（实体：One page of `docs/features/F##-*.md`; column 7 of the R table points to it）；page（实体：`docs/features/F##-*.md`）；code（实体：Source text in `src/` or `tests/`）；symbol（实体：The fn name in `src/x.rs::fn`; the source text must contain `fn name(`）；test（实体：A `#[test]` function in `tests/*.rs`）
- 未来时：`G (「a requirement is written」→ 「name an existing feature page, a code symbol, and a test」)`
- 过去时：`H (「a requirement is written」→ 「name an existing feature page, a code symbol, and a test」)`
- 执行：tests/requirements_fret.rs

## P12 · 不变式 · 测试

- 句式：When a requirement set changes, the project shall mark the recorded check stale.
- 组件：project · 范围：When
- 谓词：requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；set（实体：One `Set`: R table + P table + vocabulary）；change（实体：A write already on the chain (`StoredEvent`)）；mark（动作：Set `Status.stale` to true）；record（事件：A line of `events.jsonl`: `kind` + `payload` + `hash`）；check（实体：The `requirement-check/1` record: per-row results of one check）；stale（状态：The digest does not match the `requirement/1` record on the chain）
- 未来时：`G (「a requirement set changes」→ 「mark the recorded check stale」)`
- 过去时：`H (「a requirement set changes」→ 「mark the recorded check stale」)`
- 执行：tests/requirements_fret.rs

## P13 · 不变式 · 测试

- 句式：When an active document states a rule, the project shall cite a requirement id.
- 组件：project · 范围：When
- 谓词：active（限定：The active layer: root `README.md`/`ROADMAP.md` + the md files directly under `docs/`）；document（实体：An md file under `docs/`; `tests/doc_code.rs` reads it line by line）；state（动作：Write a normative sentence in a document）；rule（实体：One normative sentence = one table row）；cite（动作：Write `[P##]`/`[R##]`/`ADR-####` in a document）；requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；id（实体：The `user_id` value; or an `R##`/`P##` in the requirement table）
- 未来时：`G (「an active document states a rule」→ 「cite a requirement id」)`
- 过去时：`H (「an active document states a rule」→ 「cite a requirement id」)`
- 执行：tests/doc_code.rs

## P14 · 不变式 · 测试

- 句式：While the kernel builds, the kernel shall depend on no external crate.
- 组件：kernel · 范围：While
- 谓词：kernel（实体：The `reassay` package (`src/`); excluding the two sidecar crates）；build（动作：`cargo build` compiles the working tree）；depend（动作：The dependency closure of `Cargo.toml`）；external（限定：Anything outside the `[dependencies]` of the `reassay` package; currently that is empty）；crate（实体：A dependency line in `Cargo.toml`）
- 未来时：`G (「the kernel builds」→ 「depend on no external crate」)`
- 过去时：`H (「the kernel builds」→ 「depend on no external crate」)`
- 执行：tests/scope.rs

## P15 · 不变式 · 测试

- 句式：While fixtures are kept, the project shall not include a C or C++ translation unit.
- 组件：project · 范围：While
- 谓词：fixture（实体：Sample files under `fixtures/`）；keep（动作：Keep unchanged）；include（动作：The working tree has a file with this suffix）；c（实体：A translation unit with the `.c`/`.cpp`/`.h` suffix）；translation（实体：A C/C++ compilation unit）；unit（实体：A `.c`/`.cpp` file）
- 未来时：`G (「fixtures are kept」→ ¬「include a C or C++ translation unit」)`
- 过去时：`H (「fixtures are kept」→ ¬「include a C or C++ translation unit」)`
- 执行：tests/scope.rs

## P16 · 不变式 · 测试

- 句式：When a feature page is written, the project shall cite its requirement id.
- 组件：project · 范围：When
- 谓词：feature（实体：One page of `docs/features/F##-*.md`; column 7 of the R table points to it）；page（实体：`docs/features/F##-*.md`）；write（动作：World bytes change）；cite（动作：Write `[P##]`/`[R##]`/`ADR-####` in a document）；requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；id（实体：The `user_id` value; or an `R##`/`P##` in the requirement table）
- 未来时：`G (「a feature page is written」→ 「cite its requirement id」)`
- 过去时：`H (「a feature page is written」→ 「cite its requirement id」)`
- 执行：tests/doc_code.rs

## P17 · 不变式 · 测试

- 句式：When a project requirement is written, the project shall name a test that exists.
- 组件：project · 范围：When
- 谓词：project（实体：This repository (`docs/` + `src/` + `tests/` + `scripts/`)）；requirement（实体：A row in the requirement table, and the `requirement/1` record on the chain）；write（动作：World bytes change）；name（动作：Write a resolvable pointer such as `src/x.rs::fn` or `F##`）；test（实体：A `#[test]` function in `tests/*.rs`）；exist（状态：The file is present）
- 未来时：`G (「a project requirement is written」→ 「name a test that exists」)`
- 过去时：`H (「a project requirement is written」→ 「name a test that exists」)`
- 执行：tests/doc_code.rs
