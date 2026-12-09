use super::*;

#[test]
fn error_codes_are_typed() {
    let sql = StoreError::Sql(rusqlite::Error::QueryReturnedNoRows);
    assert_eq!(sql.code(), "io");
    let corrupt = StoreError::Corrupt("missing row");
    assert_eq!(corrupt.code(), "corrupt");
}

fn trace(wall: u64, counter: u32) -> TraceRow {
    TraceRow {
        trace_id: [wall as u8; 16],
        hlc: Hlc {
            wall_ms: wall,
            counter,
        },
        instruction: "cat".to_string(),
        principal: "model".to_string(),
        input_snapshot: None,
        output_snapshot: None,
        status: "ok".to_string(),
        error_code: None,
    }
}

#[test]
fn traces_round_trip_in_order() {
    let store = Store::open_memory().unwrap();
    store.append_trace(&trace(10, 0)).unwrap();
    store.append_trace(&trace(11, 0)).unwrap();
    let rows = store.read_traces(10, None).unwrap();
    assert_eq!(rows.len(), 2);
    assert_eq!(rows[0].hlc.wall_ms, 10);
    assert_eq!(store.count_traces().unwrap(), 2);
}

#[test]
fn pagination_is_keyset_based() {
    let store = Store::open_memory().unwrap();
    for wall in 1..=5 {
        store.append_trace(&trace(wall, 0)).unwrap();
    }
    let first = store.read_traces(2, None).unwrap();
    assert_eq!(first.len(), 2);
    let second = store.read_traces(2, Some(first[1].hlc)).unwrap();
    assert_eq!(second[0].hlc.wall_ms, 3);
}

#[test]
fn traces_are_append_only_at_the_database_layer() {
    let store = Store::open_memory().unwrap();
    store.append_trace(&trace(1, 0)).unwrap();
    let update = store
        .conn
        .execute("UPDATE traces SET status = 'failed'", []);
    assert!(update.is_err(), "UPDATE must abort");
    let delete = store.conn.execute("DELETE FROM traces", []);
    assert!(delete.is_err(), "DELETE must abort");
    assert_eq!(store.count_traces().unwrap(), 1);
}

#[test]
fn duplicate_trace_id_is_rejected() {
    let store = Store::open_memory().unwrap();
    store.append_trace(&trace(1, 0)).unwrap();
    assert!(store.append_trace(&trace(1, 0)).is_err());
}

#[test]
fn workspace_and_mounts_round_trip() {
    let store = Store::open_memory().unwrap();
    store
        .create_workspace(
            "wp1",
            "main",
            Hlc {
                wall_ms: 1,
                counter: 0,
            },
        )
        .unwrap();
    assert_eq!(
        store.workspace_id_by_name("main").unwrap().as_deref(),
        Some("wp1")
    );
    store
        .put_mount(&MountRow {
            workspace_id: "wp1".to_string(),
            mount_path: "a".to_string(),
            source_root: "/src/a".to_string(),
            snapshot_id: None,
        })
        .unwrap();
    assert_eq!(store.list_mounts("wp1").unwrap().len(), 1);
    assert!(store.remove_mount("wp1", "a").unwrap());
    assert_eq!(store.list_mounts("wp1").unwrap(), [] as [MountRow; 0]);
}

#[test]
fn duplicate_workspace_name_is_rejected() {
    let store = Store::open_memory().unwrap();
    let hlc = Hlc {
        wall_ms: 1,
        counter: 0,
    };
    store.create_workspace("wp1", "main", hlc).unwrap();
    assert!(store.create_workspace("wp2", "main", hlc).is_err());
}

#[test]
fn repeated_content_rows_are_stored_once() {
    let store = Store::open_memory().unwrap();
    store.insert_tree(&[7u8; 32], "[]").unwrap();
    store.insert_tree(&[7u8; 32], "[]").unwrap();
    store.insert_blob(&[9u8; 32], 12).unwrap();
    store.insert_blob(&[9u8; 32], 12).unwrap();
    let trees: i64 = store
        .conn
        .query_row("SELECT COUNT(*) FROM trees", [], |row| row.get(0))
        .unwrap();
    let blobs: i64 = store
        .conn
        .query_row("SELECT COUNT(*) FROM blobs", [], |row| row.get(0))
        .unwrap();
    assert_eq!(trees, 1);
    assert_eq!(blobs, 1);
}

#[test]
fn remove_mount_missing_returns_false() {
    let store = Store::open_memory().unwrap();
    store
        .create_workspace(
            "wp1",
            "main",
            Hlc {
                wall_ms: 1,
                counter: 0,
            },
        )
        .unwrap();
    assert!(!store.remove_mount("wp1", "nope").unwrap());
    store
        .put_mount(&MountRow {
            workspace_id: "wp1".to_string(),
            mount_path: "a".to_string(),
            source_root: "/src/a".to_string(),
            snapshot_id: Some([5u8; 32]),
        })
        .unwrap();
    assert!(store.remove_mount("wp1", "a").unwrap());
    assert!(!store.remove_mount("wp1", "a").unwrap());
}

#[test]
fn mount_snapshot_round_trips_bytes() {
    let store = Store::open_memory().unwrap();
    store
        .create_workspace(
            "wp1",
            "main",
            Hlc {
                wall_ms: 1,
                counter: 0,
            },
        )
        .unwrap();
    let snapshot = Some([5u8; 32]);
    store
        .put_mount(&MountRow {
            workspace_id: "wp1".to_string(),
            mount_path: "a".to_string(),
            source_root: "/src/a".to_string(),
            snapshot_id: snapshot,
        })
        .unwrap();
    let rows = store.list_mounts("wp1").unwrap();
    assert_eq!(rows[0].snapshot_id, snapshot);
}

#[test]
fn trace_id_round_trips_bytes() {
    let store = Store::open_memory().unwrap();
    let mut row = trace(1, 0);
    row.trace_id = [42u8; 16];
    store.append_trace(&row).unwrap();
    let rows = store.read_traces(10, None).unwrap();
    assert_eq!(rows[0].trace_id, [42u8; 16]);
}

#[test]
fn snapshots_cannot_be_rewritten() {
    let store = Store::open_memory().unwrap();
    store
        .insert_snapshot(&SnapshotRow {
            snapshot_id: [3u8; 32],
            workspace_id: "wp1".to_string(),
            parent: None,
            root_tree: [7u8; 32],
            hlc: Hlc {
                wall_ms: 1,
                counter: 0,
            },
        })
        .unwrap();
    assert!(store
        .conn
        .execute("UPDATE snapshots SET workspace_id = 'other'", [])
        .is_err());
}
