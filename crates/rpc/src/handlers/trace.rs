use reassay_hlc::Hlc;
use reassay_store::TraceRow;
use serde_json::{json, Map, Value};

use crate::params::{param_opt_u32, param_opt_u64, param_str};
use crate::state::{AppState, RpcError};

use super::unsupported;

pub(super) fn trace_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "trace.read" => trace_read_instruction(state, params),
        "trace.get" => trace_get_instruction(state, params),
        other => Err(unsupported(other)),
    }
}

#[expect(clippy::expect_used, reason = "invariant: store lock")]
fn trace_get_instruction(state: &AppState, params: &Map<String, Value>) -> Result<Value, RpcError> {
    let raw = param_str(params, "trace_id")?;
    let trace_id = parse_trace_id(&raw)?;
    let row = state
        .store
        .lock()
        .expect("store lock")
        .read_trace(&trace_id)?;
    match row {
        Some(row) => Ok(json!({ "trace": trace_json(&row) })),
        None => Err(RpcError::new(
            "not_found",
            format!("No trace \"{raw}\" exists. Check the id and resend."),
        )),
    }
}

fn parse_trace_id(raw: &str) -> Result<[u8; 16], RpcError> {
    let bytes = raw.as_bytes();
    if bytes.len() != 32 {
        return Err(RpcError::new(
            "invalid_instruction",
            "The trace id must be 32 hexadecimal characters.",
        ));
    }
    let mut out = [0u8; 16];
    for (index, chunk) in out.iter_mut().enumerate() {
        let start = index * 2;
        let pair = std::str::from_utf8(&bytes[start..start + 2]).map_err(|_| {
            RpcError::new(
                "invalid_instruction",
                "The trace id must be 32 hexadecimal characters.",
            )
        })?;
        *chunk = u8::from_str_radix(pair, 16).map_err(|_| {
            RpcError::new(
                "invalid_instruction",
                "The trace id must be 32 hexadecimal characters.",
            )
        })?;
    }
    Ok(out)
}

fn trace_json(row: &TraceRow) -> Value {
    json!({
        "trace_id": reassay_fsatoms::hex(&row.trace_id),
        "instruction": row.instruction,
        "principal": row.principal,
        "status": row.status,
        "error_code": row.error_code,
        "hlc_wall_ms": row.hlc.wall_ms,
        "hlc_counter": row.hlc.counter,
    })
}

#[expect(clippy::expect_used, reason = "invariant: store lock")]
fn trace_read_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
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
