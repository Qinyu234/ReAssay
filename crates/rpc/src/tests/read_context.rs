use super::*;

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

    let state = AppState::new_with_clock(store, "t".into(), || 1_000);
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
fn context_list_returns_persisted_contexts() {
    let store = Store::open_memory().unwrap();
    store.insert_context("c1", "local/model").unwrap();
    store.insert_context("c2", "other/model").unwrap();
    let state = AppState::new_with_clock(store, "t".into(), || 1_000);

    let listed = body(&state, "context.list", json!({}));
    let contexts = listed["result"]["contexts"].as_array().unwrap();
    assert_eq!(contexts.len(), 2);
    assert!(contexts
        .iter()
        .any(|row| row["context_id"] == "c1" && row["model_spec"] == "local/model"));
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
