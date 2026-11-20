//! ROADMAP「排期中」三项验收：CAS + objects-grep、tool_map、影子增量 cache。

use reassay::engine::Engine;
use reassay::external::Shadow;
use reassay::instruction::StoredEvent;
use reassay::search::{grep_objects, GrepOptions};
use reassay::tool_map;
use std::fs;
use std::time::{SystemTime, UNIX_EPOCH};

fn temp_root(label: &str) -> std::path::PathBuf {
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap()
        .as_nanos();
    let dir = std::env::temp_dir().join(format!("reassay-{label}-{nanos}"));
    fs::create_dir_all(&dir).unwrap();
    dir
}

#[test]
fn green_cas_shared_blob_and_objects_grep() {
    let dir = temp_root("cas");
    let mut engine = Engine::open_as(&dir, reassay::user::UserId::local()).unwrap();
    engine
        .execute(StoredEvent::redirect(
            "a.txt",
            b"one\nneedle line\n".to_vec(),
        ))
        .unwrap();
    engine
        .execute(StoredEvent::redirect(
            "b.txt",
            b"one\nneedle line\n".to_vec(),
        ))
        .unwrap();
    let store = engine.objects();
    assert_eq!(store.list_digests().unwrap().len(), 1);
    let hits = grep_objects(
        &store,
        "needle",
        GrepOptions {
            ignore_case: false,
            line_numbers: true,
            invert: false,
        },
    )
    .unwrap();
    assert!(hits.len() >= 1);
    assert!(hits.iter().any(|h| h.path == "a.txt" || h.path == "b.txt"));
    let state = engine.state_dir().to_path_buf();
    let _ = fs::remove_dir_all(&dir);
    let _ = fs::remove_dir_all(state);
}

#[test]
fn green_tool_map_records_merged_seqs() {
    let dir = temp_root("toolmap");
    let engine = Engine::open_as(&dir, reassay::user::UserId::local()).unwrap();
    let state = engine.state_dir().to_path_buf();
    tool_map::record(&state, "git", &["status".into()], &[42]).unwrap();
    let row = tool_map::tool_for_seq(&state, 42).unwrap().unwrap();
    assert_eq!(row.tool, "git");
    let _ = fs::remove_dir_all(&dir);
    let _ = fs::remove_dir_all(state);
}

#[test]
fn green_shadow_second_materialize_skips_unchanged_cache() {
    let dir = temp_root("shadow");
    let mut engine = Engine::open_as(&dir, reassay::user::UserId::local()).unwrap();
    engine
        .execute(StoredEvent::redirect("big.txt", vec![b'x'; 4096]))
        .unwrap();
    let parent = engine.state_dir().join("shadow");
    let (_s1, first) = Shadow::materialize_with_stats(engine.workspace(), &parent).unwrap();
    drop(_s1);
    assert!(first.cache_bytes_written >= 4096);
    let (_s2, second) = Shadow::materialize_with_stats(engine.workspace(), &parent).unwrap();
    drop(_s2);
    assert_eq!(second.cache_files_written, 0);
    assert_eq!(second.cache_bytes_written, 0);
    let state = engine.state_dir().to_path_buf();
    let _ = fs::remove_dir_all(&dir);
    let _ = fs::remove_dir_all(state);
}
