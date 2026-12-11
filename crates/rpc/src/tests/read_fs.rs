use super::*;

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
fn listing_merges_names_from_every_layer_highest_first() {
    let state = state();
    let lower = scratch("lower");
    let upper = scratch("upper");
    std::fs::write(lower.join("a.txt"), b"a").unwrap();
    std::fs::write(lower.join("b.txt"), b"x").unwrap();
    std::fs::write(upper.join("b.txt"), b"xy").unwrap();
    std::fs::write(upper.join("c.txt"), b"c").unwrap();
    let name = mounted(&state, &lower);
    let mounted_upper = body(
        &state,
        "workspace.mount",
        json!({ "name": name, "virtual_path": "", "source_path": upper.to_str().unwrap() }),
    );
    assert!(mounted_upper.get("error").is_none(), "{mounted_upper}");

    let listing = body(&state, "fs.ls", json!({ "name": name }));
    let entries = listing["result"]["entries"].as_array().unwrap();
    let names: Vec<&str> = entries
        .iter()
        .filter_map(|entry| entry["name"].as_str())
        .collect();
    assert_eq!(names, ["a.txt", "b.txt", "c.txt"], "{listing}");
    let b = entries
        .iter()
        .find(|entry| entry["name"] == "b.txt")
        .unwrap();
    assert_eq!(b["size"], 2, "the highest layer owns a shown name");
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
