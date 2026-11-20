//! 用 **CLI** 做一次开发：这就是「纯使用 ReAssay 能不能写软件」的验收。
//!
//! init → 写文件 → 改坏 → 跑（不该出结果）→ 改好 → 跑（出结果）→ undo → 跑（又不出）→ verify。
//! 全程只碰 `reassay` 命令，不碰内核 API。
use std::path::PathBuf;
use std::process::{Command, Output};
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{SystemTime, UNIX_EPOCH};

static NEXT: AtomicU64 = AtomicU64::new(0);

fn bin() -> &'static str {
    env!("CARGO_BIN_EXE_reassay")
}

fn temp_root(tag: &str) -> PathBuf {
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos())
        .unwrap_or(0);
    let seq = NEXT.fetch_add(1, Ordering::Relaxed);
    let root = std::env::temp_dir().join(format!(
        "reassay-cli-{tag}-{}-{nanos}-{seq}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&root);
    let _ = std::fs::remove_dir_all(root.with_extension("reassay"));
    root
}

fn cli(args: &[&str]) -> Output {
    Command::new(bin())
        .args(args)
        .output()
        .expect("spawn reassay")
}

fn stdout(out: &Output) -> String {
    String::from_utf8_lossy(&out.stdout).to_string()
}

/// 脚本**不能**写进世界里：世界目录下多出来的文件不在链上，`verify` 会立刻报不一致。
fn script(name: &str, body: &str) -> PathBuf {
    let path =
        std::env::temp_dir().join(format!("reassay-cli-script-{}-{name}", std::process::id()));
    std::fs::write(&path, body).expect("write script");
    path
}

fn python() -> bool {
    Command::new("python")
        .args(["-c", "import sys"])
        .output()
        .map(|out| out.status.success())
        .unwrap_or(false)
}

const SOURCE: &str = "DIVISOR = 1000\n\n\ndef fee(cents, bp):\n    return cents * bp // DIVISOR\n\n\nprint(\"fee=\" + str(fee(47020, 250)))\n";

#[test]
fn green_cli_development_loop() {
    if !python() {
        eprintln!("跳过：PATH 上没有可用 python");
        return;
    }
    let root = temp_root("dev");
    let root_text = root.to_string_lossy().to_string();

    let out = cli(&["init", &root_text]);
    assert!(out.status.success(), "init: {}", stdout(&out));

    let out = cli(&["write", &root_text, "dev/fee.py", SOURCE]);
    assert!(out.status.success(), "write: {}", stdout(&out));

    let bad = script(
        "bad.script",
        "sed -i 1c \"DIVISOR = 1000 +\" dev/fee.py\npython dev/fee.py\n",
    );
    let out = cli(&["agent", &root_text, bad.to_str().unwrap(), "exec"]);
    assert!(
        !stdout(&out).contains("fee=1175"),
        "改坏之后不该算出正确结果：{}",
        stdout(&out)
    );

    let good = script(
        "good.script",
        "sed -i 1c \"DIVISOR = 10000\" dev/fee.py\npython dev/fee.py\n",
    );
    let out = cli(&["agent", &root_text, good.to_str().unwrap(), "exec"]);
    let text = stdout(&out);
    assert!(out.status.success(), "改好那次应当成功：{text}");
    assert!(text.contains("fee=1175"), "改好后要算出 1175：{text}");

    let out = cli(&["records", &root_text]);
    let seq = stdout(&out)
        .lines()
        .rev()
        .find(|line| line.contains("\tinstruction\t"))
        .and_then(|line| line.split('\t').next())
        .map(str::to_string)
        .expect("at least one instruction");
    let out = cli(&["undo", &root_text, &seq]);
    assert!(out.status.success(), "undo {seq}: {}", stdout(&out));

    let run = script("run.script", "python dev/fee.py\n");
    let out = cli(&["agent", &root_text, run.to_str().unwrap(), "exec"]);
    assert!(
        !stdout(&out).contains("fee=1175"),
        "撤掉修复之后不该再算出 1175：{}",
        stdout(&out)
    );

    let out = cli(&["verify", &root_text]);
    let text = stdout(&out);
    assert!(out.status.success(), "verify: {text}");
    assert!(text.contains("matched=true"), "verify 要 matched：{text}");

    let _ = std::fs::remove_dir_all(&root);
    let _ = std::fs::remove_dir_all(root.with_extension("reassay"));
}

#[test]
fn red_init_refuses_an_existing_ledger_and_reset_clears_both() {
    let root = temp_root("init");
    let root_text = root.to_string_lossy().to_string();

    assert!(cli(&["init", &root_text]).status.success());
    assert!(cli(&["write", &root_text, "a.txt", "x"]).status.success());

    let again = cli(&["init", &root_text]);
    assert!(!again.status.success(), "已有账本时 init 必须拒绝");
    assert!(
        String::from_utf8_lossy(&again.stderr).contains("reset"),
        "拒绝时要点名 reset"
    );

    assert!(cli(&["reset", &root_text]).status.success());
    let out = cli(&["init", &root_text]);
    assert!(
        out.status.success(),
        "reset 之后 init 应重新通过：{}",
        stdout(&out)
    );
    let out = cli(&["records", &root_text]);
    assert!(
        stdout(&out).trim().is_empty(),
        "reset 后不该有旧记录：{}",
        stdout(&out)
    );

    let _ = std::fs::remove_dir_all(&root);
    let _ = std::fs::remove_dir_all(root.with_extension("reassay"));
}
