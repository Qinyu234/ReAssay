use super::*;

#[test]
fn model_write_is_denied_before_touching_the_mount() {
    let state = state();
    let root = scratch("deny");
    let name = mounted(&state, &root);

    let denied = body(
        &state,
        "fs.tee",
        json!({
            "name": name,
            "principal": "model",
            "path": "new.txt",
            "content": "x"
        }),
    );
    assert_eq!(denied["error"]["data"]["code"], "denied");
    assert!(
        !root.join("new.txt").exists(),
        "a denied write must not reach the mount"
    );

    let claimed = body(
        &state,
        "authority.claim",
        json!({ "principal": "model", "scope": "" }),
    );
    assert_eq!(claimed["result"]["claimed"], true);
    let second = body(
        &state,
        "authority.claim",
        json!({ "principal": "human", "scope": "" }),
    );
    assert_eq!(second["error"]["data"]["code"], "denied");
}

#[test]
fn every_write_atom_is_denied_for_a_model_principal() {
    let atoms: &[(&str, Value)] = &[
        ("fs.tee", json!({ "path": "x.txt", "content": "x" })),
        ("fs.sed", json!({ "path": "x.txt", "old": "a", "new": "b" })),
        (
            "fs.sed_insert",
            json!({ "path": "x.txt", "line": 1, "char_offset": 0, "text": "x" }),
        ),
        (
            "fs.sed_delete",
            json!({ "path": "x.txt", "line": 1, "char_offset": 0, "count": 1 }),
        ),
        ("fs.rm", json!({ "path": "x.txt" })),
        ("fs.mv", json!({ "src": "a.txt", "dst": "b.txt" })),
        ("fs.mkdir", json!({ "dir": "sub" })),
        ("fs.rmdir", json!({ "dir": "sub" })),
        ("fs.chmod", json!({ "path": "x.txt", "exec": true })),
        ("fs.touch", json!({ "path": "x.txt" })),
        ("fs.truncate", json!({ "path": "x.txt", "size": 3 })),
        ("fs.cp", json!({ "src": "a.txt", "dst": "b.txt" })),
    ];

    for (method, params) in atoms {
        let state = state();
        let root = scratch("deny-table");
        let name = mounted(&state, &root);
        let mut args = params.clone();
        args["name"] = json!(name);
        args["principal"] = json!("model");

        let denied = body(&state, method, args);
        assert_eq!(
            denied["error"]["data"]["code"], "denied",
            "{method} must reject a model principal before touching the mount"
        );
        assert!(
            root.read_dir().unwrap().next().is_none(),
            "{method} must not write the mount"
        );
    }
}

#[test]
fn claimed_principal_can_write_and_it_records_one_trace() {
    let state = state();
    let root = scratch("allow");
    let name = mounted(&state, &root);

    let claim = body(
        &state,
        "authority.claim",
        json!({ "principal": "human", "scope": "" }),
    );
    assert_eq!(claim["result"]["claimed"], true);

    let write = body(
        &state,
        "fs.tee",
        json!({
            "name": name,
            "principal": "human",
            "path": "note.txt",
            "content": "hello"
        }),
    );
    assert_eq!(write["result"]["written"], true, "write reply: {write}");
    assert_eq!(
        std::fs::read_to_string(root.join("note.txt")).unwrap(),
        "hello"
    );

    let traces = state.store.lock().unwrap().read_traces(10, None).unwrap();
    let instructions: Vec<&str> = traces.iter().map(|row| row.instruction.as_str()).collect();
    assert_eq!(
        traces.len(),
        4,
        "create, mount, claim, tee each trace once: {instructions:?}"
    );
}

#[test]
fn takeover_write_revokes_the_prior_holder() {
    let state = state();
    let root = scratch("takeover");
    let name = mounted(&state, &root);

    let _ = body(
        &state,
        "authority.claim",
        json!({ "principal": "alice", "scope": "" }),
    );

    let takeover = body(
        &state,
        "authority.takeover_write",
        json!({ "principal": "bob", "scope": "" }),
    );
    assert_eq!(takeover["result"]["taken_over"], true);

    let alice_write = body(
        &state,
        "fs.tee",
        json!({
            "name": name,
            "principal": "alice",
            "path": "note.txt",
            "content": "hello"
        }),
    );
    assert_eq!(
        alice_write["error"]["data"]["code"], "denied",
        "the prior holder must lose the write claim: {alice_write}"
    );

    let bob_write = body(
        &state,
        "fs.tee",
        json!({
            "name": name,
            "principal": "bob",
            "path": "note.txt",
            "content": "bob"
        }),
    );
    assert_eq!(
        bob_write["result"]["written"], true,
        "new holder can write: {bob_write}"
    );
}

#[test]
fn write_atoms_apply_over_a_mounted_root() {
    let state = state();
    let root = scratch("atoms-write");
    std::fs::write(root.join("a.txt"), "red fox").unwrap();
    let name = mounted(&state, &root);

    let claim = body(
        &state,
        "authority.claim",
        json!({ "principal": "human", "scope": "" }),
    );
    assert_eq!(claim["result"]["claimed"], true);

    let sed = body(
        &state,
        "fs.sed",
        json!({ "name": name, "path": "a.txt", "old": "red", "new": "brown" }),
    );
    assert_eq!(sed["result"]["written"], true, "sed: {sed}");
    assert_eq!(
        std::fs::read_to_string(root.join("a.txt")).unwrap(),
        "brown fox"
    );

    let insert = body(
        &state,
        "fs.sed_insert",
        json!({ "name": name, "path": "a.txt", "line": 1, "char_offset": 5, "text": " quick" }),
    );
    assert_eq!(insert["result"]["written"], true, "insert: {insert}");
    assert_eq!(
        std::fs::read_to_string(root.join("a.txt")).unwrap(),
        "brown quick fox"
    );

    let delete = body(
        &state,
        "fs.sed_delete",
        json!({ "name": name, "path": "a.txt", "line": 1, "char_offset": 6, "count": 6 }),
    );
    assert_eq!(delete["result"]["written"], true, "delete: {delete}");
    assert_eq!(
        std::fs::read_to_string(root.join("a.txt")).unwrap(),
        "brown fox"
    );

    let mkdir = body(&state, "fs.mkdir", json!({ "name": name, "dir": "sub" }));
    assert_eq!(mkdir["result"]["created"], true, "mkdir: {mkdir}");
    assert!(root.join("sub").is_dir());

    let rmdir = body(&state, "fs.rmdir", json!({ "name": name, "dir": "sub" }));
    assert_eq!(rmdir["result"]["removed"], true, "rmdir: {rmdir}");
    assert!(!root.join("sub").exists());

    let mv = body(
        &state,
        "fs.mv",
        json!({ "name": name, "src": "a.txt", "dst": "c.txt" }),
    );
    assert_eq!(mv["result"]["moved"], true, "mv: {mv}");
    assert!(root.join("c.txt").exists());
    assert!(!root.join("a.txt").exists());

    let chmod = body(
        &state,
        "fs.chmod",
        json!({ "name": name, "path": "c.txt", "exec": true }),
    );
    assert_eq!(chmod["result"]["updated"], true, "chmod: {chmod}");

    let rm = body(&state, "fs.rm", json!({ "name": name, "path": "c.txt" }));
    assert_eq!(rm["result"]["removed"], true, "rm: {rm}");
    assert!(!root.join("c.txt").exists());
}

#[test]
fn extra_atoms_apply_over_a_mounted_root() {
    let state = state();
    let root = scratch("atoms-extra");
    std::fs::write(root.join("a.txt"), "hello").unwrap();
    let name = mounted(&state, &root);

    let claim = body(
        &state,
        "authority.claim",
        json!({ "principal": "human", "scope": "" }),
    );
    assert_eq!(claim["result"]["claimed"], true);

    let cp = body(
        &state,
        "fs.cp",
        json!({ "name": name, "src": "a.txt", "dst": "b.txt" }),
    );
    assert_eq!(cp["result"]["copied"], true, "cp: {cp}");
    assert_eq!(
        std::fs::read_to_string(root.join("b.txt")).unwrap(),
        "hello"
    );

    let truncate = body(
        &state,
        "fs.truncate",
        json!({ "name": name, "path": "b.txt", "size": 3 }),
    );
    assert_eq!(
        truncate["result"]["truncated"], true,
        "truncate: {truncate}"
    );
    assert_eq!(std::fs::read_to_string(root.join("b.txt")).unwrap(), "hel");

    let touch = body(
        &state,
        "fs.touch",
        json!({ "name": name, "path": "new.txt" }),
    );
    assert_eq!(touch["result"]["touched"], true, "touch: {touch}");
    assert_eq!(std::fs::read(root.join("new.txt")).unwrap(), b"");
}

#[test]
fn grant_and_release_round_trip() {
    let state = state();
    let root = scratch("grant");
    let name = mounted(&state, &root);

    let grant = body(
        &state,
        "authority.grant",
        json!({ "principal": "human", "scope": "sub" }),
    );
    assert_eq!(grant["result"]["granted"], true, "grant: {grant}");

    let claim = body(
        &state,
        "authority.claim",
        json!({ "principal": "human", "scope": "" }),
    );
    assert_eq!(claim["result"]["claimed"], true, "claim: {claim}");

    let release = body(
        &state,
        "authority.release",
        json!({ "principal": "human", "scope": "" }),
    );
    assert_eq!(release["result"]["released"], true, "release: {release}");

    let denied = body(
        &state,
        "fs.tee",
        json!({ "name": name, "principal": "human", "path": "x.txt", "content": "x" }),
    );
    assert_eq!(denied["error"]["data"]["code"], "denied");
}
