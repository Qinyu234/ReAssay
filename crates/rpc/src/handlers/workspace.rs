use reassay_store::MountRow;
use reassay_workspace::{validate_source, MountSpec, Overlay};
use serde_json::{json, Map, Value};

use crate::params::{param_relpath, param_str};
use crate::state::{AppState, RpcError};

use super::unsupported;

pub(super) fn workspace_instruction(
    state: &AppState,
    method: &str,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    match method {
        "workspace.create" => workspace_create_instruction(state, params),
        "workspace.list" => workspace_list_instruction(state, params),
        "workspace.open" => workspace_open_instruction(state, params),
        "workspace.refresh" => workspace_refresh_instruction(state, params),
        "workspace.mount" | "workspace.unmount" | "workspace.resolve" => {
            workspace_mount_instruction(state, method, params)
        }
        other => Err(unsupported(other)),
    }
}

#[expect(clippy::expect_used, reason = "invariant: store lock; overlays lock")]
fn workspace_create_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let name = param_str(params, "name")?;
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

fn workspace_list_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let name = param_str(params, "name")?;
    let mounts = state.mount_specs(&name)?;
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

fn workspace_open_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let name = param_str(params, "name")?;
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

fn workspace_refresh_instruction(
    state: &AppState,
    params: &Map<String, Value>,
) -> Result<Value, RpcError> {
    let name = param_str(params, "name")?;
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

#[expect(
    clippy::expect_used,
    reason = "invariant: store lock; overlays lock; store lock; overlays lock"
)]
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
