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

    let state = AppState::new(store, "t".into());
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
fn read_atoms_answer_over_a_mounted_root() {
    let state = state();
    let root = scratch("atoms");
    std::fs::write(root.join("a.txt"), "alpha\nbeta\n").unwrap();
    std::fs::write(root.join("b.txt"), "beta only\n").unwrap();
    let name = mounted(&state, &root);

    let listing = body(&state, "fs.ls", json!({ "name": name }));
    let entries = listing["result"]["entries"]
        .as_array()
        .unwrap_or_else(|| panic!("ls: {listing}"));
    assert_eq!(entries.len(), 2, "{listing}");
    assert_eq!(entries[0]["name"], "a.txt");
    assert_eq!(entries[0]["size"], 11);

    let stat = body(&state, "fs.stat", json!({ "name": name, "path": "a.txt" }));
    assert_eq!(stat["result"]["kind"], "file");
    assert_eq!(stat["result"]["size"], 11);

    let cat = body(&state, "fs.cat", json!({ "name": name, "path": "a.txt" }));
    assert_eq!(cat["result"]["text"], "alpha\nbeta\n");

    let window = body(
        &state,
        "fs.cat",
        json!({ "name": name, "path": "a.txt", "line": 2, "chars": 4 }),
    );
    assert_eq!(window["result"]["start_line"], 2);
    assert_eq!(window["result"]["text"], "beta");
    assert_eq!(window["result"]["bytes"], 4);

    let grep = body(
        &state,
        "fs.grep",
        json!({ "name": name, "path": "", "pattern": "beta", "recursive": true }),
    );
    let hits = grep["result"]["matches"].as_array().unwrap();
    assert_eq!(hits.len(), 2, "{grep}");
    assert_eq!(hits[0]["path"], "a.txt");
    assert_eq!(hits[0]["line"], 2);

    let digest = body(
        &state,
        "fs.sha256",
        json!({ "name": name, "path": "a.txt" }),
    );
    assert_eq!(
        digest["result"]["sha256"],
        "e49c81e2d2f84e259d40e2fb8192f3bcd198b355184845d76d8f58807d0d78ee"
    );
}

#[test]
fn diff_reports_one_hunk_and_identical_files_report_no_change() {
    let state = state();
    let root = scratch("diff");
    std::fs::write(root.join("left.txt"), "one\ntwo\nthree\n").unwrap();
    std::fs::write(root.join("right.txt"), "one\nTWO\nthree\n").unwrap();
    std::fs::write(root.join("same.txt"), "one\ntwo\nthree\n").unwrap();
    let name = mounted(&state, &root);

    let changed = body(
        &state,
        "fs.diff",
        json!({ "name": name, "left": "left.txt", "right": "right.txt" }),
    );
    assert_eq!(changed["result"]["changed"], true);
    let hunk = &changed["result"]["hunk"];
    assert_eq!(hunk["old_start"], 2);
    assert_eq!(hunk["new_start"], 2);
    assert_eq!(hunk["removed"], json!(["two"]));
    assert_eq!(hunk["added"], json!(["TWO"]));
    assert_eq!(hunk["old_len"], 1, "the hunk spans only the changed line");
    assert_eq!(hunk["new_len"], 1);

    let same = body(
        &state,
        "fs.diff",
        json!({ "name": name, "left": "left.txt", "right": "same.txt" }),
    );
    assert_eq!(same["result"]["changed"], false);
    assert!(same["result"].get("hunk").is_none());
}

#[test]
fn missing_files_and_escapes_are_refused_with_named_codes() {
    let state = state();
    let root = scratch("refuse");
    std::fs::write(root.join("a.txt"), "a").unwrap();
    let name = mounted(&state, &root);

    let missing = body(
        &state,
        "fs.cat",
        json!({ "name": name, "path": "nope.txt" }),
    );
    assert_eq!(missing["error"]["data"]["code"], "not_found");

    let absolute = body(
        &state,
        "fs.cat",
        json!({ "name": name, "path": "C:\\Windows\\win.ini" }),
    );
    assert_eq!(absolute["error"]["data"]["code"], "invalid_path");

    let escape = body(
        &state,
        "fs.cat",
        json!({ "name": name, "path": "../a.txt" }),
    );
    assert_eq!(escape["error"]["data"]["code"], "invalid_path");

    let outside = body(&state, "fs.ls", json!({ "name": "ghost" }));
    assert_eq!(outside["error"]["data"]["code"], "not_found");
    let traces = state.store.lock().unwrap().read_traces(50, None).unwrap();
    let rejected = traces.iter().filter(|row| row.status == "rejected").count();
    assert_eq!(rejected, 4, "every refusal is recorded once");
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
fn a_session_keeps_its_model_and_refuses_an_unknown_id() {
    let state = state();
    let created = body(&state, "session.create", json!({ "model": "tiny:1b" }));
    let id = created["result"]["session_id"]
        .as_str()
        .unwrap()
        .to_string();
    assert_eq!(created["result"]["model"], "tiny:1b");

    let read = body(&state, "session.read", json!({ "session_id": id }));
    assert_eq!(read["result"]["model"], "tiny:1b");
    assert_eq!(read["result"]["messages"].as_array().unwrap().len(), 0);

    let missing = body(&state, "session.read", json!({ "session_id": "s404" }));
    assert_eq!(missing["error"]["data"]["code"], "not_found");

    let default = body(&state, "session.create", json!({}));
    assert_eq!(
        default["result"]["model"], DEFAULT_MODEL,
        "an omitted model falls back to the build default"
    );
}

#[test]
fn a_dead_model_is_reported_and_adds_no_message() {
    let provider = OllamaClient::new("http://127.0.0.1:1", "tiny:1b")
        .unwrap()
        .with_timeout(std::time::Duration::from_millis(400));
    let state =
        AppState::new(Store::open_memory().unwrap(), "t0ken".to_string()).with_provider(provider);
    let created = body(&state, "session.create", json!({}));
    let id = created["result"]["session_id"]
        .as_str()
        .unwrap()
        .to_string();

    let sent = body(
        &state,
        "session.send",
        json!({ "session_id": id, "message": "hello", "temperature": 0.25 }),
    );
    let code = sent["error"]["data"]["code"].as_str().unwrap_or_default();
    assert!(
        code == "provider_unreachable" || code == "provider_timeout",
        "a dead model reports a provider failure, got {sent}"
    );

    let read = body(&state, "session.read", json!({ "session_id": id }));
    assert_eq!(
        read["result"]["messages"].as_array().unwrap().len(),
        0,
        "a failed turn must not append half a conversation"
    );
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

#[test]
fn a_successful_turn_appends_one_user_and_one_assistant() {
    let base = stub_pong_server();
    let provider = OllamaClient::new(&base, "tiny:1b").unwrap();
    let state =
        AppState::new(Store::open_memory().unwrap(), "t0ken".to_string()).with_provider(provider);

    let created = body(&state, "session.create", json!({}));
    let id = created["result"]["session_id"]
        .as_str()
        .unwrap()
        .to_string();

    let sent = body(
        &state,
        "session.send",
        json!({ "session_id": id, "message": "hello" }),
    );
    assert_eq!(sent["result"]["reply"], "pong");

    let read = body(&state, "session.read", json!({ "session_id": id }));
    let messages = read["result"]["messages"].as_array().unwrap();
    assert_eq!(messages.len(), 2);
    assert_eq!(messages[0]["role"], "user");
    assert_eq!(messages[1]["role"], "assistant");
}

#[test]
fn session_messages_survive_a_restart() {
    let store = Store::open_memory().unwrap();
    store
        .insert_session(
            "s1",
            "local/model",
            Hlc {
                wall_ms: 1,
                counter: 0,
            },
        )
        .unwrap();
    store
        .append_session_message("s1", 0, "user", "hello")
        .unwrap();
    store
        .append_session_message("s1", 1, "assistant", "hi")
        .unwrap();

    let state = AppState::new(store, "t".into());
    let read = body(&state, "session.read", json!({ "session_id": "s1" }));
    let messages = read["result"]["messages"].as_array().unwrap();
    assert_eq!(messages.len(), 2);
    assert_eq!(messages[0]["content"], "hello");
    assert_eq!(messages[1]["role"], "assistant");
}

#[test]
fn restart_seeds_id_counter_from_persisted_sessions() {
    let store = Store::open_memory().unwrap();
    store
        .insert_session(
            "s1",
            "local/model",
            Hlc {
                wall_ms: 1,
                counter: 0,
            },
        )
        .unwrap();
    store
        .insert_session(
            "s3",
            "local/model",
            Hlc {
                wall_ms: 1,
                counter: 0,
            },
        )
        .unwrap();

    let state = AppState::new(store, "t".into());
    let first = body(&state, "session.create", json!({}));
    assert_eq!(first["result"]["session_id"], "s4");
    let second = body(&state, "session.create", json!({}));
    assert_eq!(second["result"]["session_id"], "s5");
}

#[test]
fn session_send_writes_messages_to_the_store() {
    let base = stub_pong_server();
    let provider = OllamaClient::new(&base, "tiny:1b").unwrap();
    let state = AppState::new(Store::open_memory().unwrap(), "t".into()).with_provider(provider);

    let created = body(&state, "session.create", json!({}));
    let id = created["result"]["session_id"]
        .as_str()
        .unwrap()
        .to_string();
    body(
        &state,
        "session.send",
        json!({ "session_id": id, "message": "hello" }),
    );

    let messages = state
        .store
        .lock()
        .unwrap()
        .read_session_messages(&id)
        .unwrap();
    assert_eq!(messages.len(), 2);
    assert_eq!(messages[0].role, "user");
    assert_eq!(messages[1].payload, "pong");
}

#[test]
fn context_events_survive_a_restart() {
    let store = Store::open_memory().unwrap();
    store.insert_context("c1", "local/model").unwrap();
    store
        .append_context_event("c1", 0, "user", "needle")
        .unwrap();
    store
        .append_context_event("c1", 1, "assistant", "reply")
        .unwrap();

    let state = AppState::new(store, "t".into());
    let read = body(&state, "context.read", json!({ "context_id": "c1" }));
    let events = read["result"]["events"].as_array().unwrap();
    assert_eq!(events.len(), 2);
    assert_eq!(events[0]["payload"], "needle");
}

#[test]
fn context_append_sequence_mismatch_fails_closed() {
    let state = state();
    let created = body(
        &state,
        "context.create",
        json!({ "model_spec": "local/model" }),
    );
    let id = created["result"]["context_id"]
        .as_str()
        .unwrap()
        .to_string();

    body(
        &state,
        "context.append",
        json!({ "context_id": id, "expected_seq": 0, "kind": "user", "payload": "hello" }),
    );
    let mismatch = body(
        &state,
        "context.append",
        json!({ "context_id": id, "expected_seq": 5, "kind": "user", "payload": "late" }),
    );
    assert_eq!(mismatch["error"]["data"]["code"], "invalid_instruction");

    let read = body(&state, "context.read", json!({ "context_id": id }));
    assert_eq!(read["result"]["events"].as_array().unwrap().len(), 1);
}

#[test]
fn context_archive_stops_append_but_keeps_events() {
    let state = state();
    let created = body(
        &state,
        "context.create",
        json!({ "model_spec": "local/model" }),
    );
    let id = created["result"]["context_id"]
        .as_str()
        .unwrap()
        .to_string();

    body(
        &state,
        "context.append",
        json!({ "context_id": id, "expected_seq": 0, "kind": "user", "payload": "keep" }),
    );
    let archived = body(&state, "context.archive", json!({ "context_id": id }));
    assert_eq!(archived["result"]["archived"], true);

    let after = body(
        &state,
        "context.append",
        json!({ "context_id": id, "expected_seq": 1, "kind": "user", "payload": "late" }),
    );
    assert_eq!(after["error"]["data"]["code"], "denied");

    let read = body(&state, "context.read", json!({ "context_id": id }));
    let events = read["result"]["events"].as_array().unwrap();
    assert_eq!(events.len(), 1);
    assert_eq!(events[0]["payload"], "keep");

    let persisted = state
        .store
        .lock()
        .unwrap()
        .read_context_events(&id)
        .unwrap();
    assert_eq!(persisted.len(), 1);
}

#[test]
fn session_list_returns_persisted_sessions() {
    let store = Store::open_memory().unwrap();
    store
        .insert_session(
            "s1",
            "local/model",
            Hlc {
                wall_ms: 1,
                counter: 0,
            },
        )
        .unwrap();
    store
        .insert_session(
            "s2",
            "other/model",
            Hlc {
                wall_ms: 2,
                counter: 0,
            },
        )
        .unwrap();
    let state = AppState::new(store, "t".into());

    let listed = body(&state, "session.list", json!({}));
    let sessions = listed["result"]["sessions"].as_array().unwrap();
    assert_eq!(sessions.len(), 2);
    assert!(sessions
        .iter()
        .any(|row| row["session_id"] == "s1" && row["model"] == "local/model"));
    assert!(sessions
        .iter()
        .any(|row| row["session_id"] == "s2" && row["model"] == "other/model"));
}

#[test]
fn context_list_returns_persisted_contexts() {
    let store = Store::open_memory().unwrap();
    store.insert_context("c1", "local/model").unwrap();
    store.insert_context("c2", "other/model").unwrap();
    let state = AppState::new(store, "t".into());

    let listed = body(&state, "context.list", json!({}));
    let contexts = listed["result"]["contexts"].as_array().unwrap();
    assert_eq!(contexts.len(), 2);
    assert!(contexts
        .iter()
        .any(|row| row["context_id"] == "c1" && row["model_spec"] == "local/model"));
}

#[test]
fn archived_session_refuses_send_and_keeps_messages() {
    let state = state();
    let created = body(&state, "session.create", json!({}));
    let id = created["result"]["session_id"]
        .as_str()
        .unwrap()
        .to_string();

    let archived = body(&state, "session.archive", json!({ "session_id": id }));
    assert_eq!(archived["result"]["archived"], true);

    let after = body(
        &state,
        "session.send",
        json!({ "session_id": id, "message": "late" }),
    );
    assert_eq!(after["error"]["data"]["code"], "denied");

    let read = body(&state, "session.read", json!({ "session_id": id }));
    assert_eq!(read["result"]["archived"], true);
    assert_eq!(read["result"]["messages"].as_array().unwrap().len(), 0);
}

#[test]
fn archived_session_flag_survives_restart() {
    let store = Store::open_memory().unwrap();
    store
        .insert_session(
            "s1",
            "local/model",
            Hlc {
                wall_ms: 1,
                counter: 0,
            },
        )
        .unwrap();
    store.set_session_archived("s1", true).unwrap();
    let state = AppState::new(store, "t".into());

    let read = body(&state, "session.read", json!({ "session_id": "s1" }));
    assert_eq!(read["result"]["archived"], true);
}

#[test]
fn context_grep_returns_only_matching_events() {
    let state = state();
    let created = body(
        &state,
        "context.create",
        json!({ "model_spec": "local/model" }),
    );
    let id = created["result"]["context_id"]
        .as_str()
        .unwrap()
        .to_string();

    body(
        &state,
        "context.append",
        json!({ "context_id": id, "expected_seq": 0, "kind": "user", "payload": "needle here" }),
    );
    body(
        &state,
        "context.append",
        json!({
            "context_id": id,
            "expected_seq": 1,
            "kind": "assistant",
            "payload": "plain reply",
        }),
    );

    let hits = body(
        &state,
        "context.grep",
        json!({ "context_id": id, "pattern": "needle" }),
    );
    let matches = hits["result"]["matches"].as_array().unwrap();
    assert_eq!(matches.len(), 1);
    assert_eq!(matches[0]["seq"], 0);
    assert_eq!(matches[0]["payload"], "needle here");
}

#[test]
fn session_grep_returns_only_matching_messages() {
    let store = Store::open_memory().unwrap();
    store
        .insert_session(
            "s1",
            "local/model",
            Hlc {
                wall_ms: 1,
                counter: 0,
            },
        )
        .unwrap();
    store
        .append_session_message("s1", 0, "user", "needle here")
        .unwrap();
    store
        .append_session_message("s1", 1, "assistant", "plain reply")
        .unwrap();
    let state = AppState::new(store, "t".into());

    let hits = body(
        &state,
        "session.grep",
        json!({ "session_id": "s1", "pattern": "needle" }),
    );
    let matches = hits["result"]["matches"].as_array().unwrap();
    assert_eq!(matches.len(), 1);
    assert_eq!(matches[0]["seq"], 0);
    assert_eq!(matches[0]["payload"], "needle here");
}
