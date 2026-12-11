use reassay_provider::{ChatProvider, ChatRequest, Message};
use serde_json::{json, Map, Value};

use crate::params::param_str;
use crate::state::{AppState, RpcError, Session};

use super::unsupported;

pub(super) async fn session_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "session.create" => session_create_instruction(state, params),
        "session.send" => session_send_instruction(state, params).await,
        "session.read" => session_read_instruction(state, params),
        "session.list" => session_list_instruction(state, params),
        "session.archive" => session_archive_instruction(state, params),
        "session.grep" => session_grep_instruction(state, params),
        other => Err(unsupported(other)),
    }
}

#[expect(
    clippy::expect_used,
    reason = "invariant: id_seq lock; store lock; sessions lock"
)]
fn session_create_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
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

#[expect(
    clippy::expect_used,
    reason = "invariant: store lock; store lock; sessions lock"
)]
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

fn session_read_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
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

#[expect(clippy::expect_used, reason = "invariant: store lock")]
fn session_list_instruction(
    state: &AppState,
    _params: &Map<String, Value>,
) -> Result<Value, RpcError> {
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

#[expect(clippy::expect_used, reason = "invariant: store lock; sessions lock")]
fn session_archive_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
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

#[expect(clippy::expect_used, reason = "invariant: store lock")]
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
