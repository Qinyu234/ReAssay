//! 两条差分等价：**重放**与**撤销**都必须和「真的执行过」逐字节一致。
//!
//! 这不是另一种撤销测试，而是在验一句话：日志等价保留了全部信息。如果重放出来的
//! 世界和执行出来的世界不一样，那链就不是真相，只是记录。
//!
//! 只用公开 API（`Engine::open` + `reconstruct_at`），不碰 `#[cfg(test)]` 的内部构造器。

use reassay::engine::{state_root, Engine};
use reassay::instruction::StoredEvent;
use reassay::kernel::timetravel::reconstruct_at;
use reassay::trial::PathBytes;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{SystemTime, UNIX_EPOCH};

static NEXT: AtomicU64 = AtomicU64::new(0);

/// 每个引擎一个**全新**目录：状态根是 `<dir>.reassay`（世界外），复用目录会把
/// 上一次的前像带过来。
fn temp_engine(tag: &str) -> (PathBuf, Engine) {
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos())
        .unwrap_or(0);
    let seq = NEXT.fetch_add(1, Ordering::Relaxed);
    let dir = std::env::temp_dir().join(format!(
        "reassay-{tag}-{}-{nanos}-{seq}",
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

/// 一条脚本：写、追加、复制、改名，四步各留下不同的世界形状。
fn script() -> Vec<StoredEvent> {
    vec![
        StoredEvent::redirect("a.txt", b"one".to_vec()),
        StoredEvent::append_redirect("a.txt", b"two".to_vec()),
        StoredEvent::cp("a.txt", "b.txt"),
        StoredEvent::mv("b.txt", "c.txt"),
    ]
}

#[test]
fn prefix_replay_equals_the_live_world() {
    // 先在一条链上跑完整脚本，拿到每一步真实的 seq。
    let (full_dir, mut full) = temp_engine("replay-full");
    let mut seqs = Vec::new();
    for command in script() {
        seqs.push(full.execute(command).unwrap());
    }

    for n in 1..=seqs.len() {
        // 另一个引擎只跑前 n 步：它现在世界就是「执行出来」的那个。
        let (live_dir, mut live) = temp_engine(&format!("live-{n}"));
        for command in script().into_iter().take(n) {
            live.execute(command).unwrap();
        }
        let live_world: PathBytes = live.workspace().snapshot().unwrap();
        // 同一个前缀，按 seq 从链上重放出来。
        let replayed: PathBytes = reconstruct_at(full.state_dir(), Some(seqs[n - 1])).unwrap();
        assert_eq!(replayed, live_world, "prefix n={n} (seq {})", seqs[n - 1]);
        cleanup(&live_dir);
    }
    cleanup(&full_dir);
}

#[test]
fn undo_equals_replay_of_the_previous_prefix() {
    let (dir, mut engine) = temp_engine("undo");
    let mut seqs = Vec::new();
    for command in script() {
        seqs.push(engine.execute(command).unwrap());
    }

    // 从最后一步往前撤：每撤一步，世界应当等于「重放到前一步」。
    for n in (1..=seqs.len()).rev() {
        engine.undo(seqs[n - 1]).unwrap();
        let expected: PathBytes = if n == 1 {
            PathBytes::new()
        } else {
            reconstruct_at(engine.state_dir(), Some(seqs[n - 2])).unwrap()
        };
        assert_eq!(
            engine.workspace().snapshot().unwrap(),
            expected,
            "after undoing step {n} (seq {})",
            seqs[n - 1]
        );
    }
    assert!(
        engine.workspace().snapshot().unwrap().is_empty(),
        "undoing every step must leave nothing behind"
    );
    cleanup(&dir);
}

#[test]
fn replay_of_an_empty_log_is_an_empty_world() {
    let (dir, _engine) = temp_engine("empty");
    let replayed: PathBytes = reconstruct_at(state_root(&dir).unwrap(), None).unwrap();
    assert!(
        replayed.is_empty(),
        "an empty log replays to an empty world"
    );
    cleanup(&dir);
}
