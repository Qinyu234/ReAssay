use super::{reject, run_in_shadow, validate_cwd, Program, Target, ToolOutcome};
use crate::engine::Engine;
use std::io;

/// `go` 的本地子命令：只动影子工作树，或只读工具链自身的信息。
const GO_LOCAL: &[&str] = &[
    "build", "run", "test", "vet", "fmt", "doc", "env", "version", "list", "clean", "mod",
];

/// 要动模块代理的子命令：由 `Capability::Net` 授予，不在这里一刀切。
const GO_NETWORK: &[&str] = &["get", "install"];

/// `go mod` 里要出站的动词：`tidy` / `download` 都得问模块代理。
const GO_MOD_NETWORK: &[&str] = &["tidy", "download"];

/// 这条 `go` 命令要不要出站。
pub fn needs_network_go(argv: &[String]) -> bool {
    match argv.first().map(String::as_str) {
        Some(sub) if GO_NETWORK.contains(&sub) => true,
        Some("mod") => argv
            .get(1)
            .map(|verb| GO_MOD_NETWORK.contains(&verb.as_str()))
            .unwrap_or(false),
        _ => false,
    }
}

/// `go` 的构建缓存与模块缓存：钉在 `<state>/deps/go`，**不**跟着影子的 home 走。
///
/// 影子的 `LOCALAPPDATA` 每次都是新目录，缓存放在那里就等于每次冷启动：5×2 实测
/// 同一份 `main.go` 被 `go run` 编译六遍，82 秒里 80 秒花在这上面。缓存是工具链
/// 的、内容寻址的（输入一样才命中），放在世界外面既不进链，也不改产物字节。
fn cache_env(engine: &Engine) -> io::Result<Vec<(String, String)>> {
    let root = crate::external::deps_dir(engine.state_dir()).join("go");
    let build = root.join("build");
    let module = root.join("module");
    std::fs::create_dir_all(&build)?;
    std::fs::create_dir_all(&module)?;
    Ok(vec![
        ("GOCACHE".to_string(), build.to_string_lossy().into_owned()),
        (
            "GOMODCACHE".to_string(),
            module.to_string_lossy().into_owned(),
        ),
    ])
}

/// `go` 的准入：本地子命令直接收，模块代理命令要 `Net`。
///
/// `generate` 会执行源码里写的任意命令，世界影响不在「文件的增删改」这一档里，
/// 所以连 `Net` 也不给，准入期就拒。`gofmt` 是另一个程序，不走这里。
pub fn classify_go(argv: &[String]) -> io::Result<()> {
    let Some(sub) = argv.first() else {
        return Err(reject("go needs a subcommand"));
    };
    if sub.starts_with('-') {
        return Err(reject(
            "go global options are not accepted; the wrapper sets them",
        ));
    }
    if sub == "generate" {
        return Err(reject(
            "go generate runs arbitrary commands and is outside the local subset we can merge",
        ));
    }
    if !GO_LOCAL.contains(&sub.as_str()) && !GO_NETWORK.contains(&sub.as_str()) {
        return Err(reject(&format!(
            "go {sub} is outside the local subset we can merge"
        )));
    }
    Ok(())
}

/// 跑一条 `go` 命令：影子 → 比对 → 合并。
///
/// `go` 的构建缓存写在项目外（`GOCACHE`），编译产物写在项目内，所以这里声明
/// `derived: &[]`：产物算世界内容，缓存本来就不在影子工作树里。
///
/// 本地命令补 `GOPROXY=off` + `GOTOOLCHAIN=local`：前者让误触的网络快速失败，
/// 后者堵住唯一还会出站的口子（`go.mod` 带 `toolchain` 行时自动下工具链）。
/// 要出站的命令（`get`/`install`/`mod tidy`）这两条都不加。
pub fn run_go(engine: &mut Engine, argv: &[String], cwd: &str) -> io::Result<ToolOutcome> {
    classify_go(argv)?;
    validate_cwd(cwd)?;
    let mut env: Vec<(String, String)> = vec![
        ("GOFLAGS".to_string(), String::new()),
        ("GOTELEMETRY".to_string(), "off".to_string()),
    ];
    env.extend(cache_env(engine)?);
    if !needs_network_go(argv) {
        env.push(("GOPROXY".to_string(), "off".to_string()));
        env.push(("GOTOOLCHAIN".to_string(), "local".to_string()));
    }
    run_in_shadow(
        engine,
        Program {
            target: Target::OnPath("go"),
            args: argv.to_vec(),
            cwd: cwd.to_string(),
            derived: &[],
            env,
            home_env: &["APPDATA", "LOCALAPPDATA", "USERPROFILE"],
            tolerate_failure: false,
            deps: false,
        },
    )
}

#[cfg(test)]
mod go_tests {
    use super::*;
    use crate::instruction::StoredEvent;
    use std::fs;
    use std::path::PathBuf;

    fn argv(words: &[&str]) -> Vec<String> {
        words.iter().map(|w| w.to_string()).collect()
    }

    /// 状态根必须在子树外；影子也放那里，否则影子的文件会被当成世界的新增。
    fn engine(name: &str, files: &[(&str, &str)]) -> (PathBuf, Engine) {
        let root = std::env::temp_dir().join(format!(
            "reassay-external-go-{name}-{}-{}",
            std::process::id(),
            std::time::SystemTime::now()
                .duration_since(std::time::UNIX_EPOCH)
                .map(|d| d.as_nanos())
                .unwrap_or(0)
        ));
        let _ = fs::remove_dir_all(&root);
        fs::create_dir_all(&root).unwrap();
        let mut engine = Engine::open_as(&root, crate::user::UserId::local()).unwrap();
        for (path, content) in files {
            engine
                .execute(StoredEvent::redirect(*path, content.as_bytes().to_vec()))
                .unwrap();
        }
        (root, engine)
    }

    fn cleanup(root: PathBuf, engine: &Engine) {
        let state = engine.state_dir().to_path_buf();
        let _ = fs::remove_dir_all(root);
        let _ = fs::remove_dir_all(state);
    }

    fn go_is_installed() -> bool {
        std::process::Command::new("go")
            .arg("version")
            .output()
            .map(|out| out.status.success())
            .unwrap_or(false)
    }

    #[test]
    fn green_local_go_subcommands_are_admitted() {
        for sub in [
            "build", "run", "test", "vet", "fmt", "doc", "env", "version", "list", "clean", "mod",
        ] {
            classify_go(&argv(&[sub])).unwrap();
            assert!(!needs_network_go(&argv(&[sub])), "{sub} is local");
        }
        classify_go(&argv(&["build", "-o", "app.exe"])).unwrap();
        classify_go(&argv(&["mod", "init"])).unwrap();
        assert!(!needs_network_go(&argv(&["mod", "init"])));
    }

    #[test]
    fn green_network_go_subcommands_are_admitted_and_flagged() {
        for sub in ["get", "install"] {
            classify_go(&argv(&[sub])).unwrap();
            assert!(needs_network_go(&argv(&[sub])), "{sub} should need a grant");
        }
        for verb in ["tidy", "download"] {
            classify_go(&argv(&["mod", verb])).unwrap();
            assert!(
                needs_network_go(&argv(&["mod", verb])),
                "go mod {verb} should need a grant"
            );
        }
        // 只给 `mod` 本身、没有动词时仍算本地（准入只看第一段）
        assert!(!needs_network_go(&argv(&["mod"])));
    }

    #[test]
    fn red_go_generate_is_refused() {
        let error = classify_go(&argv(&["generate"])).unwrap_err();
        assert!(
            error.to_string().contains("arbitrary commands"),
            "go generate must be refused for running arbitrary commands, got {error}"
        );
    }

    #[test]
    fn red_unknown_go_subcommands_are_refused() {
        for sub in ["fly", "tool", "work", "telemetry", "help"] {
            let error = classify_go(&argv(&[sub])).unwrap_err();
            assert!(
                error.to_string().contains("local subset"),
                "{sub} should be outside the subset, got {error}"
            );
        }
        assert!(classify_go(&[]).is_err());
    }

    #[test]
    fn red_global_options_are_not_taken_from_the_caller() {
        for words in [
            vec!["-C", "sub", "build"],
            vec!["-v", "build"],
            vec!["--version"],
            vec!["-modfile=x.mod", "build"],
        ] {
            assert!(
                classify_go(&argv(&words)).is_err(),
                "expected refusal for {words:?}"
            );
        }
    }

    #[test]
    fn green_go_build_merges_the_binary_and_every_seq_undoes() {
        if !go_is_installed() {
            return;
        }
        let (root, mut engine) = engine(
            "build",
            &[
                ("go.mod", "module demo\n"),
                ("main.go", "package main\n\nfunc main() {}\n"),
            ],
        );
        let before = engine.workspace().list().unwrap();

        let outcome = run_go(&mut engine, &argv(&["build", "-o", "app.exe"]), "").unwrap();
        assert!(outcome.ok, "{}", outcome.text);
        assert!(
            outcome.merged >= 1,
            "the built binary must be merged as world content, got {} commands",
            outcome.merged
        );
        // `derived: &[]`：产物算世界内容，所以它必须真的进了世界
        assert!(engine.workspace().exists_file("app.exe").unwrap());

        // 每一条合并指令都能撤销，撤完回到构建前的文件集合。
        for seq in outcome.seqs.iter().rev() {
            engine.undo(*seq).unwrap();
        }
        assert_eq!(
            engine.workspace().list().unwrap(),
            before,
            "undoing every merged seq should restore the original file set"
        );
        cleanup(root, &engine);
    }
}
