use reassay_context::Context;
use serde_json::{json, Map, Value};

use crate::params::{param_opt_u32, param_str};
use crate::state::{AppState, RpcError};

use super::unsupported;

pub(super) fn context_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "context.create" => context_create_instruction(state, params),
        "context.append" => context_append_instruction(state, params),
        "context.read" => context_read_instruction(state, params),
        "context.archive" => context_archive_instruction(state, params),
        "context.list" => context_list_instruction(state, params),
        "context.grep" => context_grep_instruction(state, params),
        other => Err(unsupported(other)),
    }
}

#[expect(
    clippy::expect_used,
    reason = "invariant: id_seq lock; store lock; contexts lock"
)]
fn context_create_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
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

#[expect(clippy::expect_used, reason = "invariant: contexts lock; store lock")]
fn context_append_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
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

fn context_read_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let id = param_str(params, "context_id")?;
    let context = state.context(&id)?;
    let events: Vec<Value> = context
        .read(None, None, None)
        .iter()
        .map(|event| json!({ "seq": event.seq, "kind": event.kind, "payload": event.payload }))
        .collect();
    Ok(json!({ "context_id": id, "events": events }))
}

#[expect(clippy::expect_used, reason = "invariant: contexts lock; store lock")]
fn context_archive_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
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

#[expect(clippy::expect_used, reason = "invariant: store lock")]
fn context_list_instruction(
    state: &AppState,
    _params: &Map<String, Value>,
) -> Result<Value, RpcError> {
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
