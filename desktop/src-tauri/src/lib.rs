//! Desktop shell: invoke surface over `reassay` kernel.
//! UI holds no local truth — every pane is a fold / command result.

use reassay::brief;
use reassay::capability::{Capability, Caps};
use reassay::engine::Engine;
use reassay::instruction::StoredEvent;
use reassay::mcp;
use reassay::monitor::{parse_event, EventKind};
use reassay::project;
use reassay::projection::{self, Projection};
use reassay::references;
use reassay::spec;
use reassay::trial;
use reassay::user::{Action, UserId};
use reassay::users;
use serde::{Deserialize, Serialize};
use std::io;
use std::path::PathBuf;

fn io_err(err: io::Error) -> String {
    err.to_string()
}

/// The interface layer recognises exactly four action names: permission-card checkboxes map one-to-one to the kernel `Action`.
fn parse_action(value: &str) -> Result<Action, String> {
    match value.trim() {
        "write" => Ok(Action::Write),
        "remove" => Ok(Action::Remove),
        "undo" => Ok(Action::Undo),
        "exec" => Ok(Action::Exec),
        other => Err(format!(
            "unknown action {other:?}: write / remove / undo / exec only"
        )),
    }
}

/// Interface entry: every command carries `user_id`; the kernel fills no default.
fn open_as(root: &str, user_id: &str) -> Result<Engine, String> {
    let user = UserId::parse(&user_id).map_err(io_err)?;
    Engine::open_as(root, user).map_err(io_err)
}

#[derive(Debug, Serialize)]
struct WorkspaceInfo {
    root: String,
}

#[derive(Debug, Serialize)]
struct RecordRow {
    seq: u64,
    kind: String,
    payload: String,
}

#[derive(Debug, Serialize)]
struct VerifyReport {
    instructions: u64,
    decisions: u64,
    reads: u64,
    external_events: u64,
    outbound_events: u64,
    denials: u64,
    matched: bool,
}

#[derive(Debug, Serialize)]
struct ScriptReport {
    ok: bool,
    stopped_at: Option<usize>,
    log: Vec<String>,
}

#[derive(Debug, Serialize)]
struct DiffReport {
    matched: bool,
    first_difference: Option<String>,
    present_left: Option<bool>,
    present_right: Option<bool>,
    files_left: usize,
    files_right: usize,
}

/// Boot hints: read workspace / view / path from the process environment, so demos and regressions
/// skip the folder picker. Environment only — never writes the chain or localStorage.
#[derive(Debug, Serialize)]
struct BootHints {
    root: Option<String>,
    view: Option<String>,
    path: Option<String>,
}

#[derive(Debug, Deserialize)]
#[serde(rename_all = "camelCase")]
struct RunScriptArgs {
    root: String,
    user_id: String,
    script: String,
    #[serde(default)]
    grants: Vec<String>,
}

/// F21: an account folded from the chain. The UI only reads it and keeps no local identity.
#[derive(Debug, Serialize)]
struct AccountRow {
    id: u64,
    name: String,
    root: bool,
}

/// F22: `project.json` present means a project; absent means `project` is null (not an error).
#[derive(Debug, Serialize)]
struct ProjectRow {
    name: String,
    root: String,
    owner: u64,
}

#[derive(Debug, Serialize)]
struct WorkspaceStatus {
    accounts: Vec<AccountRow>,
    project: Option<ProjectRow>,
}

/// Permission-card read-back shape: account, root flag, the caller's acl actions, and every account on the chain.
#[derive(Debug, Serialize)]
struct AclState {
    id: u64,
    name: String,
    root: bool,
    rights: Vec<String>,
    accounts: Vec<AccountRow>,
}

/// F24: one design requirement plus its latest source decision (null if never decided).
#[derive(Debug, Serialize)]
struct SpecRow {
    id: String,
    sentence: String,
    source: Option<String>,
}

/// F25 / F26: which requirements a red gate is missing, computed directly from `spec::specs` + `spec::sources`;
/// the gate is not called and its error message not parsed — the gate is a criterion, not a data source.
#[derive(Debug, Serialize)]
struct DesignState {
    specs: Vec<SpecRow>,
    design_missing: Vec<String>,
    landing_missing: Vec<String>,
}

#[derive(Debug, Serialize)]
struct ReferenceView {
    forward: Vec<String>,
    reverse: Vec<String>,
}

/// F27: the conclusion of a preset run (the chain's exec / verify positions + failures).
#[derive(Debug, Serialize)]
struct PresetReport {
    exec_seq: u64,
    verify_seq: u64,
    verified: bool,
    failures: Vec<String>,
}

#[tauri::command]
fn workspace_init(root: String, user_id: String) -> Result<WorkspaceInfo, String> {
    let engine = open_as(&root, &user_id)?;
    Ok(WorkspaceInfo {
        root: engine.workspace().root().display().to_string(),
    })
}

#[tauri::command]
fn workspace_open(root: String, user_id: String) -> Result<WorkspaceInfo, String> {
    let path = PathBuf::from(&root);
    if !path.is_dir() {
        return Err(format!("not a directory: {root}"));
    }
    let engine = open_as(&root, &user_id)?;
    Ok(WorkspaceInfo {
        root: engine.workspace().root().display().to_string(),
    })
}

#[tauri::command]
fn boot_hints() -> BootHints {
    let read = |key: &str| {
        std::env::var(key)
            .ok()
            .map(|value| value.trim().to_string())
            .filter(|value| !value.is_empty())
    };
    BootHints {
        root: read("REASSAY_ROOT"),
        view: read("REASSAY_VIEW"),
        path: read("REASSAY_PATH"),
    }
}

#[tauri::command]
fn list_paths(root: String, user_id: String) -> Result<Vec<String>, String> {
    // Read-only: nothing executes, so there is no user_id execution must pass; the parameter stays for interface consistency.
    let _ = user_id;
    let workspace = reassay::engine::open_workspace(&root).map_err(io_err)?;
    workspace.list().map_err(io_err)
}

#[tauri::command]
fn read_path(root: String, user_id: String, path: String) -> Result<String, String> {
    let _ = user_id;
    let workspace = reassay::engine::open_workspace(&root).map_err(io_err)?;
    workspace.read(&path).map_err(io_err)
}

#[tauri::command]
fn write_path(root: String, user_id: String, path: String, content: String) -> Result<u64, String> {
    let mut engine = open_as(&root, &user_id)?;
    engine
        .execute(StoredEvent::redirect(path, content.into_bytes()))
        .map_err(io_err)
}

#[tauri::command]
fn remove_path(root: String, user_id: String, path: String) -> Result<u64, String> {
    let mut engine = open_as(&root, &user_id)?;
    engine.execute(StoredEvent::rm(path)).map_err(io_err)
}

#[tauri::command]
fn undo_seq(root: String, user_id: String, seq: u64) -> Result<u64, String> {
    let mut engine = open_as(&root, &user_id)?;
    engine.undo(seq).map_err(io_err)
}

#[tauri::command]
fn list_records(root: String, user_id: String) -> Result<Vec<RecordRow>, String> {
    let engine = open_as(&root, &user_id)?;
    let rows = engine
        .records()
        .map_err(io_err)?
        .into_iter()
        .map(|entry| RecordRow {
            seq: entry.seq,
            kind: entry.kind,
            payload: entry.payload,
        })
        .collect();
    Ok(rows)
}

#[tauri::command]
fn verify_workspace(root: String, user_id: String) -> Result<VerifyReport, String> {
    let engine = open_as(&root, &user_id)?;
    let state = engine.verify().map_err(io_err)?;
    Ok(VerifyReport {
        instructions: state.instructions,
        decisions: state.decisions,
        reads: state.reads,
        external_events: state.external_events,
        outbound_events: state.outbound_events,
        denials: state.denials,
        matched: state.matched,
    })
}

#[tauri::command]
fn projection_json(root: String, user_id: String) -> Result<String, String> {
    let engine = open_as(&root, &user_id)?;
    Projection::fold(&engine)
        .map(|p| p.render_json())
        .map_err(io_err)
}

#[tauri::command]
fn compare_roots(left: String, right: String, user_id: String) -> Result<String, String> {
    let left_p = Projection::fold(&open_as(&left, &user_id)?).map_err(io_err)?;
    let right_p = Projection::fold(&open_as(&right, &user_id)?).map_err(io_err)?;
    Ok(projection::compare(&left_p, &right_p).render_json())
}

#[tauri::command]
fn trial_diff(left: String, right: String, user_id: String) -> Result<DiffReport, String> {
    let _ = user_id;
    let a = trial::snapshot(&left).map_err(io_err)?;
    let b = trial::snapshot(&right).map_err(io_err)?;
    Ok(match trial::first_difference(&a, &b) {
        Some(diff) => DiffReport {
            matched: false,
            first_difference: Some(diff.path),
            present_left: Some(diff.present_left),
            present_right: Some(diff.present_right),
            files_left: a.len(),
            files_right: b.len(),
        },
        None => DiffReport {
            matched: true,
            first_difference: None,
            present_left: None,
            present_right: None,
            files_left: a.len(),
            files_right: b.len(),
        },
    })
}

#[tauri::command]
fn run_script(args: RunScriptArgs) -> Result<ScriptReport, String> {
    let mut open = Caps::default_open().list().to_vec();
    for grant in args.grants.iter().filter(|g| !g.is_empty()) {
        let capability = Capability::parse(grant).map_err(io_err)?;
        if !open.contains(&capability) {
            open.push(capability);
        }
    }
    let caps = Caps::with(open);
    let mut engine = open_as(&args.root, &args.user_id)?;
    let report = mcp::run_script(&mut engine, &caps, &args.script).map_err(io_err)?;
    Ok(ScriptReport {
        ok: report.ok,
        stopped_at: report.stopped_at,
        log: report.log,
    })
}

#[tauri::command]
fn plan_script(script: String) -> Result<String, String> {
    let compiled = reassay::plan::compile(&script).map_err(io_err)?;
    let graph = reassay::plan::compile_port_graph(&script).map_err(io_err)?;
    graph.validate().map_err(io_err)?;
    Ok(format!(
        "{}\n{}",
        reassay::plan::render(&compiled),
        reassay::plan::render_port_graph(&graph)
    ))
}

/// R3: PortGraph JSON from a script (nothing written to disk). Feeds the Brief canvas / Plan preview.
#[tauri::command]
fn port_graph_json(script: String) -> Result<serde_json::Value, String> {
    let graph = reassay::plan::compile_port_graph(&script).map_err(io_err)?;
    graph.validate().map_err(io_err)?;
    Ok(port_graph_to_json(&graph))
}

fn port_graph_to_json(graph: &reassay::plan::PortGraph) -> serde_json::Value {
    serde_json::json!({
        "id": graph.id,
        "nodes": graph.nodes.iter().map(|n| serde_json::json!({
            "id": n.id,
            "ordinal": n.step_ordinal,
            "label": n.label,
        })).collect::<Vec<_>>(),
        "edges": graph.edges.iter().map(|e| serde_json::json!({
            "from": e.from.wire(),
            "to": e.to.wire(),
            "from_node": e.from.node_id,
            "to_node": e.to.node_id,
        })).collect::<Vec<_>>(),
        "entries": graph.entries.iter().map(|p| p.wire()).collect::<Vec<_>>(),
        "exits": graph.exits.iter().map(|p| p.wire()).collect::<Vec<_>>(),
    })
}

#[tauri::command]
fn objects_grep(root: String, user_id: String, needle: String) -> Result<Vec<String>, String> {
    let engine = open_as(&root, &user_id)?;
    let hits = reassay::search::grep_objects(
        &engine.objects(),
        &needle,
        reassay::search::GrepOptions {
            ignore_case: false,
            line_numbers: true,
            invert: false,
        },
    )
    .map_err(io_err)?;
    Ok(hits.into_iter().map(|h| h.render(true)).collect())
}

#[tauri::command]
fn tool_map_list(root: String, user_id: String) -> Result<Vec<serde_json::Value>, String> {
    let engine = open_as(&root, &user_id)?;
    let rows = reassay::tool_map::list(engine.state_dir()).map_err(io_err)?;
    Ok(rows
        .into_iter()
        .map(|r| {
            serde_json::json!({
                "tool": r.tool,
                "argv_digest": r.argv_digest,
                "seq": r.seq,
            })
        })
        .collect())
}

#[tauri::command]
fn brief_snapshot(root: String, user_id: String, script: Option<String>) -> Result<serde_json::Value, String> {
    let engine = open_as(&root, &user_id)?;
    let projection = Projection::fold(&engine).map_err(io_err)?;
    let tip = serde_json::json!({ "seq": projection.tip.seq, "hash": projection.tip.hash });

    // Latest scenario R3: a script → PortGraph preview (authoritative shape); no script → chain-record fold fallback.
    if let Some(script) = script.filter(|s| !s.trim().is_empty()) {
        let graph = reassay::plan::compile_port_graph(&script).map_err(io_err)?;
        graph.validate().map_err(io_err)?;
        let mut value = port_graph_to_json(&graph);
        if let Some(obj) = value.as_object_mut() {
            obj.insert("tip".into(), tip);
            obj.insert(
                "source".into(),
                serde_json::json!("port_graph"),
            );
            obj.insert(
                "note".into(),
                serde_json::json!(
                    "Brief canvas = PortGraph preview from Edit script; graph never persists (D1 open); no blocked state (no retry/advance records in the chain)."
                ),
            );
        }
        return Ok(value);
    }

    let records = engine.records().map_err(io_err)?;
    let nodes: Vec<_> = records
        .iter()
        .filter(|record| {
            if record.kind == "instruction" || record.kind.contains("plan") {
                return true;
            }
            if record.kind != "event" {
                return false;
            }
            match parse_event(&record.payload) {
                Ok((EventKind::Decision, contract, _)) => contract == spec::SPEC_CONTRACT,
                _ => false,
            }
        })
        .take(64)
        .map(|record| {
            let mut id = format!("seq{}", record.seq);
            let mut kind = record.kind.clone();
            let mut payload = record.payload.clone();
            if record.kind == "event" {
                if let Ok((EventKind::Decision, contract, body)) = parse_event(&record.payload) {
                    if contract == spec::SPEC_CONTRACT {
                        if let Some(spec_id) = body.split('\t').next().filter(|id| !id.is_empty()) {
                            id = format!("spec:{spec_id}");
                            kind = "spec".to_string();
                            payload = body
                                .split_once('\t')
                                .map(|(_, sentence)| sentence.to_string())
                                .unwrap_or(body);
                        }
                    }
                }
            }
            serde_json::json!({
                "id": id,
                "seq": record.seq,
                "label": format!("{} · {}", kind, record.seq),
                "kind": kind,
                "payload": payload,
            })
        })
        .collect();
    Ok(serde_json::json!({
        "tip": tip,
        "source": "chain_fold",
        "nodes": nodes,
        "edges": [],
        "note": "No script: the canvas is drawn from the chain fold. Paste a script in the run card and refresh the fold to get the port graph."
    }))
}

/// F21 / F22: one read-back of "who is in this repository" and "what project is this directory".
///
/// Called before registration, when `user_id` has no real identity yet (the UI passes `0`); this only
/// reads the chain and `project.json` and executes no instruction, so it needs no write right.
#[tauri::command]
fn workspace_status(root: String, user_id: String) -> Result<WorkspaceStatus, String> {
    let engine = open_as(&root, &user_id)?;
    let accounts = users::accounts(&engine)
        .map_err(io_err)?
        .into_iter()
        .map(|account| AccountRow {
            id: account.id,
            name: account.name,
            root: account.root,
        })
        .collect();
    let project = project::open(&engine).map_err(io_err)?.map(|found| ProjectRow {
        name: found.name,
        root: found.root,
        owner: found.owner,
    });
    Ok(WorkspaceStatus { accounts, project })
}

/// F21: register the root account. Issuing an id is a kernel action, so the engine is opened with the
/// kernel identity here rather than borrowing the caller's write right to "apply" for an identity.
#[tauri::command]
fn register_root(root: String, name: String) -> Result<AccountRow, String> {
    let mut engine = Engine::open_as(&root, UserId::kernel()).map_err(io_err)?;
    let account = users::register_root(&mut engine, &name).map_err(io_err)?;
    Ok(AccountRow {
        id: account.id,
        name: account.name,
        root: account.root,
    })
}

/// F22: create a project (write `project.json` + record `project/1`).
#[tauri::command]
fn project_create(root: String, user_id: String, name: String) -> Result<ProjectRow, String> {
    let mut engine = open_as(&root, &user_id)?;
    let owner = UserId::parse(&user_id).map_err(io_err)?;
    let created = project::create(&mut engine, &owner, &name).map_err(io_err)?;
    Ok(ProjectRow {
        name: created.name,
        root: created.root,
        owner: created.owner,
    })
}

/// F23: the reference tree is a projection — recomputed from `list()` + `read()` every time, never persisted.
/// `known` is the current file set, so edges to non-existent paths are never drawn.
#[tauri::command]
fn references_of(root: String, user_id: String, path: String) -> Result<ReferenceView, String> {
    let _ = user_id;
    let workspace = reassay::engine::open_workspace(&root).map_err(io_err)?;
    let paths = workspace.list().map_err(io_err)?;
    let mut files: Vec<(String, Vec<u8>)> = Vec::with_capacity(paths.len());
    for relative in paths {
        let bytes = workspace.read_bytes(&relative).map_err(io_err)?;
        files.push((relative, bytes));
    }
    let pairs: Vec<(&str, &[u8])> = files
        .iter()
        .map(|(relative, bytes)| (relative.as_str(), bytes.as_slice()))
        .collect();
    let index = references::index(pairs);
    Ok(ReferenceView {
        forward: references::forward(&index, &path),
        reverse: references::reverse(&index, &path),
    })
}

/// F24: write one project requirement. Rejections go back to the UI verbatim (vague modality, duplicates, bad grammar).
#[tauri::command]
fn spec_add(root: String, user_id: String, sentence: String) -> Result<SpecRow, String> {
    let mut engine = open_as(&root, &user_id)?;
    let actor = UserId::parse(&user_id).map_err(io_err)?;
    let added = spec::add(&mut engine, &actor, &sentence).map_err(io_err)?;
    // A fresh write can have no decision yet; read the chain again so no default is invented later.
    let source = spec::sources(&engine)
        .map_err(io_err)?
        .get(&added.id)
        .map(|value| value.label().to_string());
    Ok(SpecRow {
        id: added.id,
        sentence: added.sentence,
        source,
    })
}

/// F25 / F26: design state. Missing decisions are computed directly as the difference between `specs` and `sources`:
/// no decision → both gates are missing it; decided REFER → only the landing gate is missing it.
#[tauri::command]
fn design_state(root: String, user_id: String) -> Result<DesignState, String> {
    let engine = open_as(&root, &user_id)?;
    let decided = spec::sources(&engine).map_err(io_err)?;
    let mut design_missing = Vec::new();
    let mut landing_missing = Vec::new();
    let mut rows = Vec::new();
    for item in spec::specs(&engine).map_err(io_err)? {
        let source = decided.get(&item.id).copied();
        match source {
            None => {
                design_missing.push(item.id.clone());
                landing_missing.push(item.id.clone());
            }
            Some(spec::Source::Refer) => landing_missing.push(item.id.clone()),
            Some(_) => {}
        }
        rows.push(SpecRow {
            id: item.id,
            sentence: item.sentence,
            source: source.map(|value| value.label().to_string()),
        });
    }
    Ok(DesignState {
        specs: rows,
        design_missing,
        landing_missing,
    })
}

/// F25: write or re-decide a source decision. `note` is a short, single-line reason.
#[tauri::command]
fn source_decide(
    root: String,
    user_id: String,
    spec_id: String,
    source: String,
    note: String,
) -> Result<(), String> {
    let mut engine = open_as(&root, &user_id)?;
    let actor = UserId::parse(&user_id).map_err(io_err)?;
    let parsed = spec::Source::parse(&source)
        .ok_or_else(|| format!("unknown source {source:?}: BUILD/REFER/REUSE only"))?;
    spec::decide(&mut engine, &actor, &spec_id, parsed, &note).map_err(io_err)
}

/// F28: permission-card read-back. The caller is itself; `accounts` is every account on the chain.
#[tauri::command]
fn acl_state(root: String, user_id: String) -> Result<AclState, String> {
    let engine = open_as(&root, &user_id)?;
    let caller = UserId::parse(&user_id).map_err(io_err)?;
    let accounts = users::accounts(&engine).map_err(io_err)?;
    let account = accounts
        .iter()
        .find(|account| account.id == caller.value())
        .ok_or_else(|| format!("no account {} in chain", caller.value()))?
        .clone();
    let rights = users::rights(&engine, caller.value())
        .map_err(io_err)?
        .into_iter()
        .map(|action| action.as_str().to_string())
        .collect();
    Ok(AclState {
        id: account.id,
        name: account.name,
        root: account.root,
        rights,
        accounts: accounts
            .into_iter()
            .map(|row| AccountRow {
                id: row.id,
                name: row.name,
                root: row.root,
            })
            .collect(),
    })
}

/// F28: write the rights table back. Only the kernel may write `acl/`; the actor is "who asked".
#[tauri::command]
fn set_rights(
    root: String,
    user_id: String,
    target_id: u64,
    actions: Vec<String>,
) -> Result<Vec<String>, String> {
    let mut engine = Engine::open_as(&root, UserId::kernel()).map_err(io_err)?;
    let actor = UserId::parse(&user_id).map_err(io_err)?;
    let mut parsed = Vec::with_capacity(actions.len());
    for action in &actions {
        parsed.push(parse_action(action)?);
    }
    users::set_rights(&mut engine, &actor, target_id, &parsed)
        .map_err(io_err)
        .map(|held| {
            held.into_iter()
                .map(|action| action.as_str().to_string())
                .collect()
        })
}

/// Whether the last `verify/1` failed; reads the chain only, never the execution log.
fn last_failed_verify(engine: &Engine) -> Result<Option<u64>, String> {
    for record in engine.records().map_err(io_err)?.iter().rev() {
        if record.kind != "event" {
            continue;
        }
        let Ok((EventKind::Decision, contract, body)) = parse_event(&record.payload) else {
            continue;
        };
        if contract.as_str() != brief::VERIFY_CONTRACT {
            continue;
        }
        let outcome = body.split('\t').nth(1).unwrap_or("");
        return Ok(if outcome == "pass" {
            None
        } else {
            Some(record.seq)
        });
    }
    Ok(None)
}

/// Blockages are a chain fold: design / landing gates, acl state, denial stream, last verify.
/// `id` for a spec is always `spec:<SPECID>`, so canvas nodes can ring the same id as blocked.
#[tauri::command]
fn brief_blockages(root: String, user_id: String) -> Result<serde_json::Value, String> {
    let engine = open_as(&root, &user_id)?;
    let caller = UserId::parse(&user_id).map_err(io_err)?;
    let specs = spec::specs(&engine).map_err(io_err)?;
    let sources = spec::sources(&engine).map_err(io_err)?;
    let accounts = users::accounts(&engine).map_err(io_err)?;
    let projection = Projection::fold(&engine).map_err(io_err)?;
    let mut blockages = Vec::new();

    for item in &specs {
        match sources.get(&item.id) {
            None => blockages.push(serde_json::json!({
                "id": format!("spec:{}", item.id),
                "kind": "design",
                "label": item.sentence,
                "reason": "no source decision yet — choose BUILD / REFER / REUSE",
                "templates": ["ask", "inspect"],
                "specId": item.id,
            })),
            Some(spec::Source::Refer) => blockages.push(serde_json::json!({
                "id": format!("spec:{}", item.id),
                "kind": "landing",
                "label": item.sentence,
                "reason": "REFER must converge to BUILD or REUSE before landing",
                "templates": ["ask", "run", "inspect"],
                "specId": item.id,
            })),
            _ => {}
        }
    }

    // Rights are not guessed: who is on the account and which four actions this acl holds come from user/1 and acl/<id>.
    if let Some(account) = accounts.iter().find(|account| account.id == caller.value()) {
        let rights = users::rights(&engine, caller.value()).unwrap_or_default();
        let names: Vec<&str> = rights.iter().map(|action| action.as_str()).collect();
        blockages.push(serde_json::json!({
            "id": format!("acl:{}", account.id),
            "kind": "permission",
            "label": format!("acl · {} #{}", account.name, account.id),
            "reason": format!(
                "exec arm judges rights by this table · {}",
                if names.is_empty() { "(no rights)".to_string() } else { names.join(", ") }
            ),
            "templates": ["permit", "inspect"],
        }));
    }

    for denial in projection.denials.iter().rev().take(8) {
        blockages.push(serde_json::json!({
            "id": format!("denial:{}", denial.seq),
            "kind": "permission",
            "label": format!("denial @{}", denial.seq),
            "reason": denial.reason,
            "templates": ["permit", "inspect"],
        }));
    }

    if let Some(seq) = last_failed_verify(&engine)? {
        blockages.push(serde_json::json!({
            "id": format!("verify:{}", seq),
            "kind": "verify",
            "label": format!("verify @{}", seq),
            "reason": "last verify/1 did not pass — inspect and retry",
            "templates": ["run", "inspect"],
        }));
    }

    Ok(serde_json::json!({ "blockages": blockages }))
}

/// F27: run one preset: landing gate → exec arm → clean verify arm.
///
/// When a gate is red this returns the kernel's own wording (`landing_gate: S02`); not one line of the script ran.
#[tauri::command]
fn preset_run(root: String, user_id: String, script: String) -> Result<PresetReport, String> {
    let mut engine = open_as(&root, &user_id)?;
    let actor = UserId::parse(&user_id).map_err(io_err)?;
    let caps = Caps::default_open();
    let report = brief::run(&mut engine, &caps, &actor, &script).map_err(io_err)?;
    Ok(PresetReport {
        exec_seq: report.exec_seq,
        verify_seq: report.verify_seq,
        verified: report.verified,
        failures: report.failures,
    })
}

#[derive(Debug, Serialize)]
struct DialogueBlockRow {
    seq: u64,
    role: String,
    body: String,
}

#[tauri::command]
fn dialogue_names(root: String, user_id: String) -> Result<Vec<String>, String> {
    let engine = open_as(&root, &user_id)?;
    reassay::message::list_dialogues(&engine).map_err(io_err)
}

#[tauri::command]
fn dialogue_blocks(root: String, user_id: String, dialogue: String) -> Result<Vec<DialogueBlockRow>, String> {
    let engine = open_as(&root, &user_id)?;
    let blocks = reassay::message::list_blocks(&engine, &dialogue).map_err(io_err)?;
    Ok(blocks
        .into_iter()
        .map(|block| DialogueBlockRow {
            seq: block.seq,
            role: block.role.as_str().to_string(),
            body: block.body,
        })
        .collect())
}

#[tauri::command]
fn dialogue_send(
    root: String,
    user_id: String,
    dialogue: String,
    text: String,
) -> Result<u64, String> {
    let mut engine = open_as(&root, &user_id)?;
    let block = reassay::message::append_block(
        &mut engine,
        &dialogue,
        reassay::message::Role::User,
        &text,
    )
    .map_err(io_err)?;
    Ok(block.seq)
}

/// A fork copies the blocks into a new name in the same world (undoable like any other write).
#[tauri::command]
fn dialogue_fork(root: String, user_id: String, from: String, to: String) -> Result<u64, String> {
    let mut engine = open_as(&root, &user_id)?;
    reassay::message::fork(&mut engine, &from, &to).map_err(io_err)
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_opener::init())
        .invoke_handler(tauri::generate_handler![
            workspace_init,
            workspace_open,
            boot_hints,
            list_paths,
            read_path,
            write_path,
            remove_path,
            undo_seq,
            list_records,
            verify_workspace,
            projection_json,
            compare_roots,
            trial_diff,
            run_script,
            plan_script,
            port_graph_json,
            brief_snapshot,
            objects_grep,
            tool_map_list,
            workspace_status,
            register_root,
            project_create,
            references_of,
            spec_add,
            design_state,
            source_decide,
            acl_state,
            set_rights,
            brief_blockages,
            preset_run,
            dialogue_names,
            dialogue_blocks,
            dialogue_send,
            dialogue_fork,
        ])
        .run(tauri::generate_context!())
        .expect("error while running ReAssay desktop");
}
