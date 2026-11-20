//! F06 唯一可证伪验收：冷启动续跑。
//!
//! 跑一段 → 杀进程（只留链）→ 新进程渲染 `model --json` → **只用投影里的字节**
//! 装回世界并继续下一步 → 最终世界与单进程跑到底逐字节相同。

use reassay::engine::{state_root, Engine};
use reassay::instruction::StoredEvent;
use reassay::projection::{contents_from_json, Projection};
use reassay::trial::PathBytes;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{SystemTime, UNIX_EPOCH};

static NEXT: AtomicU64 = AtomicU64::new(0);

fn temp_engine(tag: &str) -> (PathBuf, Engine) {
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos())
        .unwrap_or(0);
    let seq = NEXT.fetch_add(1, Ordering::Relaxed);
    let dir = std::env::temp_dir().join(format!(
        "reassay-cold-{tag}-{}-{nanos}-{seq}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&dir);
    if let Ok(state) = state_root(&dir) {
        let _ = std::fs::remove_dir_all(state);
    }
    std::fs::create_dir_all(&dir).unwrap();
    let engine = Engine::open_as(&dir, reassay::user::UserId::local()).unwrap();
    (dir, engine)
}

fn cleanup(dir: &Path) {
    let _ = std::fs::remove_dir_all(dir);
    if let Ok(state) = state_root(dir) {
        let _ = std::fs::remove_dir_all(state);
    }
}

fn script() -> Vec<StoredEvent> {
    vec![
        StoredEvent::redirect("a.txt", b"one".to_vec()),
        StoredEvent::append_redirect("a.txt", b"-two".to_vec()),
        StoredEvent::cp("a.txt", "b.txt"),
        StoredEvent::redirect("c.txt", b"three".to_vec()),
    ]
}

/// 清空工作区文件，保留状态根（链）。模拟「杀进程、只留链」。
fn wipe_workspace_keep_chain(engine: &Engine) {
    for path in engine.workspace().list().unwrap() {
        engine.workspace().remove(&path).unwrap();
    }
}

#[test]
fn cold_start_resume_matches_single_process() {
    // 对照：单进程跑完全部步骤。
    let (full_dir, mut full) = temp_engine("full");
    for command in script() {
        full.execute(command).unwrap();
    }
    let expected: PathBytes = full.workspace().snapshot().unwrap();
    cleanup(&full_dir);

    // 冷路径：只跑前两步，再「杀死」、只留链。
    let (cold_dir, mut cold) = temp_engine("cold");
    let prefix = script();
    cold.execute(prefix[0].clone()).unwrap();
    cold.execute(prefix[1].clone()).unwrap();

    // 新进程视角：只凭链 fold 出投影，再序列化成 `--json`（机器读）。
    let projection = Projection::fold(&cold).unwrap();
    let json = projection.render_json();
    wipe_workspace_keep_chain(&cold);
    drop(cold);

    // 新进程：重开同一根（链仍在），只用 JSON 投影装回世界，不调用 reconstruct。
    let mut resumed = Engine::open_as(&cold_dir, reassay::user::UserId::local()).unwrap();
    wipe_workspace_keep_chain(&resumed);
    let from_projection = contents_from_json(&json).unwrap();
    assert_eq!(
        from_projection.get("a.txt").map(Vec::as_slice),
        Some(b"one-two".as_slice()),
        "projection must carry full bytes, not a truncated hash"
    );
    for (path, bytes) in &from_projection {
        resumed.workspace().write_bytes(path, bytes).unwrap();
    }

    // 只用投影恢复后的世界继续后半段。
    resumed.execute(prefix[2].clone()).unwrap();
    resumed.execute(prefix[3].clone()).unwrap();
    let got: PathBytes = resumed.workspace().snapshot().unwrap();
    assert_eq!(got, expected);
    cleanup(&cold_dir);
}

#[test]
fn cold_start_materialize_api_matches_single_process() {
    let (full_dir, mut full) = temp_engine("full-api");
    for command in script() {
        full.execute(command).unwrap();
    }
    let expected: PathBytes = full.workspace().snapshot().unwrap();
    cleanup(&full_dir);

    let (cold_dir, mut cold) = temp_engine("cold-api");
    let prefix = script();
    for command in prefix.iter().take(2) {
        cold.execute(command.clone()).unwrap();
    }
    let projection = Projection::fold(&cold).unwrap();
    wipe_workspace_keep_chain(&cold);
    projection.materialize_into(&cold).unwrap();
    for command in prefix.iter().skip(2) {
        cold.execute(command.clone()).unwrap();
    }
    let got: PathBytes = cold.workspace().snapshot().unwrap();
    assert_eq!(got, expected);
    cleanup(&cold_dir);
}
