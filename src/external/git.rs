use super::{plain, reject, validate_cwd, Shadow, ToolOutcome, GIT};
use crate::engine::Engine;
use crate::surface::Surface;
#[cfg(test)]
use std::fs;
use std::io;
use std::path::PathBuf;

/// 只收本地子命令。表里没有的，准入期就拒。
const LOCAL: &[&str] = &[
    "init",
    "status",
    "diff",
    "log",
    "show",
    "rev-parse",
    "rev-list",
    "ls-files",
    "ls-tree",
    "show-ref",
    "reflog",
    "merge-base",
    "describe",
    "cat-file",
    "hash-object",
    "blame",
    "grep",
    "add",
    "commit",
    "commit-tree",
    "checkout",
    "checkout-index",
    "switch",
    "restore",
    "reset",
    "clean",
    "rm",
    "mv",
    "merge",
    "merge-file",
    "stash",
    "rebase",
    "cherry-pick",
    "revert",
    "apply",
    "format-patch",
    "update-index",
    "write-tree",
    "read-tree",
    "update-ref",
    "symbolic-ref",
    "branch",
    "tag",
];

/// 出站的子命令：**不是禁令**，由 `Capability::Net` 一次授予即可（见 `docs/06`）。
/// 表里没有的（`submodule`、`worktree`、`remote`、`lfs`…）照样拒，理由和未知子命令一样：
/// 它们的世界影响不在「工作树里的文件增删改」这一档里。
const NETWORK: &[&str] = &["push", "pull", "fetch", "clone", "ls-remote"];

/// 会换掉库目录、工作树或执行体的开关：由本模块统一设置，不收调用方的。
const FORBIDDEN: &[&str] = &[
    "--git-dir",
    "--work-tree",
    "--exec-path",
    "--upload-pack",
    "--receive-pack",
    "--config-env",
    "--namespace",
    "--super-prefix",
];

/// 提交身份：固定值，不读宿主全局配置，同样的世界产出同样的字节。
const COMMITTER: &str = "reassay";
const COMMITTER_MAIL: &str = "reassay@localhost";

/// 每条命令都注入的配置：关掉钩子、分页器、换行转换、交互面。
///
/// 换行转换必须有：宿主机的 system config 常见 `core.autocrlf=true`，
/// 那样 git 存进去的字节和检出来的字节不是同一份，差分就会凭空多出改动，
/// 「精确还原前像」也就不成立了。
const HARDENING: &[&str] = &[
    "core.hooksPath=",
    "core.pager=cat",
    "core.fsmonitor=",
    "core.autocrlf=false",
    "core.safecrlf=false",
    "core.eol=lf",
    "core.symlinks=false",
    "protocol.ext.allow=never",
    "credential.helper=",
    "advice.detachedHead=false",
    "log.showSignature=false",
    "color.ui=false",
];

/// 这条命令要不要出站。不是「许不许用」，而是「要不要先授予 `Net`」。
pub fn needs_network(argv: &[String]) -> bool {
    argv.first()
        .map(|sub| NETWORK.contains(&sub.as_str()))
        .unwrap_or(false)
}

/// 会重写远端历史的形状：这类后果在我们这边**没有逆元**，故不进「一次授予」那一层。
///
/// 判据：远端引用被改/删之后，世界这部分是干净的，但远端已经回不去了。
/// 返回的是给日志和 denial 的那句话，`None` 表示这条 `push` 不在此列。
pub fn destructive(argv: &[String]) -> Option<&'static str> {
    if argv.first().map(String::as_str) != Some("push") {
        return None;
    }
    for arg in &argv[1..] {
        let flag = arg.as_str();
        if flag == "--force"
            || flag == "-f"
            || flag == "--delete"
            || flag == "--mirror"
            || flag == "--force-with-lease"
            || flag.starts_with("--force-with-lease=")
            || flag.starts_with("--force=")
        {
            return Some("rewrites the remote history; there is no inverse on that side");
        }
        // `+refspec` 与 `:ref`（删远端引用）是同一个意思的另一种拼法。
        if flag.starts_with('+') || (flag.starts_with(':') && flag.len() > 1) {
            return Some("rewrites or deletes a remote ref; there is no inverse on that side");
        }
    }
    None
}

/// 编译期准入：这条外部命令能不能变成一串 `fs.*`。
pub fn classify_git(argv: &[String]) -> io::Result<()> {
    let Some(sub) = argv.first() else {
        return Err(reject("git needs a subcommand"));
    };
    if sub.starts_with('-') {
        return Err(reject(
            "git global options are not accepted; the wrapper sets them",
        ));
    }
    // 出站的也收：网络是常规外部，由 `Capability::Net` 授予，不在这里一刀切。
    if !NETWORK.contains(&sub.as_str()) && !LOCAL.contains(&sub.as_str()) {
        return Err(reject(&format!(
            "git {sub} is outside the local subset we can merge"
        )));
    }
    for arg in &argv[1..] {
        if arg == "-C" || arg == "-c" {
            return Err(reject(&format!(
                "{arg} is not accepted; the wrapper sets git's paths and config"
            )));
        }
        // `rebase --exec` 跑的是任意命令，和 difftool/gui 同一类：起什么由参数决定。
        if sub == "rebase" && (arg == "-x" || arg == "--exec" || arg.starts_with("--exec=")) {
            return Err(reject(
                "rebase --exec spawns arbitrary commands and is refused; use plain rebase",
            ));
        }
        if FORBIDDEN
            .iter()
            .any(|flag| arg == flag || arg.starts_with(&format!("{flag}=")))
        {
            return Err(reject(&format!(
                "{arg} is not accepted; the wrapper sets git's paths"
            )));
        }
    }
    Ok(())
}

/// 跑一条 git 命令：影子 → 比对 → 逐条合并进链。
pub fn run_git(engine: &mut Engine, argv: &[String], cwd: &str) -> io::Result<ToolOutcome> {
    classify_git(argv)?;
    validate_cwd(cwd)?;
    let state = engine.state_dir().to_path_buf();
    let vcs = state.join("vcs");
    let shadow = Shadow::materialize(engine.workspace(), &state.join("shadow"))?;
    let mut command = std::process::Command::new(GIT);
    command.arg("--no-pager");
    for setting in HARDENING {
        command.arg("-c").arg(setting);
    }
    command.arg(format!("--git-dir={}", plain(&vcs)));
    command.arg(format!("--work-tree={}", plain(&shadow.work())));
    for arg in argv {
        command.arg(arg);
    }
    let work = shadow.work().join(cwd.split('/').collect::<PathBuf>());
    command
        .current_dir(if work.is_dir() {
            work
        } else {
            shadow.work().to_path_buf()
        })
        // 环境变量与上面的开关写同一组值：git 的 config 里可能留着上一次影子的
        // `core.worktree`（`init` 会写），而环境变量优先级高于 config。
        .env("GIT_DIR", plain(&vcs))
        .env("GIT_WORK_TREE", plain(&shadow.work()))
        .env("GIT_CONFIG_NOSYSTEM", "1")
        .env("GIT_CONFIG_GLOBAL", shadow.empty().join("gitconfig"))
        .env("GIT_TERMINAL_PROMPT", "0")
        .env("GIT_ASKPASS", "")
        .env("GIT_PAGER", "cat")
        .env("PAGER", "cat")
        // 网络不是禁令（见 docs/06）：常规外部，一次 `Net` 授予即可。
        // 只排掉 `ext::` 这类「协议其实是起进程」的口子。
        .env("GIT_ALLOW_PROTOCOL", "https:git:file")
        // 提交身份固定下来：不读宿主全局配置，同样的世界产出同样的字节。
        .env("GIT_AUTHOR_NAME", COMMITTER)
        .env("GIT_AUTHOR_EMAIL", COMMITTER_MAIL)
        .env("GIT_COMMITTER_NAME", COMMITTER)
        .env("GIT_COMMITTER_EMAIL", COMMITTER_MAIL)
        .env("HOME", shadow.home())
        .env("XDG_CONFIG_HOME", shadow.home())
        .env("EDITOR", "true");
    let output = command.output().map_err(|error| {
        io::Error::new(
            error.kind(),
            format!("cannot spawn {GIT}: {error}; is it installed?"),
        )
    })?;

    // 先合并再报错：进程可能已经改了一半，那半也要进链。
    let commands = shadow.merge(engine.workspace(), &Surface::load(&state)?)?;
    let mut seqs = Vec::with_capacity(commands.len());
    for command in commands {
        seqs.push(engine.execute(command)?);
    }
    let _ = crate::tool_map::record(engine.state_dir(), "git", argv, &seqs);

    let mut text = String::from_utf8_lossy(&output.stdout).into_owned();
    if !output.stderr.is_empty() {
        if !text.is_empty() && !text.ends_with('\n') {
            text.push('\n');
        }
        text.push_str(&String::from_utf8_lossy(&output.stderr));
    }
    let merged = seqs.len();
    let ok = output.status.success();
    if !ok {
        let code = output
            .status
            .code()
            .map(|code| code.to_string())
            .unwrap_or_else(|| output.status.to_string());
        return Err(io::Error::new(
            io::ErrorKind::Other,
            format!(
                "git {} failed (exit {code}): {}",
                argv.join(" "),
                text.trim()
            ),
        ));
    }
    Ok(ToolOutcome {
        merged,
        seqs,
        text,
        ok,
        exit: "0".into(),
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::instruction::StoredEvent;
    use crate::surface::Surface;

    fn argv(words: &[&str]) -> Vec<String> {
        words.iter().map(|w| w.to_string()).collect()
    }

    /// 状态根必须在子树外；影子也放那里，否则影子的文件会被当成世界的新增。
    fn engine(name: &str, files: &[(&str, &str)]) -> (PathBuf, Engine) {
        let root = std::env::temp_dir().join(format!(
            "reassay-external-{name}-{}-{}",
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

    fn shadow_of(engine: &Engine) -> Shadow {
        Shadow::materialize(engine.workspace(), &engine.state_dir().join("shadow")).unwrap()
    }

    fn cleanup(root: PathBuf, engine: &Engine) {
        let state = engine.state_dir().to_path_buf();
        let _ = fs::remove_dir_all(root);
        let _ = fs::remove_dir_all(state);
    }

    #[test]
    fn green_local_subcommands_are_admitted() {
        for sub in [
            "init", "status", "diff", "log", "checkout", "reset", "merge", "commit", "clean",
        ] {
            classify_git(&argv(&[sub])).unwrap();
        }
        classify_git(&argv(&["checkout", "--", "a.txt"])).unwrap();
        classify_git(&argv(&["reset", "--hard", "HEAD"])).unwrap();
    }

    #[test]
    fn green_network_subcommands_are_admitted_and_flagged() {
        for sub in ["push", "pull", "fetch", "clone", "ls-remote"] {
            classify_git(&argv(&[sub])).unwrap();
            assert!(needs_network(&argv(&[sub])), "{sub} should need a grant");
        }
        for sub in ["status", "checkout", "init", "commit"] {
            assert!(!needs_network(&argv(&[sub])), "{sub} is local");
        }
        // 两张表里都没有的子命令，准入期就拒（不是网络问题）
        for sub in ["st", "submodule", "worktree", "remote"] {
            let error = classify_git(&argv(&[sub])).unwrap_err();
            assert!(
                error.to_string().contains("local subset"),
                "{sub} should be outside the subset, got {error}"
            );
        }
    }

    #[test]
    fn red_force_push_shapes_are_destructive() {
        // 普通 `push` 只是一次出站；重写/删远端引用的是另一回事。
        assert!(destructive(&argv(&["push", "origin", "main"])).is_none());
        assert!(destructive(&argv(&["pull"])).is_none());
        for words in [
            vec!["push", "--force", "origin", "main"],
            vec!["push", "-f", "origin", "main"],
            vec!["push", "--force-with-lease", "origin", "main"],
            vec!["push", "--force-with-lease=main:abc", "origin", "main"],
            vec!["push", "--delete", "origin", "main"],
            vec!["push", "--mirror", "origin"],
            vec!["push", "origin", "+main"],
            vec!["push", "origin", ":main"],
        ] {
            let reason = destructive(&argv(&words))
                .unwrap_or_else(|| panic!("{words:?} should be destructive"));
            assert!(
                reason.contains("remote"),
                "{words:?} reason should say what breaks: {reason}"
            );
        }
    }

    #[test]
    fn red_global_options_are_not_taken_from_the_caller() {
        for words in [
            vec!["-c", "core.hooksPath=x", "status"],
            vec!["-C", "..", "status"],
            vec!["--git-dir", "x", "status"],
            vec!["status", "--git-dir=x"],
            vec!["status", "--work-tree=/tmp"],
        ] {
            assert!(
                classify_git(&argv(&words)).is_err(),
                "expected refusal for {words:?}"
            );
        }
    }

    #[test]
    fn red_git_must_run_inside_the_world() {
        assert!(validate_cwd("").is_ok());
        assert!(validate_cwd("sub/dir").is_ok());
        assert!(validate_cwd("..").is_err());
        assert!(validate_cwd("sub/../../x").is_err());
        assert!(validate_cwd(".git").is_err());
    }

    #[test]
    fn red_rebase_exec_is_refused_but_plain_rebase_is_not() {
        // 文档说 `rebase` 收、`rebase --exec` 拒：区别就在这个开关上。
        classify_git(&argv(&["rebase", "main"])).unwrap();
        for words in [
            vec!["rebase", "--exec", "sh -c ls", "main"],
            vec!["rebase", "-x", "make", "main"],
            vec!["rebase", "--exec=make", "main"],
        ] {
            let error = classify_git(&argv(&words)).unwrap_err();
            assert!(
                error.to_string().contains("arbitrary commands"),
                "{words:?} should be refused for --exec, got {error}"
            );
        }
    }

    #[test]
    fn green_merge_reports_added_changed_and_removed() {
        let (root, engine) = engine(
            "merge",
            &[
                ("keep.txt", "same"),
                ("edit.txt", "old"),
                ("gone.txt", "bye"),
            ],
        );
        let shadow = shadow_of(&engine);
        fs::write(shadow.work().join("new.txt"), b"fresh").unwrap();
        fs::write(shadow.work().join("edit.txt"), b"new").unwrap();
        fs::remove_file(shadow.work().join("gone.txt")).unwrap();

        let commands = shadow
            .merge(engine.workspace(), &Surface::default())
            .unwrap();
        assert_eq!(
            commands,
            vec![
                StoredEvent::redirect("edit.txt", b"new".to_vec()),
                StoredEvent::redirect("new.txt", b"fresh".to_vec()),
                StoredEvent::rm("gone.txt"),
            ]
        );
        // 影子随 Drop 一起消失，不留临时目录
        let kept = shadow.root.clone();
        drop(shadow);
        assert!(!kept.exists());
        cleanup(root, &engine);
    }

    #[test]
    fn green_declared_derived_surface_is_not_merged() {
        let (root, engine) = engine("derived", &[("src/main.rs", "fn main() {}")]);
        let shadow = shadow_of(&engine);
        fs::create_dir_all(shadow.work().join("target/debug")).unwrap();
        fs::write(shadow.work().join("target/debug/app.exe"), b"MZ").unwrap();
        fs::write(shadow.work().join("src/main.rs"), b"fn main() { }").unwrap();

        let commands = shadow
            .merge(engine.workspace(), &Surface::parse("target/"))
            .unwrap();
        assert_eq!(
            commands,
            vec![StoredEvent::redirect(
                "src/main.rs",
                b"fn main() { }".to_vec()
            )],
            "target/ is declared derived, so its files never enter the chain"
        );
        // 不声明就照常合并：派生面是声明出来的，不是按名字猜出来的。
        assert_eq!(
            shadow
                .merge(engine.workspace(), &Surface::default())
                .unwrap()
                .len(),
            2
        );
        cleanup(root, &engine);
    }

    #[test]
    fn green_no_change_means_no_commands() {
        let (root, engine) = engine("noop", &[("a.txt", "a")]);
        let shadow = shadow_of(&engine);
        assert!(shadow
            .merge(engine.workspace(), &Surface::default())
            .unwrap()
            .is_empty());
        cleanup(root, &engine);
    }

    #[test]
    fn green_hidden_path_is_restored_before_writing() {
        let (root, mut engine) = engine("hidden", &[("a.txt", "a")]);
        engine.execute(StoredEvent::rm("a.txt")).unwrap();
        let shadow = shadow_of(&engine);
        // 隐藏的文件不在世界里，影子没有它；git 重新写出它时先复原再写。
        fs::write(shadow.work().join("a.txt"), b"back").unwrap();
        let commands = shadow
            .merge(engine.workspace(), &Surface::default())
            .unwrap();
        assert_eq!(
            commands,
            vec![
                StoredEvent::rm_undo("a.txt"),
                StoredEvent::redirect("a.txt", b"back".to_vec()),
            ]
        );
        cleanup(root, &engine);
    }

    fn git_is_installed() -> bool {
        std::process::Command::new("git")
            .arg("--version")
            .output()
            .map(|out| out.status.success())
            .unwrap_or(false)
    }

    #[test]
    fn green_git_checkout_restores_the_world() {
        if !git_is_installed() {
            return;
        }
        let (root, mut engine) = engine("git", &[("tracked.txt", "one\n")]);

        run_git(&mut engine, &argv(&["init"]), "").unwrap();
        run_git(&mut engine, &argv(&["add", "tracked.txt"]), "").unwrap();
        // 提交身份由 wrapper 注入，所以这里不需要 -c user.name=...
        let committed = run_git(&mut engine, &argv(&["commit", "-m", "one"]), "").unwrap();
        assert!(committed.ok, "{}", committed.text);
        assert_eq!(
            committed.merged, 0,
            "commit only moves git's own state, not the world"
        );

        // 仓库自己写着 autocrlf=true：换行转换一旦漏进差分，下面这次「原样取出」
        // 就会凭空多出一条改动。
        let config = engine.state_dir().join("vcs").join("config");
        let mut text = fs::read_to_string(&config).unwrap();
        text.push_str("\n[core]\n\tautocrlf = true\n");
        fs::write(&config, text).unwrap();
        let untouched =
            run_git(&mut engine, &argv(&["checkout", "--", "tracked.txt"]), "").unwrap();
        assert_eq!(
            untouched.merged, 0,
            "a checkout of unchanged bytes must not invent a diff"
        );
        assert_eq!(engine.workspace().read("tracked.txt").unwrap(), "one\n");

        // 世界被改脏，再用 git 从库里取回
        engine
            .execute(StoredEvent::redirect("tracked.txt", b"dirty\n".to_vec()))
            .unwrap();
        let outcome = run_git(&mut engine, &argv(&["checkout", "--", "tracked.txt"]), "").unwrap();
        assert!(outcome.ok, "{}", outcome.text);
        assert_eq!(
            engine.workspace().read("tracked.txt").unwrap(),
            "one\n",
            "git checkout should restore the world through fs.redirect"
        );
        // 合并进来的每一条都能撤销
        for seq in outcome.seqs.iter().rev() {
            engine.undo(*seq).unwrap();
        }
        assert_eq!(engine.workspace().read("tracked.txt").unwrap(), "dirty\n");
        cleanup(root, &engine);
    }
}
