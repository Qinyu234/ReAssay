//! Kernel 密文门：过程替换 vs Confidential 明文。

use reassay::capability::{self, Capability, Caps, PermissionId};
use reassay::engine::Engine;
use reassay::mcp::run_script;
use reassay::secret::{self, redact_token};
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{SystemTime, UNIX_EPOCH};

static NEXT: AtomicU64 = AtomicU64::new(0);

fn temp_engine(tag: &str) -> (PathBuf, Engine) {
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos())
        .unwrap_or(0);
    let seq = NEXT.fetch_add(1, Ordering::Relaxed);
    let dir = std::env::temp_dir().join(format!(
        "reassay-secret-it-{tag}-{}-{nanos}-{seq}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).unwrap();
    (
        dir.clone(),
        Engine::open_as(&dir, reassay::user::UserId::local()).unwrap(),
    )
}

fn cleanup(dir: &Path, engine: &Engine) {
    let state = engine.state_dir().to_path_buf();
    let _ = std::fs::remove_dir_all(dir);
    let _ = std::fs::remove_dir_all(state);
}

#[test]
fn green_workspace_accepts_env_path() {
    let (dir, mut engine) = temp_engine("ws");
    capability::fs_redirect(&mut engine, ".env", "TOKEN=1\n").unwrap();
    assert!(engine.workspace().exists_file(".env").unwrap());
    cleanup(&dir, &engine);
}

#[test]
fn green_cat_redacts_without_confidential() {
    let (dir, mut engine) = temp_engine("redact");
    let root = Caps::default_open();
    capability::fs_redirect(&mut engine, ".env", "TOKEN=leak\n").unwrap();

    let agent = Caps::with(vec![Capability::Fs, Capability::Exec])
        .with_permission_id(PermissionId::new("agent").unwrap());
    let report = run_script(&mut engine, &agent, "cat .env\n").unwrap();
    assert!(report.ok, "{:?}", report.log);
    assert!(
        report.log.iter().any(|l| l.contains(&redact_token(".env"))),
        "{:?}",
        report.log
    );
    assert!(
        report.log.iter().all(|l| !l.contains("TOKEN=leak")),
        "{:?}",
        report.log
    );

    let conf = Caps::with(vec![
        Capability::Fs,
        Capability::Exec,
        Capability::Confidential,
    ])
    .with_permission_id(PermissionId::new("ops").unwrap());
    let reveal = run_script(&mut engine, &conf, "cat .env\n").unwrap();
    assert!(
        reveal.log.iter().any(|l| l.contains("TOKEN=leak")),
        "{:?}",
        reveal.log
    );

    let _ = root;
    cleanup(&dir, &engine);
}

#[test]
fn red_write_env_needs_confidential() {
    let (dir, mut engine) = temp_engine("write");
    let agent = Caps::with(vec![Capability::Fs, Capability::Exec])
        .with_permission_id(PermissionId::new("agent").unwrap());
    let report = run_script(&mut engine, &agent, "echo x > .env\n").unwrap();
    assert!(!report.ok, "{:?}", report.log);

    let conf = Caps::with(vec![
        Capability::Fs,
        Capability::Exec,
        Capability::Confidential,
    ])
    .with_permission_id(PermissionId::new("ops").unwrap());
    let ok = run_script(&mut engine, &conf, "echo TOKEN=ok > .env\n").unwrap();
    assert!(ok.ok, "{:?}", ok.log);
    assert_eq!(
        secret::read_process(&engine, &conf, ".env").unwrap(),
        "TOKEN=ok\n"
    );
    cleanup(&dir, &engine);
}
