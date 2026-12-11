//! Write instruction dispatch and the authority gate.
//!
//! A write is rejected before it touches a mount unless the active claim belongs
//! to the principal for that scope.

use reassay_fsatoms as fsatoms;
use reassay_path::RelPath;
use serde_json::{json, Map, Value};

use crate::handlers::unsupported;
use crate::params::{param_opt_bool, param_opt_u32, param_relpath, param_str};
use crate::state::{AppState, RpcError};

/// Dispatch one write-family instruction.
pub(crate) fn fs_instruction(
    state: &AppState,
    method: &str,
    principal: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "fs.tee" | "fs.sed" | "fs.sed_insert" | "fs.sed_delete" => {
            fs_text_instruction(state, method, principal, params)
        }
        "fs.rm" | "fs.mv" | "fs.mkdir" | "fs.rmdir" | "fs.chmod" => {
            fs_node_instruction(state, method, principal, params)
        }
        "fs.touch" | "fs.truncate" | "fs.cp" => {
            fs_extra_instruction(state, method, principal, params)
        }
        other => Err(unsupported(other)),
    }
}

/// Dispatch the text-writing atoms: tee, sed, insert and delete.
fn fs_text_instruction(
    state: &AppState,
    method: &str,
    principal: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "fs.tee" => {
            let (base, rest) = resolve_write_target(state, params, "path")?;
            authorize_write(state, principal, &rest)?;
            let content = param_str(params, "content")?.into_bytes();
            fsatoms::tee(
                &base,
                &rest,
                &content,
                param_opt_bool(params, "append")?,
                param_opt_bool(params, "create_parents")?,
                param_opt_bool(params, "expect_absent")?,
            )?;
            Ok(json!({ "written": true }))
        }
        "fs.sed" => {
            let (base, rest) = resolve_write_target(state, params, "path")?;
            authorize_write(state, principal, &rest)?;
            let old = param_str(params, "old")?.into_bytes();
            let new = param_str(params, "new")?.into_bytes();
            fsatoms::sed(&base, &rest, &old, &new, param_opt_bool(params, "all")?)?;
            Ok(json!({ "written": true }))
        }
        "fs.sed_insert" => {
            let (base, rest) = resolve_write_target(state, params, "path")?;
            authorize_write(state, principal, &rest)?;
            let text = param_str(params, "text")?.into_bytes();
            fsatoms::sed_insert(
                &base,
                &rest,
                param_opt_u32(params, "line")?.unwrap_or(1),
                param_opt_u32(params, "char_offset")?.unwrap_or(0),
                &text,
            )?;
            Ok(json!({ "written": true }))
        }
        "fs.sed_delete" => {
            let (base, rest) = resolve_write_target(state, params, "path")?;
            authorize_write(state, principal, &rest)?;
            fsatoms::sed_delete(
                &base,
                &rest,
                param_opt_u32(params, "line")?.unwrap_or(1),
                param_opt_u32(params, "char_offset")?.unwrap_or(0),
                param_opt_u32(params, "count")?.unwrap_or(1),
            )?;
            Ok(json!({ "written": true }))
        }
        other => Err(unsupported(other)),
    }
}

/// Dispatch the node-shaped atoms: rm, mv, mkdir, rmdir, chmod.
fn fs_node_instruction(
    state: &AppState,
    method: &str,
    principal: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "fs.rm" => {
            let (base, rest) = resolve_write_target(state, params, "path")?;
            authorize_write(state, principal, &rest)?;
            fsatoms::rm(&base, &rest)?;
            Ok(json!({ "removed": true }))
        }
        "fs.mv" => {
            let (base, src) = resolve_write_target(state, params, "src")?;
            let dst = param_relpath(params, "dst")?;
            authorize_write(state, principal, &src)?;
            fsatoms::mv(&base, &src, &dst)?;
            Ok(json!({ "moved": true }))
        }
        "fs.mkdir" => {
            let (base, rest) = resolve_write_target(state, params, "dir")?;
            authorize_write(state, principal, &rest)?;
            fsatoms::mkdir(&base, &rest)?;
            Ok(json!({ "created": true }))
        }
        "fs.rmdir" => {
            let (base, rest) = resolve_write_target(state, params, "dir")?;
            authorize_write(state, principal, &rest)?;
            fsatoms::rmdir(&base, &rest)?;
            Ok(json!({ "removed": true }))
        }
        "fs.chmod" => {
            let (base, rest) = resolve_write_target(state, params, "path")?;
            authorize_write(state, principal, &rest)?;
            fsatoms::chmod(&base, &rest, param_opt_bool(params, "exec")?)?;
            Ok(json!({ "updated": true }))
        }
        other => Err(unsupported(other)),
    }
}

/// Dispatch the copy, touch and truncate atoms.
fn fs_extra_instruction(
    state: &AppState,
    method: &str,
    principal: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "fs.touch" => {
            let (base, rest) = resolve_write_target(state, params, "path")?;
            authorize_write(state, principal, &rest)?;
            fsatoms::touch(&base, &rest)?;
            Ok(json!({ "touched": true }))
        }
        "fs.truncate" => {
            let (base, rest) = resolve_write_target(state, params, "path")?;
            authorize_write(state, principal, &rest)?;
            let size = param_opt_u32(params, "size")?.unwrap_or(0);
            fsatoms::truncate(&base, &rest, u64::from(size))?;
            Ok(json!({ "truncated": true }))
        }
        "fs.cp" => {
            let (base, src) = resolve_write_target(state, params, "src")?;
            let dst = param_relpath(params, "dst")?;
            authorize_write(state, principal, &src)?;
            fsatoms::cp(&base, &src, &dst)?;
            Ok(json!({ "copied": true }))
        }
        other => Err(unsupported(other)),
    }
}

/// Dispatch one authority registration instruction.
#[expect(
    clippy::expect_used,
    reason = "invariant: authority lock is never poisoned"
)]
pub(crate) fn authority_instruction(
    state: &AppState,
    method: &str,
    principal: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "authority.grant" => {
            let scope = param_relpath(params, "scope")?;
            let parent = params
                .get("parent")
                .and_then(Value::as_str)
                .map(RelPath::parse)
                .transpose()?;
            let mut authority = state.authority.lock().expect("authority lock");
            authority.grant(principal, &scope, parent.as_ref())?;
            Ok(json!({ "granted": true }))
        }
        "authority.claim" => {
            let scope = param_relpath(params, "scope")?;
            let mut authority = state.authority.lock().expect("authority lock");
            authority.claim_write(principal, &scope, None)?;
            Ok(json!({ "claimed": true }))
        }
        "authority.release" => {
            let scope = param_relpath(params, "scope")?;
            let mut authority = state.authority.lock().expect("authority lock");
            authority.release(principal, &scope)?;
            Ok(json!({ "released": true }))
        }
        "authority.takeover_write" => {
            let scope = param_relpath(params, "scope")?;
            let mut authority = state.authority.lock().expect("authority lock");
            authority.takeover(principal, &scope);
            Ok(json!({ "taken_over": true }))
        }
        other => Err(unsupported(other)),
    }
}

#[expect(
    clippy::expect_used,
    reason = "invariant: authority lock is never poisoned"
)]
fn authorize_write(state: &AppState, principal: &str, scope: &RelPath) -> Result<(), RpcError> {
    let authority = state.authority.lock().expect("authority lock");
    authority.check_write(principal, scope).map_err(Into::into)
}

fn resolve_write_target(
    state: &AppState,
    params: &Map<String, Value>,
    key: &str,
) -> Result<(std::path::PathBuf, RelPath), RpcError> {
    let name = param_str(params, "name")?;
    let virtual_path = param_relpath(params, key)?;
    let overlay = state.overlay_for(&name)?;
    let (mount, rest) = overlay.top(&virtual_path).map_err(|_| {
        RpcError::new(
            "not_under_mount",
            format!(
                "The path \"{}\" is not under a mounted folder.",
                virtual_path.as_str()
            ),
        )
    })?;
    Ok((mount.source.clone(), rest))
}
