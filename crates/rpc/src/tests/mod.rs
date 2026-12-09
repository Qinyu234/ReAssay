pub(crate) mod read;
pub(crate) mod write;

pub(crate) use reassay_hlc::Hlc;
pub(crate) use reassay_provider::{OllamaClient, DEFAULT_MODEL};
pub(crate) use reassay_store::{MountRow, Store};
pub(crate) use serde_json::{json, Value};

pub(crate) use crate::state::AppState;
pub(crate) use crate::wire::handle_body;

fn state() -> AppState {
    AppState::new(Store::open_memory().unwrap(), "t0ken".to_string())
}

fn block_on(future: impl std::future::Future<Output = Value>) -> Value {
    tokio::runtime::Builder::new_current_thread()
        .enable_all()
        .build()
        .expect("runtime")
        .block_on(future)
}

fn body(state: &AppState, method: &str, params: Value) -> Value {
    let request = json!({ "jsonrpc": "2.0", "id": 1, "method": method, "params": params });
    block_on(handle_body(state, &request.to_string()))
}

fn scratch(tag: &str) -> std::path::PathBuf {
    let stamp = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap()
        .as_nanos();
    let dir = std::env::temp_dir().join(format!("reassay-rpc-{tag}-{stamp}"));
    std::fs::create_dir_all(&dir).unwrap();
    dir
}

/// A workspace whose root is mounted on a real directory on disk.
fn mounted(state: &AppState, root: &std::path::Path) -> String {
    let name = "w".to_string();
    let reply = body(state, "workspace.create", json!({ "name": name }));
    assert_eq!(reply["result"]["workspace"], "w");
    let reply = body(
        state,
        "workspace.mount",
        json!({ "name": name, "virtual_path": "", "source_path": root.to_str().unwrap() }),
    );
    assert_eq!(reply["result"]["mount_path"], "", "mount failed: {reply}");
    name
}
