//! 5×2 单语言任务：每语 sweet + agent；混合／C ABI 不在此测。
//! 缺本机工具链 → 跳过执行；写入与 classify 准入必须绿。

use reassay::capability::{self, Capability, Caps};
use reassay::engine::Engine;
use reassay::external::{classify_go, classify_java, classify_node, classify_python};
use reassay::machine::Tool;
use reassay::mcp::run_script;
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
        "reassay-langtasks-{tag}-{}-{nanos}-{seq}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).unwrap();
    (dir.clone(), Engine::open(&dir).unwrap())
}

fn cleanup(dir: &Path, engine: &Engine) {
    let state = engine.state_dir().to_path_buf();
    let _ = std::fs::remove_dir_all(dir);
    let _ = std::fs::remove_dir_all(state);
}

fn fixtures_root() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("fixtures/lang-tasks")
}

fn load_fixtures(engine: &mut Engine) {
    let root = fixtures_root();
    let mut stack = vec![root.clone()];
    while let Some(dir) = stack.pop() {
        for ent in std::fs::read_dir(&dir).unwrap() {
            let ent = ent.unwrap();
            let p = ent.path();
            if p.is_dir() {
                stack.push(p);
                continue;
            }
            let rel = p
                .strip_prefix(&root)
                .unwrap()
                .to_string_lossy()
                .replace('\\', "/");
            let body = std::fs::read_to_string(&p).unwrap();
            capability::fs_redirect(engine, &rel, &body).unwrap();
        }
    }
}

fn has(cmd: &str) -> bool {
    std::process::Command::new(cmd)
        .arg("--version")
        .output()
        .map(|o| o.status.success())
        .unwrap_or(false)
}

fn refused(log: &[String]) -> bool {
    log.iter().any(|l| l.contains("refuse secret"))
}

#[test]
fn green_fixtures_loaded_and_tools_admitted() {
    let (dir, mut engine) = temp_engine("admit");
    load_fixtures(&mut engine);

    for path in [
        "py/sweet/train.py",
        "py/agent/tools.py",
        "go/sweet/main.go",
        "go/agent/main.go",
        "ts/sweet/ui.js",
        "ts/agent/tools.js",
        "rs/sweet/main.rs",
        "rs/agent/tools.rs",
        "jvm/sweet/Main.java",
        "jvm/agent/Tools.java",
    ] {
        assert!(
            engine.workspace().exists_file(path).unwrap(),
            "missing fixture {path}"
        );
    }

    classify_python(&["python".into(), "py/sweet/train.py".into()]).unwrap();
    classify_python(&["python".into(), "py/agent/tools.py".into()]).unwrap();
    classify_go(&["run".into(), ".".into()]).unwrap();
    classify_node(&["node".into(), "ts/sweet/ui.js".into()]).unwrap();
    classify_node(&["node".into(), "ts/agent/tools.js".into()]).unwrap();
    Tool::Cargo.admit(&["build".into()]).unwrap();
    classify_java(&["javac".into(), "jvm/sweet/Main.java".into()]).unwrap();
    classify_java(&["java".into(), "Main".into()]).unwrap();

    cleanup(&dir, &engine);
}

#[test]
fn green_sweet_and_agent_smoke_when_toolchain_present() {
    let (dir, mut engine) = temp_engine("smoke");
    load_fixtures(&mut engine);
    capability::fs_redirect(&mut engine, "note.txt", "hello agent\n").unwrap();
    // 工作区拒点路径；密文只验工具按路径名拒绝（不必种 `.env`）。

    let caps = Caps::with(vec![Capability::Fs, Capability::Exec, Capability::Rust]);

    // —— Python —— //
    if has("python") || has("python3") {
        let py = if has("python") { "python" } else { "python3" };
        let sweet = run_script(&mut engine, &caps, &format!("{py} py/sweet/train.py\n")).unwrap();
        assert!(
            sweet.log.iter().any(|l| l.contains("w=")),
            "{:?}",
            sweet.log
        );

        let ok = run_script(
            &mut engine,
            &caps,
            &format!("{py} py/agent/tools.py write out-py.txt hi\n"),
        )
        .unwrap();
        assert!(ok.ok || engine.workspace().exists_file("out-py.txt").unwrap());

        let deny = run_script(
            &mut engine,
            &caps,
            &format!("{py} py/agent/tools.py read .env\n"),
        )
        .unwrap();
        assert!(
            refused(&deny.log),
            "python agent must refuse .env: {:?}",
            deny.log
        );
    }

    // —— Node / TS 甜点（js）—— //
    if has("node") {
        let sweet = run_script(&mut engine, &caps, "node ts/sweet/ui.js\n").unwrap();
        assert!(
            sweet.log.iter().any(|l| l.contains("<main>")),
            "{:?}",
            sweet.log
        );
        let deny = run_script(
            &mut engine,
            &caps,
            "node ts/agent/tools.js write .env leaked\n",
        )
        .unwrap();
        assert!(
            refused(&deny.log) || !deny.ok,
            "node agent must refuse .env write: {:?}",
            deny.log
        );
    }

    // —— Go —— //
    if has("go") {
        let sweet = run_script(&mut engine, &caps, "cd go/sweet\ngo run .\ncd ../..\n").unwrap();
        assert!(
            sweet.ok || sweet.log.iter().any(|l| l.contains("status=200")),
            "{:?}",
            sweet.log
        );
        let deny = run_script(
            &mut engine,
            &caps,
            "cd go/agent\ngo run . write .env leaked\ncd ../..\n",
        )
        .unwrap();
        assert!(
            refused(&deny.log) || !deny.ok,
            "go agent must refuse .env: {:?}",
            deny.log
        );
    }

    // —— Rustc —— //
    if has("rustc") {
        let sweet = run_script(&mut engine, &caps, "rustc rs/sweet/main.rs\n").unwrap();
        assert!(
            !sweet.log.iter().any(|l| l.contains("Unsupported")),
            "{:?}",
            sweet.log
        );
    }

    // —— Java —— //
    if has("javac") && has("java") {
        let sweet = run_script(
            &mut engine,
            &caps,
            "cd jvm/sweet\njavac Main.java\njava Main\ncd ../..\n",
        )
        .unwrap();
        assert!(
            sweet.ok || sweet.log.iter().any(|l| l.contains("Hello")),
            "{:?}",
            sweet.log
        );
    }

    cleanup(&dir, &engine);
}

#[test]
fn red_acl_secret_write_denied_read_goes_to_redact() {
    use reassay::acl::{self, PathOp};
    use reassay::capability::PermissionId;
    let agent = PermissionId::new("agent").unwrap();
    assert!(acl::is_secret_path(".env"));
    assert!(acl::path_op_allowed(&agent, ".env", PathOp::Read));
    assert!(!acl::path_op_allowed(&agent, ".env", PathOp::Write));
}
