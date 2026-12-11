use reassay_fsatoms::{self as fsatoms, Entry};
use reassay_path::RelPath;
use reassay_workspace::Overlay;
use serde_json::{json, Map, Value};

use crate::params::{param_opt_bool, param_opt_u32, param_relpath, param_str};
use crate::state::{AppState, RpcError};

use super::{resolve_target, resolve_target_named, unsupported};

pub(super) fn fs_instruction(
    state: &AppState,
    method: &str,
    principal: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "fs.stat" | "fs.cat" | "fs.ls" | "fs.find" => fs_read_instruction(state, method, params),
        "fs.grep" | "fs.sha256" | "fs.diff" => fs_search_instruction(state, method, params),
        _ => crate::write::fs_instruction(state, method, principal, params),
    }
}

fn fs_read_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "fs.stat" => fs_stat_instruction(state, params),
        "fs.cat" => fs_cat_instruction(state, params),
        "fs.ls" => fs_ls_instruction(state, params),
        "fs.find" => fs_find_instruction(state, params),
        other => Err(unsupported(other)),
    }
}

fn fs_stat_instruction(state: &AppState, params: &Map<String, Value>) -> Result<Value, RpcError> {
    let (base, rest) = resolve_target(state, params)?;
    let info = fsatoms::stat(&base, &rest)?;
    Ok(json!({
        "kind": info.kind,
        "size": info.size,
        "exec": info.exec,
        "mtime_ms": info.mtime_ms,
    }))
}

fn fs_cat_instruction(state: &AppState, params: &Map<String, Value>) -> Result<Value, RpcError> {
    let (base, rest) = resolve_target(state, params)?;
    let window = fsatoms::cat(
        &base,
        &rest,
        param_opt_u32(params, "line")?,
        param_opt_u32(params, "char")?,
        param_opt_u32(params, "chars")?,
    )?;
    Ok(json!({
        "start_line": window.start_line,
        "text": String::from_utf8_lossy(&window.bytes),
        "bytes": window.bytes.len(),
    }))
}

fn fs_ls_instruction(state: &AppState, params: &Map<String, Value>) -> Result<Value, RpcError> {
    let name = param_str(params, "name")?;
    let dir = match params.get("dir").and_then(Value::as_str) {
        Some(_) => param_relpath(params, "dir")?,
        None => RelPath::root(),
    };
    let overlay = state.overlay_for(&name)?;
    let limit = param_opt_u32(params, "limit")?;
    let mut entries = merge_listing(&overlay, &dir, limit)?;
    if let Some(limit) = limit {
        entries.truncate(limit as usize);
    }
    let rows: Vec<Value> = entries
        .iter()
        .map(|entry| json!({ "name": entry.name, "kind": entry.kind, "size": entry.size }))
        .collect();
    Ok(json!({ "entries": rows }))
}

/// Merge one listing across every overlay layer, highest layer first.
fn merge_listing(
    overlay: &Overlay,
    dir: &RelPath,
    limit: Option<u32>,
) -> Result<Vec<Entry>, RpcError> {
    let cap = limit.map_or(usize::MAX, |value| value as usize);
    let mut merged: Vec<Entry> = Vec::new();
    if cap == 0 {
        return Ok(merged);
    }
    for (mount, rest) in overlay.candidates(dir) {
        let listed = match fsatoms::ls(&mount.source, &rest, None) {
            Ok(listed) => listed,
            Err(fsatoms::FsError::NotFound(_)) => continue,
            Err(error) => return Err(error.into()),
        };
        for entry in listed {
            if !merged.iter().any(|existing| existing.name == entry.name) {
                merged.push(entry);
            }
        }
        if merged.len() >= cap {
            break;
        }
    }
    merged.sort_by(|left, right| left.name.cmp(&right.name));
    Ok(merged)
}

fn fs_find_instruction(state: &AppState, params: &Map<String, Value>) -> Result<Value, RpcError> {
    let name = param_str(params, "name")?;
    let dir = match params.get("dir").and_then(Value::as_str) {
        Some(_) => param_relpath(params, "dir")?,
        None => RelPath::root(),
    };
    let overlay = state.overlay_for(&name)?;
    let (mount, rest) = overlay.find_existing(&dir)?.ok_or_else(|| {
        RpcError::new(
            "not_found",
            format!(
                "The path \"{}\" does not exist under a mounted folder.",
                dir.as_str()
            ),
        )
    })?;
    let hits = fsatoms::find(
        &mount.source,
        &rest,
        &param_str(params, "pattern")?,
        param_opt_bool(params, "recursive")?,
        param_opt_u32(params, "limit")?,
    )?;
    let rows: Vec<Value> = hits
        .iter()
        .map(|entry| json!({ "name": entry.name, "kind": entry.kind, "size": entry.size }))
        .collect();
    Ok(json!({ "entries": rows }))
}

fn fs_search_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "fs.grep" => fs_grep_instruction(state, params),
        "fs.sha256" => fs_sha256_instruction(state, params),
        "fs.diff" => fs_diff_instruction(state, params),
        other => Err(unsupported(other)),
    }
}

fn fs_grep_instruction(state: &AppState, params: &Map<String, Value>) -> Result<Value, RpcError> {
    let (base, rest) = resolve_target(state, params)?;
    let hits = fsatoms::grep_literal(
        &base,
        &rest,
        &param_str(params, "pattern")?,
        param_opt_bool(params, "recursive")?,
        param_opt_bool(params, "ignore_case")?,
        param_opt_u32(params, "max")?.unwrap_or(1000),
    )?;
    let rows: Vec<Value> = hits
        .iter()
        .map(|hit| json!({ "path": hit.path, "line": hit.line, "text": hit.text }))
        .collect();
    Ok(json!({ "matches": rows }))
}

fn fs_sha256_instruction(state: &AppState, params: &Map<String, Value>) -> Result<Value, RpcError> {
    let (base, rest) = resolve_target(state, params)?;
    Ok(json!({ "sha256": fsatoms::hex(&fsatoms::sha256_file(&base, &rest)?) }))
}

fn fs_diff_instruction(state: &AppState, params: &Map<String, Value>) -> Result<Value, RpcError> {
    let (base, left) = resolve_target_named(state, params, "left")?;
    let right = param_relpath(params, "right")?;
    let left_bytes = fsatoms::cat(&base, &left, None, None, None)?;
    let right_bytes = fsatoms::cat(&base, &right, None, None, None)?;
    match fsatoms::diff_text(&left_bytes.bytes, &right_bytes.bytes) {
        None => Ok(json!({ "changed": false })),
        Some(hunk) => Ok(json!({
            "changed": true,
            "hunk": {
                "old_start": hunk.old_start,
                "old_len": hunk.old_len,
                "new_start": hunk.new_start,
                "new_len": hunk.new_len,
                "removed": hunk.removed,
                "added": hunk.added,
            }
        })),
    }
}
