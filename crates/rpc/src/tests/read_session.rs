use super::*;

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
        AppState::new_with_clock(Store::open_memory().unwrap(), "t0ken".to_string(), || 1_000)
            .with_provider(provider);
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
    assert_eq!(
        code, "provider_unreachable",
        "a closed test-local endpoint is unreachable, got {sent}"
    );

    let read = body(&state, "session.read", json!({ "session_id": id }));
    assert_eq!(
        read["result"]["messages"].as_array().unwrap().len(),
        0,
        "a failed turn must not append half a conversation"
    );
}

#[test]
fn a_successful_turn_appends_one_user_and_one_assistant() {
    let base = stub_pong_server();
    let provider = OllamaClient::new(&base, "tiny:1b").unwrap();
    let state =
        AppState::new_with_clock(Store::open_memory().unwrap(), "t0ken".to_string(), || 1_000)
            .with_provider(provider);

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

    let state = AppState::new_with_clock(store, "t".into(), || 1_000);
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

    let state = AppState::new_with_clock(store, "t".into(), || 1_000);
    let first = body(&state, "session.create", json!({}));
    assert_eq!(first["result"]["session_id"], "s4");
    let second = body(&state, "session.create", json!({}));
    assert_eq!(second["result"]["session_id"], "s5");
}

#[test]
fn session_send_writes_messages_to_the_store() {
    let base = stub_pong_server();
    let provider = OllamaClient::new(&base, "tiny:1b").unwrap();
    let state = AppState::new_with_clock(Store::open_memory().unwrap(), "t".into(), || 1_000)
        .with_provider(provider);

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
    let state = AppState::new_with_clock(store, "t".into(), || 1_000);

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
    let state = AppState::new_with_clock(store, "t".into(), || 1_000);

    let read = body(&state, "session.read", json!({ "session_id": "s1" }));
    assert_eq!(read["result"]["archived"], true);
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
    let state = AppState::new_with_clock(store, "t".into(), || 1_000);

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
