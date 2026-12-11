//! Process-level tests: the binary as a user would run it.
//!
//! Nothing here imports the crates. Every assertion is made through argv, the
//! environment, exit codes, stderr text, and one real HTTP round trip on loopback.

use std::io::{BufRead, BufReader, Read, Write};
use std::net::TcpStream;
use std::process::{Child, Command, Stdio};
use std::time::Duration;

use reassay_test_support::{ScratchDir, TempDir};

fn scratch(tag: &str) -> ScratchDir {
    TempDir::new(&format!("reassayd-{tag}"))
}

fn binary() -> Command {
    Command::new(env!("CARGO_BIN_EXE_reassayd"))
}

#[expect(
    clippy::expect_used,
    reason = "test boundary: a started reassayd emits a banner with an address"
)]
fn banner(child: &mut Child) -> String {
    let mut reader = BufReader::new(child.stdout.take().expect("stdout"));
    let mut line = String::new();
    reader.read_line(&mut line).expect("banner");
    let address = line
        .trim()
        .rsplit("http://")
        .next()
        .expect("address in banner")
        .to_string();
    assert!(
        address.starts_with("127.0.0.1:"),
        "banner must show a loopback address, got {line:?}"
    );
    address
}

#[expect(
    clippy::expect_used,
    reason = "test boundary: the test harness spawns a trusted built reassayd"
)]
fn start(root: &std::path::Path, token: Option<&str>) -> (Child, String) {
    let mut command = binary();
    command
        .arg("--root")
        .arg(root)
        .arg("--port")
        .arg("0")
        .stdout(Stdio::piped())
        .stderr(Stdio::piped());
    if let Some(token) = token {
        command.arg("--token").arg(token);
    } else {
        command.env("REASSAY_TOKEN", "from-env");
    }
    let mut child = command.spawn().expect("spawn reassayd");
    let address = banner(&mut child);
    (child, address)
}

#[expect(
    clippy::expect_used,
    reason = "test boundary: loopback writes and reads succeed on a live test server"
)]
fn post(address: &str, token: Option<&str>, body: &str) -> (String, String) {
    let mut stream = TcpStream::connect(address).expect("connect");
    stream
        .set_read_timeout(Some(Duration::from_secs(30)))
        .unwrap();
    let auth = match token {
        Some(token) => format!("X-Reassay-Token: {token}\r\n"),
        None => String::new(),
    };
    let request = format!(
        "POST / HTTP/1.1\r\nHost: localhost\r\nContent-Type: application/json\r\n\
        {auth}Content-Length: {}\r\n\r\n{body}",
        body.len()
    );
    stream.write_all(request.as_bytes()).expect("write");
    stream.flush().unwrap();
    let mut raw = Vec::new();
    stream.read_to_end(&mut raw).expect("read");
    let text = String::from_utf8_lossy(&raw).to_string();
    let (head, body) = text.split_once("\r\n\r\n").unwrap_or((&text, ""));
    let status = head.lines().next().unwrap_or_default().to_string();
    (status, body.to_string())
}

fn stop(mut child: Child) {
    let _ = child.kill();
    let _ = child.wait();
}

#[test]
fn a_real_process_serves_an_instruction_and_refuses_a_stranger() {
    let root = scratch("serve");
    let (child, address) = start(&root, Some("secret-token"));

    let (status, body) = post(
        &address,
        Some("secret-token"),
        r#"{"jsonrpc":"2.0","id":1,"method":"workspace.create","params":{"name":"live"}}"#,
    );
    assert!(status.starts_with("HTTP/1.1 200"), "{status} {body}");
    assert!(body.contains("\"workspace\":\"live\""), "{body}");

    let (status, body) = post(
        &address,
        None,
        r#"{"jsonrpc":"2.0","id":2,"method":"workspace.create","params":{"name":"live"}}"#,
    );
    assert!(status.starts_with("HTTP/1.1 401"), "{status} {body}");
    assert!(body.contains("unauthorised"), "{body}");

    let (status, body) = post(
        &address,
        Some("secret-token"),
        r#"{"jsonrpc":"2.0","id":3,"method":"trace.read","params":{"limit":10}}"#,
    );
    assert!(status.starts_with("HTTP/1.1 200"), "{status} {body}");
    assert!(
        body.contains("\"instruction\":\"workspace.create\""),
        "the accepted call is traced: {body}"
    );
    assert!(
        !body.contains("\"status\":\"rejected\""),
        "the unauthenticated call must not be traced: {body}"
    );

    stop(child);
    let (child, address) = start(&root, Some("secret-token"));
    let (status, body) = post(
        &address,
        Some("secret-token"),
        r#"{"jsonrpc":"2.0","id":4,"method":"trace.read","params":{"limit":10}}"#,
    );
    assert!(status.starts_with("HTTP/1.1 200"), "{status} {body}");
    assert!(
        body.contains("workspace.create"),
        "traces survive a restart: {body}"
    );
    stop(child);
    assert!(root.join(".reassay").join("meta.db").exists());
}

#[test]
fn the_token_may_come_from_the_environment() {
    let root = scratch("env");
    let (child, address) = start(&root, None);
    let (status, body) = post(
        &address,
        Some("from-env"),
        r#"{"jsonrpc":"2.0","id":1,"method":"workspace.list","params":{"name":"absent"}}"#,
    );
    assert!(status.starts_with("HTTP/1.1 200"), "{status} {body}");
    assert!(body.contains("\"code\":\"not_found\""), "{body}");
    stop(child);
}

#[test]
fn defaults_to_current_directory_with_the_env_token() {
    let mut command = binary();
    command
        .arg("--port")
        .arg("0")
        .env("REASSAY_TOKEN", "env-token")
        .stdout(Stdio::piped())
        .stderr(Stdio::piped());
    let mut child = command.spawn().expect("spawn reassayd");
    let address = banner(&mut child);
    stop(child);
    assert!(address.starts_with("127.0.0.1:"), "{address}");
}

#[expect(
    clippy::expect_used,
    reason = "test boundary: the test harness runs a trusted built reassayd"
)]
fn fails(args: &[&str], environment: Option<(&str, &str)>, expected: &str) {
    let root = scratch("fail");
    let mut command = binary();
    command
        .arg("--root")
        .arg(&root)
        .stdout(Stdio::null())
        .stderr(Stdio::piped());
    for arg in args {
        command.arg(arg);
    }
    if let Some((key, value)) = environment {
        command.env(key, value);
    }
    let output = command.output().expect("run");
    assert_eq!(
        output.status.code(),
        Some(2),
        "args {args:?} must be refused"
    );
    let stderr = String::from_utf8_lossy(&output.stderr).to_string();
    assert!(
        stderr.contains(expected),
        "args {args:?} should say {expected:?}, got {stderr:?}"
    );
}

#[test]
fn bad_command_lines_are_refused_with_a_reason() {
    fails(&["--port", "0"], None, "token is required");
    fails(&["--port", "nope", "--token", "t"], None, "not a number");
    fails(
        &["--port", "0", "--token", "t", "--nope"],
        None,
        "Unknown argument \"--nope\"",
    );
    fails(
        &["--port", "0", "--token", "t", "--root"],
        None,
        "\"--root\" needs a value",
    );
    fails(
        &["--port", "0", "--token", "t", "--help"],
        None,
        "usage: reassayd",
    );
    fails(
        &["--port", "0", "--token", "t", "--port"],
        None,
        "\"--port\" needs a value",
    );
    fails(
        &["--port", "0", "--token", "t", "--token"],
        None,
        "\"--token\" needs a value",
    );
    fails(&[], Some(("REASSAY_TOKEN", "")), "token is required");
}

#[test]
fn a_taken_port_fails_loudly_instead_of_hanging() {
    let root = scratch("taken");
    let holder = std::net::TcpListener::bind("127.0.0.1:0").unwrap();
    let port = holder.local_addr().unwrap().port();
    let (sender, receiver) = std::sync::mpsc::channel();
    let mut command = binary();
    command
        .arg("--root")
        .arg(&root)
        .arg("--port")
        .arg(port.to_string())
        .arg("--token")
        .arg("t");
    std::thread::spawn(move || {
        let _ = sender.send(command.output());
    });
    let output = receiver
        .recv_timeout(Duration::from_secs(20))
        .expect("failure must be prompt")
        .expect("run");
    assert!(!output.status.success(), "binding a taken port must fail");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(
        stderr.contains("AddrInUse")
            || stderr.contains("Address already in use")
            || stderr.contains("address in use")
            || stderr.contains("10048"),
        "taken port must report address-in-use, got {stderr}"
    );
    drop(holder);
}
