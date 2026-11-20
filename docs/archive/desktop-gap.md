# Desktop Usage Gaps (Relative to views / Preferences / Kernel)

Historical snapshot (updated 2026-11-16). Not current truth — current: [ROADMAP](../../ROADMAP.md), [views](../views.md), [open-questions](../detail/open-questions.md).

**An inventory, not a schedule; no pre-empting decisions on D1/F15/A/B.**  
Cross-reference: [`views.md`](../views.md), [`ui-user-preferences.md`](../detail/ui-user-preferences.md), [`ui-modern-web.md`](../detail/ui-modern-web.md); implementation: [`../desktop/src/main.ts`](../../desktop/src/main.ts), [`../desktop/src-tauri/src/lib.rs`](../../src/lib.rs).

**In one sentence**: R1/R2 are usable; **R3 is wired at the command level** (`plan_script`/`port_graph_json`), though the 2026-11-19 UI v2 no longer feeds a script to Brief. The long-term gaps remain Edit line anchoring, Brief real-edit writing to disk (D1), blocking/retry, and A/B.

## Immediate Usage Scenarios (do first, acceptance-ready)

The minimal loop for "getting work done from the desktop today", **without** waiting for D1/anchoring/A/B:

| # | Scenario | User action | Completion criterion |
|---|---|---|---|
| R1 | Workspace read/write and script runs | Open / Init → edit path → Save (Edit); Run / Verify from Brief's run card (2026-11-19 UI v2) | Basically usable |
| R2 | Assay projection and two-arm comparison | Projection / Compare / Trial | Basically usable |
| R3 | **View a script's port graph** | Edit writes script → Plan (button removed 2026-11-19); Brief refreshes | **Wired at command level**: `plan_script` includes `render_port_graph`; `brief_snapshot(script)`/`port_graph_json`; Brief draws PortGraph edges. The 2026-11-19 UI v2 calls `brief_snapshot` with `script: null`, so no live script → preview path from the UI |
| R4 | CAS / tool-map / permission_id exposure | Just wire it | **Wired**: Assay `objects_grep` / `tool_map_list`; rights via the permission card (the 2026-11-16 `permission_id`/`confidential` inputs were removed by the 2026-11-19 UI v2; [roadmap-history](../detail/roadmap-history.md)) |

**Not included in the near term**: drag-to-edit graph write chain, advance/retry, logical-line annotations, full `can(op,V)` UI.

## Long-Term Development Gaps (later, or undecided)

| # | Gap | What it blocks |
|---|---|---|
| L1 | Edit logical-line anchoring + batch injection into the chain | views §3 "all records"; no line-level coordinates |
| L2 | Brief real build: drag modules / define ports / conditional edges and persist | **D1** whether advance writes to disk is undecided ([D1](../detail/open-questions.md)) |
| L3 | Real blocking/retry model in the running state | Blocking semantics + whether to write to the chain undecided ([open-questions](../detail/open-questions.md); no separate entry) |
| L4 | shadcn source blocks / systematic preference polish | No undecided mechanism; large volume |
| L5 | F15 / A/B / seam implementation acceptance | Policy frozen or wire not closed ([G](../detail/open-questions.md); A/B frozen in [ROADMAP](../../ROADMAP.md)) |

## 0. Scale

| Level | Meaning |
|---|---|
| **Usable** | Desktop is already wired to the kernel; an ordinary person can complete the action |
| **Semi-usable** | Has UI/commands, but lacks key shape relative to views or is a fake implementation |
| **Missing** | Required by views/preferences but absent on desktop, or only a disabled placeholder |
| **Blocked on undecided** | Mechanism undecided (open-questions); doing it would pre-empt the decision |

---

## 1. Edit (immersive production)

| Requirement (views) | Level | Evidence |
|---|---|---|
| Open / initialize workspace | **Usable** | `workspace_open`/`workspace_init`; top bar Open/Init |
| List paths, read, write (into chain), delete, undo tip | **Usable** | `list_paths`/`read_path`/`write_path`/`remove_path`/`undo_seq` |
| Run scripts + caps checkboxes | **Semi-usable** | `preset_run` from Brief's run card; the 2026-11-16 caps checkboxes and **permission_id** input were removed by the 2026-11-19 UI v2 (rights are edited in the permission card; [roadmap-history](../detail/roadmap-history.md)) |
| Linear plan preview | **Missing** | `plan_script` remains in the shell, but the 2026-11-19 UI v2 removed the Plan button; Brief reads `brief_snapshot` |
| verify | **Usable** | `verify_workspace` |
| Marginalia two-column | **Semi-usable** | Left tree / center editor / right `margin-rail` layout exists; the right column is filled with denial/record summaries (`refreshMargin`), **not** logical-line anchored annotations |
| Logical-line anchoring | **Missing** | No line-level coordinates, no annotation facts on the chain; textarea edits the whole file |
| No toolbar noise in the main area | **Usable** | The large script bar was removed by the 2026-11-19 UI v2; Edit keeps only Save/Undo in the editor meta ([roadmap-history](../detail/roadmap-history.md)) |
| Show `can(op,V)`/inverse list | **Missing** | Projection JSON can be viewed in Assay; no decision/inverse UI on the Edit surface |
| F09 non-root permissions | **Usable** | Permission card edits the account's ACL rights (F28); the 2026-11-16 Edit script-bar `permission_id` + `confidential` inputs were removed by the 2026-11-19 UI v2 |

## 2. Assay (audit / comparison)

| Requirement | Level | Evidence |
|---|---|---|
| Projection / records / verify | **Usable** | `projection_json`/`list_records`/`verify_workspace` → evidence stream |
| Two-root comparison (F07) | **Usable** | `compare_roots` |
| First-difference trial | **Usable** | `trial_diff` |
| No scores / no win-lose | **Usable** | The UI copy and output are both restorable/incomparable/path |
| `incomparable` as a first-class row | **Semi-usable** | Whole JSON/text progression stream; not a standalone status-row component |
| Nord + SMUI / shadcn source blocks | **Missing** | Pure hand-written HTML/CSS; no in-repo components |
| Browser-centered evidence aesthetic | **Semi-usable** | A single-column stream exists; the visuals are not systematized per the "soft/less focus" preference |

## 3. Brief (build / run)

| Requirement | Level | Evidence |
|---|---|---|
| Build/run dual-state toggle | **Semi-usable** | Two buttons in the UI + `data-mode`; the 2026-11-19 UI v2 folds blockages from the chain (`brief_blockages`: design / landing / permission / verify), so "blocked" is no longer guessed from the last non-tip node |
| Central dot grid + left/right rails | **Semi-usable** | Layout exists (`.brief-shell`/`.n8n-canvas`); nodes come from `brief_snapshot` chain records laid out linearly |
| Port graph (plan-authoritative shape) | **Semi-usable** | `plan_script` / `port_graph_json` remain wired, but the 2026-11-19 UI v2 calls `brief_snapshot` with `script: null`, so the script → preview path is not reachable from the desktop; still not editable or persistent (D1) |
| Build state: place modules / define ports / conditional edges | **Missing** | Can only preview the script graph; no dragging, no adding edges into the write chain |
| Run state: real blocking/retry | **Blocked on undecided** | Run card + right-hand blocker list folded from the chain (2026-11-19 UI v2); no real run-state blocking/retry model, and retry is a preset re-run ([open-questions](../detail/open-questions.md); no separate entry) |
| Whether advance writes to disk | **Blocked on undecided** | [D1](../detail/open-questions.md); advance button disabled |
| Fit canvas | **Missing** | `btn-brief-fit` disabled |

## 4. In the Kernel but Not Wired to Desktop

| Capability | CLI/library | Desktop |
|---|---|---|
| `objects-grep` | Yes | **Wired**: Assay "Objects grep" action |
| `tool-map` | Yes | **Wired**: Assay "Tool map" action |
| `PortGraph` | `plan::compile_port_graph` | **Wired at command level** (`plan_script`); the 2026-11-19 UI v2 no longer passes a script to Brief, so no live preview |
| `complete`/dialogue/context | Yes | **No** (no conversation-turn UI) |
| checkpoint/restore | Yes | **No** |
| F09 `permission_id` | Caps already supports | The 2026-11-16 Edit script-bar input was removed by the 2026-11-19 UI v2; rights are edited in the permission card (F28) |
| ACL/deny human-readable explanation | machine already records denial | Margin can show part of it; no standalone permissions panel |

## 5. Relative to User Preferences (whole repo)

| Preference | Desktop status |
|---|---|
| Restrained layout | The three-view shell is acceptable; the Brief dual rails and card surface are rather full |
| Soft pages | Fixed night theme; contrast is rather harsh; not systematized |
| Restrained color | Limited accent; Assay/Brief still use many status colors |
| Minimal emphasis | Top bar + multiple action rows; the first screen carries too much information |
| Cursor/selection emphasis | Brief node `.selected` exists; Edit path selection is weak |
| Motion as guidance | Almost no enter/blocking motion (MWG has not been run in desktop tasks either) |

## 6. Gap Conclusion (how to apply this)

If "usage" = **modify protected content + run scripts + verify the chain + view the projection / compare two arms**:

→ **Basically usable** (Edit + Assay wiring covers more than half of a daily CLI replacement).

If "usage" = **design Brief modules per views / see real blocking / Edit line-level Assay annotations**:

→ **Not usable**: Brief is a demo shell; Edit anchoring is missing; the port graph is not in the UI.

**Magnitude (not scheduling)**:

1. **Wiring cut** (small): PortGraph / objects-grep / tool-map (**done**); `permission_id`/`confidential` were 2026-11-16 inputs and were replaced by the permission card in the 2026-11-19 UI v2.  
2. **Edit anchoring cut** (medium): line-level coordinates + batch injection into the chain (depends on the "all records" contract; the shape must align with views §3).  
3. **Brief real-canvas cut** (large): port graph editing; blocking model; parts **blocked on D1 / the undecided question of whether advance writes to disk** must not be done on the sly.  
4. **Preference polish** (medium): converge visuals/focus/motion per `ui-user-preferences` + MWG.

Undecided items (doing them is a violation): D1 advance write-to-disk, F15 wire, A/B unsealing, full `can(op,V)` projection gate.
