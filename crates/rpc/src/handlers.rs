use reassay_path::RelPath;
use serde_json::{Map, Value};

use crate::params::{param_relpath, param_str};
use crate::state::{AppState, RpcError};

mod context;
mod fs;
mod session;
mod trace;
mod workspace;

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
        Some("workspace") => workspace::workspace_instruction(state, method, params),
        Some("fs") => fs::fs_instruction(state, method, principal, params),
        Some("trace") => trace::trace_instruction(state, method, params),
        Some("session") => session::session_instruction(state, method, params).await,
        Some("context") => context::context_instruction(state, method, params),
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
