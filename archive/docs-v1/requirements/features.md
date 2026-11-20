# Requirement ↔ feature ↔ code ↔ test

One requirement per row, nine columns. `src/requirement.rs` parses it and checks it column by column; `tests/requirements_fret.rs` is the gate.
Changing either end without the other goes red. Semantics (temporal shape) is not written here — it is an export, see [`semantics.md`](semantics.md).

Column meanings: `组件` is only `kernel`/`interface`; `范围` is the FRETish scope word (`When` trigger point, `While` interval persistence,
`Where` under a state); `时序` is `响应` (eventually happens after the condition) or `不变式` (always holds during the condition);
`V&V` is the verification method: `监视` (a monitor that really runs against that world in `src/requirement.rs`) or `测试` (witness test).

| ID | 需求（FRETish） | 组件 | 范围 | 时序 | V&V | Feature | 代码 | 见证 |
|---|---|---|---|---|---|---|---|---|
| R01 | When a record is appended, the kernel shall keep the chain append-only and recomputable. | kernel | When | 不变式 | 监视 | F01 | src/engine.rs::verify | tests/property.rs |
| R02 | When a change is reverted, the kernel shall append a compensating instruction. | kernel | When | 响应 | 监视 | F02 | src/engine.rs::undo | tests/replay_undo_equiv.rs |
| R03 | When a request is refused, the kernel shall log a denial with an attempt and a reason. | kernel | When | 响应 | 监视 | F03 | src/engine.rs::record_denial | tests/hostile.rs |
| R04 | When a read is observed, the kernel shall log only a digest and a length. | kernel | When | 不变式 | 监视 | F04 | src/monitor.rs | tests/property.rs |
| R05 | While the chain grows, the kernel shall keep derived views out of the chain. | kernel | While | 不变式 | 监视 | F05 | src/projection.rs | tests/projection_cold_start.rs |
| R06 | When a projection is opened read-only, the kernel shall not write the world. | kernel | When | 不变式 | 监视 | F06 | src/projection.rs | tests/projection_cold_start.rs |
| R07 | When two projections are compared, the kernel shall report a restorable difference or a missing list. | kernel | When | 响应 | 测试 | F07 | src/projection.rs::compare | tests/projection_compare.rs |
| R08 | When a script line is unbounded, the kernel shall refuse it at admission. | kernel | When | 响应 | 测试 | F08 | src/machine.rs::admit_compiled | tests/hostile.rs |
| R09 | When a path operation is attempted, the kernel shall decide it by path, operation, and acting user. | kernel | When | 不变式 | 监视 | F09 | src/acl.rs::path_op_allowed | tests/permission_table.rs |
| R10 | When a tool runs, the kernel shall execute it in a shadow and merge only the difference. | kernel | When | 不变式 | 测试 | F10 | src/external/mod.rs::run_in_shadow | tests/polyglot_lang_tasks.rs |
| R11 | When monitoring points are chosen, the kernel shall take the choice as an input. | kernel | When | 不变式 | 测试 | F11 | src/checkpoint.rs | tests/roadmap_scheduled.rs |
| R12 | When a fork is taken, the kernel shall replay record by record from the chosen point. | kernel | When | 响应 | 测试 | F12 | src/engine.rs | tests/projection_cold_start.rs |
| R13 | When two worlds are compared, the kernel shall report the first differing path and bytes. | kernel | When | 响应 | 测试 | F13 | src/projection.rs | tests/projection_compare.rs |
| R14 | When a world is measured against itself, the kernel shall report no difference. | kernel | When | 响应 | 测试 | F14 | src/trial.rs | tests/property.rs |
| R15 | When a task is registered, the kernel shall validate that its checkpoint exists. | kernel | When | 不变式 | 测试 | F15 | src/tool_map.rs | tests/roadmap_scheduled.rs |
| R16 | When protected content changes, the kernel shall accept the change only through the edit path. | kernel | When | 不变式 | 监视 | F16 | src/machine.rs | tests/secret_kernel.rs |
| R17 | While evidence is served, the kernel shall not append to the chain. | kernel | While | 不变式 | 监视 | F17 | src/objects.rs | tests/secret_kernel.rs |
| R18 | When the brief view is drawn, the interface shall render the projection that the other views read. | interface | When | 响应 | 测试 | F18 | src/surface.rs | tests/workflows.rs |
| R19 | When a user is created or escalated, the kernel shall assign a fresh id and zero the previous one. | kernel | When | 响应 | 测试 | F19 | src/user.rs | tests/permission_table.rs |
| R20 | When a requirement is recorded, the kernel shall log a check with the same digest. | kernel | When | 响应 | 监视 | F20 | src/requirement.rs::r20 | tests/requirements_fret.rs |
| R21 | When the root account is registered, the kernel shall assign id one and grant every action. | kernel | When | 响应 | 测试 | F21 | src/users.rs::register_root | tests/users_project.rs |
| R22 | When a project is created, the kernel shall bind the name and the owner to the workspace. | kernel | When | 响应 | 测试 | F22 | src/project.rs::create | tests/users_project.rs |
| R23 | When a file is referenced by another file, the kernel shall report the referencing paths. | kernel | When | 响应 | 测试 | F23 | src/references.rs::index | tests/references.rs |
| R24 | When a requirement is added, the kernel shall validate its shape and its words. | kernel | When | 响应 | 测试 | F24 | src/spec.rs::add | tests/brief_spec.rs |
| R25 | When a design is reviewed, the kernel shall require a build, refer, or reuse decision for every requirement. | kernel | When | 不变式 | 测试 | F25 | src/spec.rs::design_gate | tests/brief_spec.rs |
| R26 | When a design is executed, the kernel shall require a build or reuse decision for every requirement. | kernel | When | 不变式 | 测试 | F26 | src/spec.rs::landing_gate | tests/brief_spec.rs |
| R27 | When a preset runs, the interface shall give the verifier only the acceptance criteria and the chain. | interface | When | 响应 | 测试 | F27 | src/brief.rs::run | tests/brief_spec.rs |
| R28 | When the root account grants an action, the kernel shall write the table and log the grant. | kernel | When | 响应 | 测试 | F28 | src/users.rs::set_rights | tests/users_project.rs |
| R29 | When a colour changes, the interface shall fade it gradually. | interface | When | 响应 | 测试 | F29 | desktop/src/styles.css | tests/ui_motion.rs |
| R30 | When a path is written after a revert, the kernel shall keep the path in the world. | kernel | When | 响应 | 测试 | F30 | src/fs_workspace.rs::write_bytes | tests/workflows.rs |
| R31 | When an edit is reverted, the kernel shall restore the lines the edit changed. | kernel | When | 响应 | 测试 | F31 | src/instruction.rs::restore_bytes | tests/workflows.rs |
