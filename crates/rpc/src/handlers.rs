use reassay_context::Context;
use reassay_fsatoms::{self as fsatoms};
use reassay_hlc::Hlc;
use reassay_path::RelPath;
use reassay_provider::{ChatProvider, ChatRequest, Message};
use reassay_store::MountRow;
use reassay_workspace::{host_path, validate_source, MountSpec, Overlay};
use serde_json::{json, Map, Value};

use crate::params::{param_opt_bool, param_opt_u32, param_opt_u64, param_relpath, param_str};
use crate::state::{AppState, RpcError, Session};

/// Dispatch one instruction.
pub async fn dispatch(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let principal = params
        .get("principal")
        .and_then(Value::as_str)
        .unwrap_or("human");

    let result = dispatch_inner(state, method, principal, params).await;
    match &result {
        Ok(_) => state.record(method, principal, None),
        Err(error) => state.record(method, principal, Some(error)),
    }
    result
}

async fn dispatch_inner(
    state: &AppState,
    method: &str,
    principal: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method.split_once('.').map(|(family, _)| family) {
        Some("workspace") => workspace_instruction(state, method, params),
        Some("fs") => fs_instruction(state, method, principal, params),
        Some("trace") => trace_instruction(state, method, params),
        Some("session") => session_instruction(state, method, params).await,
        Some("context") => context_instruction(state, method, params),
        Some("authority") => crate::write::authority_instruction(state, method, principal, params),
        _ => Err(unsupported(method)),
    }
}

pub(crate) fn unsupported(method: &str) -> RpcError {
    RpcError::new(
        "unsupported",
        format!(
            "The instruction \"{method}\" is not recognized. \
Check the instruction name against the available methods."
        ),
    )
}

fn workspace_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let name = || param_str(params, "name");
    match method {
        "workspace.create" => {
            let name = name()?;
            let hlc = state.next_hlc();
            state
                .store
                .lock()
                .expect("store lock")
                .create_workspace(&name, &name, hlc)?;
            state
                .overlays
                .lock()
                .expect("overlays lock")
                .insert(name.clone(), Overlay::default());
            Ok(json!({ "workspace": name }))
        }
        "workspace.list" => {
            let mounts = state.mount_specs(&name()?)?;
            let rows: Vec<Value> = mounts
                .iter()
                .map(|mount| {
                    json!({
                        "mount_path": mount.mount_path.as_str(),
                        "snapshot": mount.snapshot.map(|id| id[0]),
                    })
                })
                .collect();
            Ok(json!({ "mounts": rows }))
        }
        "workspace.open" => {
            let name = name()?;
            let overlay = state.overlay_for(&name)?;
            for mount in overlay.mounts() {
                validate_source(&mount.source)?;
            }
            let rows: Vec<Value> = state
                .mount_specs(&name)?
                .iter()
                .map(|mount| {
                    json!({
                        "mount_path": mount.mount_path.as_str(),
                        "snapshot": mount.snapshot.map(|id| id[0]),
                    })
                })
                .collect();
            Ok(json!({ "mounts": rows }))
        }
        "workspace.refresh" => {
            let name = name()?;
            let mounts = state.reload_mounts(&name)?;
            for mount in &mounts {
                validate_source(&mount.source)?;
            }
            let rows: Vec<Value> = mounts
                .iter()
                .map(|mount| {
                    json!({
                        "mount_path": mount.mount_path.as_str(),
                        "snapshot": mount.snapshot.map(|id| id[0]),
                    })
                })
                .collect();
            Ok(json!({ "mounts": rows }))
        }
        "workspace.mount" | "workspace.unmount" | "workspace.resolve" => {
            workspace_mount_instruction(state, method, params)
        }
        other => Err(unsupported(other)),
    }
}

fn workspace_mount_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let name = || param_str(params, "name");
    match method {
        "workspace.mount" => {
            let name = name()?;
            let virtual_path = param_relpath(params, "virtual_path")?;
            let source_text = param_str(params, "source_path")?;
            let source = std::path::PathBuf::from(&source_text);
            validate_source(&source)?;
            state
                .store
                .lock()
                .expect("store lock")
                .put_mount(&MountRow {
                    workspace_id: name.clone(),
                    mount_path: virtual_path.as_str().to_string(),
                    source_root: source_text,
                    snapshot_id: None,
                })?;
            state
                .overlays
                .lock()
                .expect("overlays lock")
                .entry(name)
                .or_default()
                .push(MountSpec {
                    mount_path: virtual_path.clone(),
                    source,
                    snapshot: None,
                });
            Ok(json!({ "mount_path": virtual_path.as_str() }))
        }
        "workspace.unmount" => {
            let name = name()?;
            let virtual_path = param_relpath(params, "virtual_path")?;
            state
                .store
                .lock()
                .expect("store lock")
                .remove_mount(&name, virtual_path.as_str())?;
            let removed = state
                .overlays
                .lock()
                .expect("overlays lock")
                .get_mut(&name)
                .is_some_and(|overlay| overlay.remove(&virtual_path));
            Ok(json!({ "removed": removed }))
        }
        "workspace.resolve" => {
            let virtual_path = param_relpath(params, "virtual_path")?;
            let overlay = state.overlay_for(&name()?)?;
            let (mount, rest) = overlay.top(&virtual_path)?;
            Ok(json!({
                "mount_path": mount.mount_path.as_str(),
                "relative": rest.as_str(),
            }))
        }
        other => Err(unsupported(other)),
    }
}

fn fs_instruction(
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
        "fs.stat" => {
            let (base, rest) = resolve_target(state, params)?;
            let info = fsatoms::stat(&base, &rest)?;
            Ok(json!({
                "kind": info.kind,
                "size": info.size,
                "exec": info.exec,
                "mtime_ms": info.mtime_ms,
            }))
        }
        "fs.cat" => {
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
        "fs.ls" => {
            let name = param_str(params, "name")?;
            let dir = match params.get("dir").and_then(Value::as_str) {
                Some(_) => param_relpath(params, "dir")?,
                None => RelPath::root(),
            };
            let overlay = state.overlay_for(&name)?;
            let mut entries = Vec::new();
            for (mount, rest) in overlay.candidates(&dir) {
                if host_path(mount, &rest).is_dir() {
                    entries = fsatoms::ls(&mount.source, &rest, param_opt_u32(params, "limit")?)?;
                    break;
                }
            }
            let rows: Vec<Value> = entries
                .iter()
                .map(|entry| json!({ "name": entry.name, "kind": entry.kind, "size": entry.size }))
                .collect();
            Ok(json!({ "entries": rows }))
        }
        "fs.find" => {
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
        other => Err(unsupported(other)),
    }
}

fn fs_search_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "fs.grep" => {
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
        "fs.sha256" => {
            let (base, rest) = resolve_target(state, params)?;
            Ok(json!({ "sha256": fsatoms::hex(&fsatoms::sha256_file(&base, &rest)?) }))
        }
        "fs.diff" => {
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
        other => Err(unsupported(other)),
    }
}

fn trace_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    if method != "trace.read" {
        return Err(unsupported(method));
    }
    let limit = param_opt_u32(params, "limit")?
        .unwrap_or(100)
        .clamp(1, 1000);
    let after = match (
        param_opt_u64(params, "after_wall_ms")?,
        param_opt_u32(params, "after_counter")?,
    ) {
        (Some(wall_ms), Some(counter)) => Some(Hlc { wall_ms, counter }),
        _ => None,
    };
    let rows = state
        .store
        .lock()
        .expect("store lock")
        .read_traces(limit, after)?;
    let traces: Vec<Value> = rows
        .iter()
        .map(|row| {
            json!({
                "instruction": row.instruction,
                "principal": row.principal,
                "status": row.status,
                "error_code": row.error_code,
                "hlc_wall_ms": row.hlc.wall_ms,
                "hlc_counter": row.hlc.counter,
            })
        })
        .collect();
    let next = rows.last().map(|row| {
        json!({
            "after_wall_ms": row.hlc.wall_ms,
            "after_counter": row.hlc.counter,
        })
    });
    Ok(json!({
        "traces": traces,
        "next": next,
        "has_more": rows.len() == limit as usize,
    }))
}

async fn session_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "session.create" => {
            let model = params
                .get("model")
                .and_then(Value::as_str)
                .unwrap_or(state.provider.default_model())
                .to_string();
            let id = {
                let mut seq = state.id_seq.lock().expect("id_seq lock");
                *seq = seq.saturating_add(1);
                format!("s{}", *seq)
            };
            let hlc = state.next_hlc();
            state
                .store
                .lock()
                .expect("store lock")
                .insert_session(&id, &model, hlc)?;
            state.sessions.lock().expect("sessions lock").insert(
                id.clone(),
                Session {
                    id: id.clone(),
                    model: model.clone(),
                    archived: false,
                    messages: Vec::new(),
                },
            );
            Ok(json!({ "session_id": id, "model": model }))
        }
        "session.send" => session_send_instruction(state, params).await,
        "session.read" => {
            let session = state.session(&param_str(params, "session_id")?)?;
            let messages: Vec<Value> = session
                .messages
                .iter()
                .map(|message| json!({ "role": message.role.as_str(), "content": message.content }))
                .collect();
            Ok(json!({
                "session_id": session.id,
                "model": session.model,
                "archived": session.archived,
                "messages": messages,
            }))
        }
        "session.list" => {
            let rows = state.store.lock().expect("store lock").list_sessions()?;
            let sessions: Vec<Value> = rows
                .iter()
                .map(|row| {
                    json!({
                        "session_id": row.id,
                        "model": row.model,
                        "archived": row.archived,
                    })
                })
                .collect();
            Ok(json!({ "sessions": sessions }))
        }
        "session.archive" => {
            let session_id = param_str(params, "session_id")?;
            let mut session = state.session(&session_id)?;
            session.archived = true;
            state
                .store
                .lock()
                .expect("store lock")
                .set_session_archived(&session_id, true)?;
            state
                .sessions
                .lock()
                .expect("sessions lock")
                .insert(session_id.clone(), session);
            Ok(json!({ "archived": true }))
        }
        "session.grep" => session_grep_instruction(state, params),
        other => Err(unsupported(other)),
    }
}

async fn session_send_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let session_id = param_str(params, "session_id")?;
    let content = param_str(params, "message")?;
    let mut session = state.session(&session_id)?;
    if session.archived {
        return Err(RpcError::new(
            "denied",
            "This session is archived; start a new session to continue.",
        ));
    }
    let mut messages = session.messages.clone();
    let user_seq = messages.len() as u32;
    messages.push(Message::user(content.clone()));
    let mut request = ChatRequest::new(session.model.clone(), messages.clone());
    if let Some(temperature) = params.get("temperature").and_then(Value::as_f64) {
        request.temperature = Some(temperature as f32);
    }
    let reply = state.provider.chat(&request).await?;
    let assistant_seq = messages.len() as u32;
    messages.push(Message::assistant(reply.content.clone()));
    session.messages = messages;
    let message_count = session.messages.len();
    state
        .store
        .lock()
        .expect("store lock")
        .append_session_message(&session_id, user_seq, "user", &content)?;
    state
        .store
        .lock()
        .expect("store lock")
        .append_session_message(&session_id, assistant_seq, "assistant", &reply.content)?;
    state
        .sessions
        .lock()
        .expect("sessions lock")
        .insert(session_id.clone(), session);
    Ok(json!({
        "session_id": session_id,
        "reply": reply.content,
        "prompt_tokens": reply.prompt_tokens,
        "reply_tokens": reply.reply_tokens,
        "done_reason": reply.done_reason,
        "messages": message_count,
    }))
}

fn session_grep_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let session_id = param_str(params, "session_id")?;
    let pattern = param_str(params, "pattern")?;
    state.session(&session_id)?;
    let messages = state
        .store
        .lock()
        .expect("store lock")
        .read_session_messages(&session_id)?;
    let matches: Vec<Value> = messages
        .iter()
        .filter(|message| {
            message.payload.contains(&pattern) || message.role.contains(&pattern)
        })
        .map(|message| {
            json!({ "seq": message.seq, "role": message.role, "payload": message.payload })
        })
        .collect();
    Ok(json!({ "session_id": session_id, "matches": matches }))
}

fn context_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "context.create" => {
            let model_spec = param_str(params, "model_spec")?;
            let id = {
                let mut seq = state.id_seq.lock().expect("id_seq lock");
                *seq = seq.saturating_add(1);
                format!("c{}", *seq)
            };
            state
                .store
                .lock()
                .expect("store lock")
                .insert_context(&id, &model_spec)?;
            state
                .contexts
                .lock()
                .expect("contexts lock")
                .insert(id.clone(), Context::create(&id, &model_spec));
            Ok(json!({ "context_id": id, "model_spec": model_spec }))
        }
        "context.append" => {
            let id = param_str(params, "context_id")?;
            let expected_seq = param_opt_u32(params, "expected_seq")?
                .ok_or_else(|| RpcError::new("invalid_instruction", "Missing expected_seq."))?;
            let kind = param_str(params, "kind")?;
            let payload = param_str(params, "payload")?;
            let mut contexts = state.contexts.lock().expect("contexts lock");
            let context = contexts.get_mut(&id).ok_or_else(|| {
                RpcError::new(
                    "not_found",
                    format!("No context \"{id}\" exists. Create it first, or check the id."),
                )
            })?;
            context.append(expected_seq, &kind, &payload)?;
            state
                .store
                .lock()
                .expect("store lock")
                .append_context_event(&id, expected_seq, &kind, &payload)?;
            Ok(json!({ "seq": expected_seq }))
        }
        "context.read" => {
            let id = param_str(params, "context_id")?;
            let context = state.context(&id)?;
            let events: Vec<Value> = context
                .read(None, None, None)
                .iter()
                .map(|event| {
                    json!({ "seq": event.seq, "kind": event.kind, "payload": event.payload })
                })
                .collect();
            Ok(json!({ "context_id": id, "events": events }))
        }
        "context.archive" => {
            let id = param_str(params, "context_id")?;
            {
                let mut contexts = state.contexts.lock().expect("contexts lock");
                let context = contexts.get_mut(&id).ok_or_else(|| {
                    RpcError::new(
                        "not_found",
                        format!("No context \"{id}\" exists. Create it first, or check the id."),
                    )
                })?;
                context.archive();
            }
            state
                .store
                .lock()
                .expect("store lock")
                .set_context_archived(&id, true)?;
            Ok(json!({ "archived": true }))
        }
        "context.list" => {
            let rows = state.store.lock().expect("store lock").list_contexts()?;
            let contexts: Vec<Value> = rows
                .iter()
                .map(|row| {
                    json!({
                        "context_id": row.id,
                        "model_spec": row.model_spec,
                        "archived": row.archived,
                    })
                })
                .collect();
            Ok(json!({ "contexts": contexts }))
        }
        "context.grep" => context_grep_instruction(state, params),
        other => Err(unsupported(other)),
    }
}

fn context_grep_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let id = param_str(params, "context_id")?;
    let pattern = param_str(params, "pattern")?;
    let context = state.context(&id)?;
    let matches: Vec<Value> = context
        .grep(&pattern)
        .iter()
        .map(|event| json!({ "seq": event.seq, "kind": event.kind, "payload": event.payload }))
        .collect();
    Ok(json!({ "context_id": id, "matches": matches }))
}

fn resolve_target(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<(std::path::PathBuf, RelPath), RpcError> {
    resolve_target_named(state, params, "path")
}

fn resolve_target_named(
    state: &AppState,
    params: &Map<String, Value>,
    key: &str,
) -> Result<(std::path::PathBuf, RelPath), RpcError> {
    let name = param_str(params, "name")?;
    let virtual_path = param_relpath(params, key)?;
    let overlay = state.overlay_for(&name)?;
    match overlay.find_existing(&virtual_path)? {
        Some((mount, rest)) => Ok((mount.source.clone(), rest)),
        None => Err(RpcError::new(
            "not_found",
            format!(
                "The path \"{}\" does not exist under a mounted folder.",
                virtual_path.as_str()
            ),
        )),
    }
}
