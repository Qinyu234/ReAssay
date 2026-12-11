pub(crate) mod read_context;
pub(crate) mod read_fs;
pub(crate) mod read_session;
pub(crate) mod read_workspace;
pub(crate) mod write;

pub(crate) use reassay_hlc::Hlc;
pub(crate) use reassay_provider::{OllamaClient, DEFAULT_MODEL};
pub(crate) use reassay_store::{MountRow, Store};
pub(crate) use serde_json::{json, Value};

pub(crate) use crate::state::AppState;
pub(crate) use crate::wire::handle_body;

fn state() -> AppState {
    AppState::new_with_clock(Store::open_memory().unwrap(), "t0ken".to_string(), || 1_000)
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

use reassay_test_support::{ScratchDir, TempDir};

fn scratch(tag: &str) -> ScratchDir {
    TempDir::new(&format!("reassay-rpc-{tag}"))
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

fn stub_pong_server() -> String {
    use std::io::{Read, Write};
    use std::net::TcpListener;
    let listener = TcpListener::bind("127.0.0.1:0").unwrap();
    let addr = listener.local_addr().unwrap();
    std::thread::spawn(move || {
        if let Ok((mut socket, _)) = listener.accept() {
            let mut buffer = [0u8; 4096];
            let _ = socket.read(&mut buffer);
            let body = "{\"message\":{\"role\":\"assistant\",\"content\":\"pong\"},\
                 \"done_reason\":\"stop\",\"eval_count\":1}";
            let head = format!(
                "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n\
                 Content-Length: {}\r\nConnection: close\r\n\r\n",
                body.len()
            );
            let _ = socket.write_all(head.as_bytes());
            let _ = socket.write_all(body.as_bytes());
        }
    });
    format!("http://{addr}")
}
