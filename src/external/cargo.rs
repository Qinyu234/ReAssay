use super::{plain, reject, validate_cwd, Shadow, ToolOutcome, CARGO};
use crate::engine::Engine;
#[cfg(test)]
use crate::instruction::StoredEvent;
use crate::surface::Surface;
use std::io;
use std::path::PathBuf;

/// `cargo` 自己声明写哪儿：`target/` 是构建产物，不是被保护的部分。
const CARGO_DERIVED: &[&str] = &["target"];

/// `cargo` 的本地子命令。
const CARGO_LOCAL: &[&str] = &[
    "build",
    "check",
    "clippy",
    "doc",
    "fmt",
    "run",
    "test",
    "bench",
    "clean",
    "metadata",
    "tree",
    "locate-project",
    "new",
    "init",
    "rustc",
];

/// 要动注册表的子命令：由 `Capability::Net` 授予，不在这里一刀切。
const CARGO_NETWORK: &[&str] = &[
    "add", "update", "install", "fetch", "publish", "login", "logout", "search", "vendor", "yank",
    "owner",
];

/// 这条 `cargo` 命令要不要出站。
pub fn needs_network_cargo(argv: &[String]) -> bool {
    argv.first()
        .map(|sub| CARGO_NETWORK.contains(&sub.as_str()))
        .unwrap_or(false)
}

/// `cargo` 的准入：本地子命令直接收，注册表命令要 `Net`。
pub fn classify_cargo(argv: &[String]) -> io::Result<()> {
    let Some(sub) = argv.first() else {
        return Err(reject("cargo needs a subcommand"));
    };
    if sub.starts_with('-') {
        return Err(reject(
            "cargo global options are not accepted; the wrapper sets them",
        ));
    }
    if !CARGO_LOCAL.contains(&sub.as_str()) && !CARGO_NETWORK.contains(&sub.as_str()) {
        return Err(reject(&format!(
            "cargo {sub} is outside the local subset we can merge"
        )));
    }
    Ok(())
}

/// 跑一条 `cargo` 命令：影子 → 比对 → 合并。
///
/// `target/` 由工具自己声明为派生面，所以构建产物不进链；世界通常只多出
/// `Cargo.lock` 一条指令。注册表命令要先授予 `Net`，否则强制离线。
pub fn run_cargo(engine: &mut Engine, argv: &[String], cwd: &str) -> io::Result<ToolOutcome> {
    classify_cargo(argv)?;
    validate_cwd(cwd)?;
    let state = engine.state_dir().to_path_buf();
    let shadow = Shadow::materialize(engine.workspace(), &state.join("shadow"))?;
    let surface = Surface::load(&state)?.with_derived(CARGO_DERIVED);
    let mut command = std::process::Command::new(CARGO);
    for arg in argv {
        command.arg(arg);
    }
    // 清单路径写死成影子里那份：不然 cargo 会**往上走**，世界没有 `Cargo.toml` 时
    // 找到影子外面（真实工作目录）的那一份，把别人的仓库编译一遍。这不是理论问题，
    // 实测把本仓库当成了构建目标。`--manifest-path` 让「世界里没有清单」变成一句
    // 干净的失败，而不是一次越界构建。
    command
        .arg("--manifest-path")
        .arg(plain(&shadow.work().join("Cargo.toml")));
    let work = shadow.work().join(cwd.split('/').collect::<PathBuf>());
    command
        .current_dir(if work.is_dir() {
            work
        } else {
            shadow.work().to_path_buf()
        })
        .env("CARGO_TERM_COLOR", "never")
        .env("CARGO_BUILD_INCREMENTAL", "false")
        .env("RUSTC_WRAPPER", "")
        .env("HOME", shadow.home())
        .env("XDG_CONFIG_HOME", shadow.home())
        .env("TMP", shadow.home())
        .env("TEMP", shadow.home());
    if !needs_network_cargo(argv) {
        command.env("CARGO_NET_OFFLINE", "true");
    }
    let output = command.output().map_err(|error| {
        io::Error::new(
            error.kind(),
            format!("cannot spawn {CARGO}: {error}; is it installed?"),
        )
    })?;
    // 先合并再报错：构建可能已经写出了一部分。
    let commands = shadow.merge(engine.workspace(), &surface)?;
    let mut seqs = Vec::with_capacity(commands.len());
    for command in commands {
        seqs.push(engine.execute(command)?);
    }
    let _ = crate::tool_map::record(engine.state_dir(), "cargo", argv, &seqs);
    let mut text = String::from_utf8_lossy(&output.stdout).into_owned();
    if !output.stderr.is_empty() {
        if !text.is_empty() && !text.ends_with('\n') {
            text.push('\n');
        }
        text.push_str(&String::from_utf8_lossy(&output.stderr));
    }
    if !output.status.success() {
        let code = output
            .status
            .code()
            .map(|code| code.to_string())
            .unwrap_or_else(|| output.status.to_string());
        return Err(io::Error::new(
            io::ErrorKind::Other,
            format!(
                "cargo {} failed (exit {code}): {}",
                argv.join(" "),
                text.trim()
            ),
        ));
    }
    Ok(ToolOutcome {
        merged: seqs.len(),
        seqs,
        text,
        ok: true,
        exit: "0".into(),
    })
}

#[cfg(test)]
mod cargo_tests {
    use super::*;

    fn argv(words: &[&str]) -> Vec<String> {
        words.iter().map(|w| w.to_string()).collect()
    }

    #[test]
    fn green_local_cargo_subcommands_are_admitted() {
        for sub in ["build", "run", "test", "fmt", "check", "clean"] {
            classify_cargo(&argv(&[sub])).unwrap();
            assert!(!needs_network_cargo(&argv(&[sub])));
        }
        for sub in ["add", "install", "publish"] {
            classify_cargo(&argv(&[sub])).unwrap();
            assert!(needs_network_cargo(&argv(&[sub])));
        }
        assert!(classify_cargo(&argv(&["fly"])).is_err());
    }

    #[test]
    fn green_cargo_build_merges_only_the_lockfile() {
        let root = std::env::temp_dir().join(format!(
            "reassay-cargo-{}-{}",
            std::process::id(),
            std::time::SystemTime::now()
                .duration_since(std::time::UNIX_EPOCH)
                .map(|d| d.as_nanos())
                .unwrap_or(0)
        ));
        let _ = std::fs::remove_dir_all(&root);
        std::fs::create_dir_all(&root).unwrap();
        let mut engine = Engine::open_as(&root, crate::user::UserId::local()).unwrap();
        engine
            .execute(StoredEvent::redirect(
                "Cargo.toml",
                b"[package]\nname = \"demo\"\nversion = \"0.1.0\"\nedition = \"2021\"\n\n[workspace]\n".to_vec(),
            ))
            .unwrap();
        engine
            .execute(StoredEvent::redirect(
                "src/main.rs",
                b"fn main() { println!(\"hi\"); }\n".to_vec(),
            ))
            .unwrap();

        let outcome = run_cargo(&mut engine, &argv(&["build", "--offline"]), "").unwrap();
        assert!(outcome.ok, "{}", outcome.text);
        // target/ 是工具声明的派生面：构建产物不进链，世界只多出 Cargo.lock
        assert_eq!(
            outcome.merged, 1,
            "expected only Cargo.lock to be merged, got {}",
            outcome.merged
        );
        assert!(engine.workspace().exists_file("Cargo.lock").unwrap());
        assert!(!engine.workspace().exists_file("target").unwrap());
        for path in engine.workspace().list().unwrap() {
            assert!(
                !path.starts_with("target/"),
                "target leaked into the world: {path}"
            );
        }
        let state = engine.state_dir().to_path_buf();
        let _ = std::fs::remove_dir_all(root);
        let _ = std::fs::remove_dir_all(state);
    }
}
