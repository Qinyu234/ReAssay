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
    assert_eq!(rows, vec![trace(10, 0), trace(11, 0)]);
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
    assert!(
        matches!(update.unwrap_err(), rusqlite::Error::SqliteFailure(..)),
        "UPDATE must abort"
    );
    let delete = store.conn.execute("DELETE FROM traces", []);
    assert!(
        matches!(delete.unwrap_err(), rusqlite::Error::SqliteFailure(..)),
        "DELETE must abort"
    );
    assert_eq!(store.count_traces().unwrap(), 1);
}

#[test]
fn duplicate_trace_id_is_rejected() {
    let store = Store::open_memory().unwrap();
    store.append_trace(&trace(1, 0)).unwrap();
    let error = store.append_trace(&trace(1, 0)).unwrap_err();
    assert!(matches!(error, StoreError::Sql(_)));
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
    let mounts = store.list_mounts("wp1").unwrap();
    assert_eq!(
        mounts,
        vec![MountRow {
            workspace_id: "wp1".to_string(),
            mount_path: "a".to_string(),
            source_root: "/src/a".to_string(),
            snapshot_id: None,
        }]
    );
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
    let error = store.create_workspace("wp2", "main", hlc).unwrap_err();
    assert!(matches!(error, StoreError::Sql(_)));
}

#[test]
fn repeated_content_rows_are_stored_once() {
    let store = Store::open_memory().unwrap();
    store.insert_tree(&[7u8; 32], "[]").unwrap();
    store.insert_tree(&[7u8; 32], "[]").unwrap();
    store.insert_blob(&[9u8; 32], 12).unwrap();
    store.insert_blob(&[9u8; 32], 12).unwrap();
    let trees: Vec<(Vec<u8>, String)> = store
        .conn
        .prepare("SELECT tree_id, entries_json FROM trees")
        .unwrap()
        .query_map([], |row| Ok((row.get(0)?, row.get(1)?)))
        .unwrap()
        .collect::<Result<_, _>>()
        .unwrap();
    let blobs: Vec<(Vec<u8>, i64, i64)> = store
        .conn
        .prepare("SELECT blob_id, raw_size, stored_size FROM blobs")
        .unwrap()
        .query_map([], |row| Ok((row.get(0)?, row.get(1)?, row.get(2)?)))
        .unwrap()
        .collect::<Result<_, _>>()
        .unwrap();
    assert_eq!(trees, vec![(vec![7u8; 32], "[]".to_string())]);
    assert_eq!(blobs, vec![(vec![9u8; 32], 12, 12)]);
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
    let expected = MountRow {
        workspace_id: "wp1".to_string(),
        mount_path: "a".to_string(),
        source_root: "/src/a".to_string(),
        snapshot_id: snapshot,
    };
    assert_eq!(rows, vec![expected]);
}

#[test]
fn trace_id_round_trips_bytes() {
    let store = Store::open_memory().unwrap();
    let mut row = trace(1, 0);
    row.trace_id = [42u8; 16];
    store.append_trace(&row).unwrap();
    let rows = store.read_traces(10, None).unwrap();
    assert_eq!(rows, vec![row]);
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
    let error = store
        .conn
        .execute("UPDATE snapshots SET workspace_id = 'other'", [])
        .unwrap_err();
    assert!(matches!(error, rusqlite::Error::SqliteFailure(..)));
}

#[test]
fn contexts_append_list_and_archive_without_rewriting_events() {
    let store = Store::open_memory().unwrap();
    store.insert_context("c1", "local/a").unwrap();
    store.insert_context("c0", "local/b").unwrap();
    store
        .append_context_event("c1", 0, "user", "first")
        .unwrap();
    store
        .append_context_event("c1", 1, "assistant", "second")
        .unwrap();
    store
        .append_context_event("c0", 0, "note", "other")
        .unwrap();

    let events = store.read_context_events("c1").unwrap();
    assert_eq!(events.len(), 2);
    assert_eq!(events[0].seq, 0);
    assert_eq!(events[0].kind, "user");
    assert_eq!(events[0].payload, "first");
    assert_eq!(events[1].seq, 1);
    assert_eq!(events[1].kind, "assistant");
    assert_eq!(events[1].payload, "second");

    let listed = store.list_contexts().unwrap();
    assert_eq!(listed.len(), 2);
    assert_eq!(listed[0].id, "c0");
    assert_eq!(listed[0].model_spec, "local/b");
    assert!(!listed[0].archived);
    assert_eq!(listed[1].id, "c1");
    assert!(!listed[1].archived);

    store.set_context_archived("c1", true).unwrap();
    let listed = store.list_contexts().unwrap();
    assert!(listed[1].archived);
    assert_eq!(store.read_context_events("c1").unwrap().len(), 2);
    store.set_context_archived("c1", false).unwrap();
    assert!(!store.list_contexts().unwrap()[1].archived);
}

#[test]
fn sessions_append_list_and_archive_without_rewriting_messages() {
    let store = Store::open_memory().unwrap();
    let hlc = Hlc {
        wall_ms: 3,
        counter: 4,
    };
    store.insert_session("s1", "model-a", hlc).unwrap();
    store.insert_session("s0", "model-b", hlc).unwrap();
    store
        .append_session_message("s1", 0, "user", "question")
        .unwrap();
    store
        .append_session_message("s1", 1, "assistant", "answer")
        .unwrap();
    store
        .append_session_message("s0", 0, "system", "other")
        .unwrap();

    let messages = store.read_session_messages("s1").unwrap();
    assert_eq!(messages.len(), 2);
    assert_eq!(messages[0].seq, 0);
    assert_eq!(messages[0].role, "user");
    assert_eq!(messages[0].payload, "question");
    assert_eq!(messages[1].seq, 1);
    assert_eq!(messages[1].role, "assistant");
    assert_eq!(messages[1].payload, "answer");

    let listed = store.list_sessions().unwrap();
    assert_eq!(listed.len(), 2);
    assert_eq!(listed[0].id, "s0");
    assert_eq!(listed[0].model, "model-b");
    assert!(!listed[0].archived);
    assert_eq!(listed[1].id, "s1");
    assert!(!listed[1].archived);

    store.set_session_archived("s1", true).unwrap();
    assert!(store.list_sessions().unwrap()[1].archived);
    assert_eq!(store.read_session_messages("s1").unwrap().len(), 2);
    store.set_session_archived("s1", false).unwrap();
    assert!(!store.list_sessions().unwrap()[1].archived);
}

#[test]
fn workspaces_are_listed_with_id_and_name_ordered_by_name() {
    let store = Store::open_memory().unwrap();
    let hlc = Hlc::starting_at(1);
    store.create_workspace("w-z", "zeta", hlc).unwrap();
    store.create_workspace("w-a", "alpha", hlc).unwrap();

    let listed = store.list_workspaces().unwrap();
    assert_eq!(
        listed,
        vec![
            ("w-a".to_string(), "alpha".to_string()),
            ("w-z".to_string(), "zeta".to_string()),
        ]
    );
}

#[test]
fn latest_hlc_returns_the_greatest_wall_and_counter() {
    let store = Store::open_memory().unwrap();
    assert_eq!(store.latest_hlc().unwrap(), None);
    let mut row = trace(7, 9);
    row.trace_id = [1; 16];
    store.append_trace(&row).unwrap();
    let mut later_counter = trace(7, 10);
    later_counter.trace_id = [2; 16];
    store.append_trace(&later_counter).unwrap();
    let mut earlier = trace(6, 99);
    earlier.trace_id = [3; 16];
    store.append_trace(&earlier).unwrap();

    assert_eq!(
        store.latest_hlc().unwrap(),
        Some(Hlc {
            wall_ms: 7,
            counter: 10,
        })
    );
}

#[test]
fn read_trace_returns_the_requested_row_or_none() {
    let store = Store::open_memory().unwrap();
    let mut row = trace(5, 6);
    row.trace_id = [42; 16];
    row.input_snapshot = Some([1; 32]);
    row.output_snapshot = Some([2; 32]);
    row.status = "rejected".to_string();
    row.error_code = Some("invalid_path".to_string());
    store.append_trace(&row).unwrap();

    let found = store.read_trace(&[42; 16]).unwrap().unwrap();
    assert_eq!(found.trace_id, [42; 16]);
    assert_eq!(found.hlc, row.hlc);
    assert_eq!(found.instruction, "cat");
    assert_eq!(found.principal, "model");
    assert_eq!(found.input_snapshot, Some([1; 32]));
    assert_eq!(found.output_snapshot, Some([2; 32]));
    assert_eq!(found.status, "rejected");
    assert_eq!(found.error_code, Some("invalid_path".to_string()));
    assert!(store.read_trace(&[99; 16]).unwrap().is_none());
}

#[test]
fn store_debug_is_stable() {
    let store = Store::open_memory().unwrap();
    let first = format!("{store:?}").into_bytes();
    let second = format!("{store:?}").into_bytes();
    assert_eq!(first, second, "two outputs must match byte-for-byte");
    assert_eq!(first, b"Store".to_vec());
}

#[test]
fn error_display_is_not_empty_and_names_the_failure_kind() {
    let sql = StoreError::Sql(rusqlite::Error::QueryReturnedNoRows);
    assert!(format!("{sql}").contains("metadata database"));
    let corrupt = StoreError::Corrupt("bad row");
    assert!(format!("{corrupt}").contains("metadata record"));
}
