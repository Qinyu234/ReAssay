//! F07：可复原 / 不可比。只回答「字段齐不齐能不能比」，不回答「世界相不相等」。

use reassay::engine::{state_root, Engine};
use reassay::instruction::StoredEvent;
use reassay::projection::{compare, Comparability, Projection};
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
        "reassay-cmp-{tag}-{}-{nanos}-{seq}",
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

#[test]
fn two_complete_chains_are_restorable() {
    let (left_dir, mut left) = temp_engine("left");
    let (right_dir, mut right) = temp_engine("right");
    left.execute(StoredEvent::redirect("x.txt", b"L".to_vec()))
        .unwrap();
    right
        .execute(StoredEvent::redirect("x.txt", b"R".to_vec()))
        .unwrap();
    let verdict = compare(
        &Projection::fold(&left).unwrap(),
        &Projection::fold(&right).unwrap(),
    );
    assert_eq!(verdict, Comparability::Restorable);
    let json = verdict.render_json();
    assert!(json.contains("restorable"));
    assert!(!json.contains("roughly"));
    cleanup(&left_dir);
    cleanup(&right_dir);
}

#[test]
fn broken_sha_on_one_side_lists_missing_bytes() {
    let (left_dir, mut left) = temp_engine("sha-left");
    let (right_dir, mut right) = temp_engine("sha-right");
    left.execute(StoredEvent::redirect("a.txt", b"ok".to_vec()))
        .unwrap();
    right
        .execute(StoredEvent::redirect("a.txt", b"ok".to_vec()))
        .unwrap();
    let mut left_p = Projection::fold(&left).unwrap();
    let right_p = Projection::fold(&right).unwrap();
    left_p.contents[0].sha256 = "0".repeat(64);
    match compare(&left_p, &right_p) {
        Comparability::Incomparable { missing } => {
            assert!(
                missing.iter().any(|m| m == "left.contents.a.txt.bytes"),
                "missing={missing:?}"
            );
        }
        Comparability::Restorable => panic!("must not paper over sha/bytes disagreement"),
    }
    cleanup(&left_dir);
    cleanup(&right_dir);
}
