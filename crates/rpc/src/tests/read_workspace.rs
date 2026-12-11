use super::*;

#[test]
fn unknown_method_is_unsupported_and_recorded() {
    let state = state();
    let reply = body(&state, "nope", json!({}));
    assert_eq!(reply["error"]["data"]["code"], "unsupported");
    let traces = state.store.lock().unwrap().read_traces(10, None).unwrap();
    assert_eq!(traces.len(), 1);
    assert_eq!(traces[0].status, "rejected");
}

#[test]
fn open_returns_mounted_sources() {
    let state = state();
    let root = scratch("open");
    let name = mounted(&state, &root);
    let reply = body(&state, "workspace.open", json!({ "name": name }));
    let mounts = reply["result"]["mounts"].as_array().unwrap();
    assert_eq!(mounts.len(), 1);
    assert_eq!(mounts[0]["mount_path"], "");
}

#[test]
fn open_absent_workspace_is_not_found() {
    let state = state();
    let reply = body(&state, "workspace.open", json!({ "name": "absent" }));
    assert_eq!(reply["error"]["data"]["code"], "not_found");
}

#[test]
fn refresh_rebuilds_overlay_from_persisted_mounts() {
    let state = state();
    let root = scratch("refresh");
    let name = mounted(&state, &root);
    state.overlays.lock().unwrap().remove(&name);

    let reply = body(&state, "workspace.refresh", json!({ "name": name }));
    assert_eq!(reply["result"]["mounts"].as_array().unwrap().len(), 1);

    let resolve = body(
        &state,
        "workspace.resolve",
        json!({ "name": name, "virtual_path": "" }),
    );
    assert!(resolve["result"]["mount_path"].is_string());
}

#[test]
fn startup_loads_persisted_workspace_mounts() {
    let store = Store::open_memory().unwrap();
    let root = scratch("reload");
    store
        .create_workspace(
            "w",
            "w",
            Hlc {
                wall_ms: 1,
                counter: 0,
            },
        )
        .unwrap();
    store
        .put_mount(&MountRow {
            workspace_id: "w".into(),
            mount_path: String::new(),
            source_root: root.to_string_lossy().into(),
            snapshot_id: None,
        })
        .unwrap();

    let state = AppState::new_with_clock(store, "t".into(), || 1_000);
    let reply = body(&state, "workspace.open", json!({ "name": "w" }));
    assert_eq!(reply["result"]["mounts"].as_array().unwrap().len(), 1);
}

#[test]
fn every_call_records_one_trace() {
    let state = state();
    let _ = body(&state, "workspace.create", json!({ "name": "w" }));
    let _ = body(&state, "workspace.list", json!({ "name": "w" }));
    assert_eq!(state.store.lock().unwrap().count_traces().unwrap(), 2);
}

#[test]
fn missing_workspace_is_not_found() {
    let state = state();
    let reply = body(&state, "workspace.list", json!({ "name": "absent" }));
    assert_eq!(reply["error"]["data"]["code"], "not_found");
}

#[test]
fn bad_virtual_path_is_rejected() {
    let state = state();
    let reply = body(
        &state,
        "workspace.resolve",
        json!({ "name": "w", "virtual_path": "../etc" }),
    );
    assert_eq!(reply["error"]["data"]["code"], "invalid_path");
}

#[test]
fn parse_error_is_reported() {
    let state = state();
    let reply = block_on(handle_body(&state, "{not json"));
    assert_eq!(reply["error"]["code"], -32700);
}

#[test]
fn missing_method_is_rejected() {
    let state = state();
    let reply = block_on(handle_body(&state, r#"{"jsonrpc":"2.0","id":3}"#));
    assert_eq!(reply["error"]["data"]["code"], "invalid_instruction");
}

#[test]
fn params_must_be_an_object() {
    let state = state();
    let reply = block_on(handle_body(
        &state,
        r#"{"jsonrpc":"2.0","id":3,"method":"x","params":[]}"#,
    ));
    assert_eq!(reply["error"]["data"]["code"], "invalid_instruction");
}

#[test]
fn trace_ids_are_unique_across_calls() {
    let state = state();
    for _ in 0..50 {
        let _ = body(&state, "workspace.list", json!({ "name": "absent" }));
    }
    let traces = state.store.lock().unwrap().read_traces(200, None).unwrap();
    assert_eq!(traces.len(), 50);
    let mut ids: Vec<[u8; 16]> = traces.iter().map(|row| row.trace_id).collect();
    ids.sort_unstable();
    ids.dedup();
    assert_eq!(ids.len(), 50, "trace ids must not collide");
}

#[test]
fn unmount_removes_only_the_named_mount() {
    let state = state();
    let root = scratch("unmount");
    std::fs::create_dir_all(root.join("src")).unwrap();
    std::fs::write(root.join("src").join("m.rs"), "fn main() {}\n").unwrap();
    let name = "w".to_string();
    body(&state, "workspace.create", json!({ "name": name }));
    let mount_reply = body(
        &state,
        "workspace.mount",
        json!({
            "name": name,
            "virtual_path": "src",
            "source_path": root.join("src").to_str().unwrap()
        }),
    );
    assert_eq!(mount_reply["result"]["mount_path"], "src", "{mount_reply}");

    let resolved = body(
        &state,
        "workspace.resolve",
        json!({ "name": name, "virtual_path": "src/m.rs" }),
    );
    assert_eq!(resolved["result"]["mount_path"], "src");
    assert_eq!(resolved["result"]["relative"], "m.rs");

    let listed = body(&state, "workspace.list", json!({ "name": name }));
    assert_eq!(listed["result"]["mounts"].as_array().unwrap().len(), 1);

    let removed = body(
        &state,
        "workspace.unmount",
        json!({ "name": name, "virtual_path": "src" }),
    );
    assert_eq!(removed["result"]["removed"], true);
    let again = body(
        &state,
        "workspace.unmount",
        json!({ "name": name, "virtual_path": "src" }),
    );
    assert_eq!(again["result"]["removed"], false);

    let listed = body(&state, "workspace.list", json!({ "name": name }));
    assert_eq!(listed["result"]["mounts"].as_array().unwrap().len(), 0);
}

#[test]
fn trace_read_pages_forward_without_repeating_a_row() {
    let state = state();
    for _ in 0..3 {
        let _ = body(&state, "workspace.create", json!({ "name": "paged" }));
    }

    let mut seen: Vec<(u64, u32)> = Vec::new();
    let mut cursor = Value::Null;
    for _ in 0..5 {
        let params = if cursor.is_null() {
            json!({ "limit": 2 })
        } else {
            json!({
                "limit": 2,
                "after_wall_ms": cursor["after_wall_ms"],
                "after_counter": cursor["after_counter"],
            })
        };
        let page = body(&state, "trace.read", params);
        let rows = page["result"]["traces"]
            .as_array()
            .unwrap_or_else(|| panic!("trace.read failed: {page}"));
        for row in rows {
            let key = (
                row["hlc_wall_ms"].as_u64().unwrap(),
                row["hlc_counter"].as_u64().unwrap() as u32,
            );
            assert!(
                seen.last().is_none_or(|previous| *previous < key),
                "each page must move forward: {seen:?} then {key:?}"
            );
            seen.push(key);
        }
        if page["result"]["has_more"] == false {
            break;
        }
        cursor = page["result"]["next"].clone();
        assert!(!cursor.is_null(), "has_more needs a cursor: {page}");
    }
    assert!(
        seen.len() >= 3,
        "three creates must stay readable: {seen:?}"
    );

    let capped = body(&state, "trace.read", json!({ "limit": 0 }));
    assert_eq!(
        capped["result"]["traces"].as_array().unwrap().len(),
        1,
        "limit is clamped up to one, never zero"
    );
}

#[test]
fn hlc_uses_injected_fixed_clock() {
    let state =
        AppState::new_with_clock(Store::open_memory().unwrap(), "t0ken".to_string(), || 1_000);

    let first = state.next_hlc();
    let second = state.next_hlc();

    assert_eq!(first.wall_ms, 1_000);
    assert_eq!(second.wall_ms, 1_000);
    assert_eq!(second.counter, first.counter + 1);
}

#[test]
fn trace_get_returns_one_recorded_trace_by_id() {
    let state = state();
    let created = body(&state, "workspace.create", json!({ "name": "w" }));
    assert!(created.get("error").is_none(), "{created}");
    let rows = state.store.lock().unwrap().read_traces(50, None).unwrap();
    let row = rows
        .iter()
        .find(|row| row.instruction == "workspace.create")
        .unwrap();
    let trace_id = reassay_fsatoms::hex(&row.trace_id);

    let got = body(&state, "trace.get", json!({ "trace_id": trace_id }));
    assert!(got.get("error").is_none(), "{got}");
    assert_eq!(got["result"]["trace"]["instruction"], "workspace.create");
    assert_eq!(got["result"]["trace"]["trace_id"], trace_id);

    let missing = body(&state, "trace.get", json!({ "trace_id": "0".repeat(32) }));
    assert_eq!(missing["error"]["data"]["code"], "not_found");
}
