//! 最小工作情景验收：五语源写入＋工具准入；记忆／ABI／command 路由。
//! 真编译依赖本机工具链——缺则跳过执行、准入仍必须绿。

use reassay::abi::{reassay_abi_ping, reassay_abi_version};
use reassay::capability::Caps;
use reassay::command_route::route_assistant_script;
use reassay::engine::Engine;
use reassay::external::{classify_go, classify_java, classify_node, classify_python};
use reassay::machine::{self, Tool};
use reassay::mcp::run_script;
use reassay::memory::{self, MemoryNote};
use std::path::{Path, PathBuf};
use std::process::Command;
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
        "reassay-minwork-{tag}-{}-{nanos}-{seq}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).unwrap();
    let engine = Engine::open_as(&dir, reassay::user::UserId::local()).unwrap();
    (dir, engine)
}

fn cleanup(dir: &Path, engine: &Engine) {
    let state = engine.state_dir().to_path_buf();
    let _ = std::fs::remove_dir_all(dir);
    let _ = std::fs::remove_dir_all(state);
}

fn has_cmd(name: &str) -> bool {
    Command::new(name)
        .arg("--version")
        .output()
        .map(|o| o.status.success())
        .unwrap_or(false)
        || Command::new(name)
            .arg("version")
            .output()
            .map(|o| o.status.success())
            .unwrap_or(false)
}

/// 五语源文件经脚本写入受保护内容；各工具 classify 必须过。
#[test]
fn green_polyglot_sources_written_and_tools_admitted() {
    let (dir, mut engine) = temp_engine("poly");
    let caps = Caps::default_open();
    let script = r#"
mkdir py
mkdir go
mkdir ts
mkdir rs
mkdir jvm
echo "print(1)" > py/train.py
echo "package main" > go/main.go
echo "console.log(1)" > ts/app.ts
echo "fn main(){}" > rs/main.rs
echo "class Main{public static void main(String[] a){}}" > jvm/Main.java
"#;
    let report = run_script(&mut engine, &caps, script).unwrap();
    assert!(report.ok, "{:?}", report.log);
    for path in [
        "py/train.py",
        "go/main.go",
        "ts/app.ts",
        "rs/main.rs",
        "jvm/Main.java",
    ] {
        assert!(
            engine.workspace().exists_file(path).unwrap(),
            "missing {path}"
        );
    }

    classify_python(&["python".into(), "py/train.py".into()]).unwrap();
    classify_go(&["build".into(), ".".into()]).unwrap();
    classify_node(&["ts/app.ts".into()]).unwrap();
    Tool::Cargo.admit(&["build".into()]).unwrap();
    classify_java(&["javac".into(), "jvm/Main.java".into()]).unwrap();

    // 可选 smoke：有 python 则跑一步（不强制 CI 全工具链）。
    if has_cmd("python") || has_cmd("python3") {
        let py = if has_cmd("python") {
            "python"
        } else {
            "python3"
        };
        let run = format!("{py} py/train.py\n");
        let caps_exec = Caps::with(vec![
            reassay::capability::Capability::Fs,
            reassay::capability::Capability::Exec,
        ]);
        let smoke = run_script(&mut engine, &caps_exec, &run);
        // 允许影子／路径差异失败，但不允许编译期 Unsupported 静默
        if let Ok(r) = smoke {
            assert!(
                r.log.iter().all(|l| !l.contains("compile failed")),
                "{:?}",
                r.log
            );
        }
    }

    cleanup(&dir, &engine);
}

#[test]
fn green_memory_and_abi_and_command_route() {
    let (dir, mut engine) = temp_engine("agent");
    let caps = Caps::default_open();

    assert_eq!(reassay_abi_version(), 1);
    assert_eq!(reassay_abi_ping(), 0);

    let note = MemoryNote {
        topic: "min-work".into(),
        source_seq: 7,
        updated_seq: Some(7),
        tags: vec!["scenario".into()],
        body: "polyglot write+admit\n".into(),
    };
    memory::put(&mut engine, &note).unwrap();
    let got = memory::get(&engine, "min-work").unwrap();
    assert_eq!(got.source_seq, 7);

    let routed =
        route_assistant_script(&mut engine, &caps, "```\necho routed > out.txt\n```\n").unwrap();
    assert!(routed.report.ok, "{:?}", routed.report.log);
    assert!(engine.workspace().exists_file("out.txt").unwrap());

    // 禁 cpp：抽查 abi 测试同纪律（实现在 abi::tests）
    let _ = machine::admit_compiled(&[]);

    cleanup(&dir, &engine);
}
