//! Desktop shell: invoke surface over `reassay` kernel.
//! UI holds no local truth — every pane is a fold / command result.

use reassay::capability::{Capability, Caps, PermissionId};
use reassay::engine::Engine;
use reassay::instruction::StoredEvent;
use reassay::mcp;
use reassay::projection::{self, Projection};
use reassay::trial;
use serde::{Deserialize, Serialize};
use std::io;
use std::path::PathBuf;

fn io_err(err: io::Error) -> String {
    err.to_string()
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

#[derive(Debug, Deserialize)]
struct RunScriptArgs {
    root: String,
    script: String,
    #[serde(default)]
    grants: Vec<String>,
    /// F09／密文：非空则覆盖默认 root；空＝root（运维逃生）。
    #[serde(default)]
    permission_id: Option<String>,
}

#[tauri::command]
fn workspace_init(root: String) -> Result<WorkspaceInfo, String> {
    let engine = Engine::open(&root).map_err(io_err)?;
    Ok(WorkspaceInfo {
        root: engine.workspace().root().display().to_string(),
    })
}

#[tauri::command]
fn workspace_open(root: String) -> Result<WorkspaceInfo, String> {
    let path = PathBuf::from(&root);
    if !path.is_dir() {
        return Err(format!("not a directory: {root}"));
    }
    let engine = Engine::open(&root).map_err(io_err)?;
    Ok(WorkspaceInfo {
        root: engine.workspace().root().display().to_string(),
    })
}

#[tauri::command]
fn list_paths(root: String) -> Result<Vec<String>, String> {
    let workspace = reassay::engine::open_workspace(&root).map_err(io_err)?;
    workspace.list().map_err(io_err)
}

#[tauri::command]
fn read_path(root: String, path: String) -> Result<String, String> {
    let workspace = reassay::engine::open_workspace(&root).map_err(io_err)?;
    workspace.read(&path).map_err(io_err)
}

#[tauri::command]
fn write_path(root: String, path: String, content: String) -> Result<u64, String> {
    let mut engine = Engine::open(&root).map_err(io_err)?;
    engine
        .execute(StoredEvent::redirect(path, content.into_bytes()))
        .map_err(io_err)
}

#[tauri::command]
fn remove_path(root: String, path: String) -> Result<u64, String> {
    let mut engine = Engine::open(&root).map_err(io_err)?;
    engine.execute(StoredEvent::rm(path)).map_err(io_err)
}

#[tauri::command]
fn undo_seq(root: String, seq: u64) -> Result<u64, String> {
    let mut engine = Engine::open(&root).map_err(io_err)?;
    engine.undo(seq).map_err(io_err)
}

#[tauri::command]
fn list_records(root: String) -> Result<Vec<RecordRow>, String> {
    let engine = Engine::open(&root).map_err(io_err)?;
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
fn verify_workspace(root: String) -> Result<VerifyReport, String> {
    let engine = Engine::open(&root).map_err(io_err)?;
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
fn projection_json(root: String) -> Result<String, String> {
    let engine = Engine::open(&root).map_err(io_err)?;
    Projection::fold(&engine)
        .map(|p| p.render_json())
        .map_err(io_err)
}

#[tauri::command]
fn compare_roots(left: String, right: String) -> Result<String, String> {
    let left_p = Projection::fold(&Engine::open(&left).map_err(io_err)?).map_err(io_err)?;
    let right_p = Projection::fold(&Engine::open(&right).map_err(io_err)?).map_err(io_err)?;
    Ok(projection::compare(&left_p, &right_p).render_json())
}

#[tauri::command]
fn trial_diff(left: String, right: String) -> Result<DiffReport, String> {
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
    let mut caps = Caps::with(open);
    if let Some(pid) = args
        .permission_id
        .as_deref()
        .map(str::trim)
        .filter(|s| !s.is_empty())
    {
        caps = caps.with_permission_id(PermissionId::new(pid).map_err(io_err)?);
    }
    let mut engine = Engine::open(&args.root).map_err(io_err)?;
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

/// R3：从脚本得到 PortGraph JSON（不写盘）。供 Brief 画布／Plan 预览。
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
fn objects_grep(root: String, needle: String) -> Result<Vec<String>, String> {
    let engine = Engine::open(&root).map_err(io_err)?;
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
fn tool_map_list(root: String) -> Result<Vec<serde_json::Value>, String> {
    let engine = Engine::open(&root).map_err(io_err)?;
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
fn brief_snapshot(root: String, script: Option<String>) -> Result<serde_json::Value, String> {
    let engine = Engine::open(&root).map_err(io_err)?;
    let projection = Projection::fold(&engine).map_err(io_err)?;
    let tip = serde_json::json!({ "seq": projection.tip.seq, "hash": projection.tip.hash });

    // 最近场景 R3：有脚本 → PortGraph 预览（权威形状）；无脚本 → 链记录折纸兜底。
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
                    "Brief canvas = PortGraph preview from Edit script; graph never persists (D1 open)."
                ),
            );
        }
        return Ok(value);
    }

    let records = engine.records().map_err(io_err)?;
    let nodes: Vec<_> = records
        .iter()
        .filter(|r| r.kind == "decision" || r.kind.contains("plan") || r.kind == "instruction")
        .take(64)
        .map(|r| {
            serde_json::json!({
                "id": format!("seq{}", r.seq),
                "seq": r.seq,
                "kind": r.kind,
                "label": format!("{} · {}", r.kind, r.seq),
                "payload": r.payload,
            })
        })
        .collect();
    Ok(serde_json::json!({
        "tip": tip,
        "source": "chain_fold",
        "nodes": nodes,
        "edges": [],
        "note": "No script in Edit — showing chain fold. Paste a script and refresh for PortGraph."
    }))
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_opener::init())
        .invoke_handler(tauri::generate_handler![
            workspace_init,
            workspace_open,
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
        ])
        .run(tauri::generate_context!())
        .expect("error while running ReAssay desktop");
}
