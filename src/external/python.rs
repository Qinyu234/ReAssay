//! python 工具：脚本在世界的副本里跑，字节码目录是派生面；pip/uv 先过准入。
//!
//! 解释器只收「脚本路径」一种运行形态：`-c` 是内联代码（不是文件），`-m` 除
//! `compileall`/`venv` 外都可能是任意包。`pip` 只拒指向远端的索引开关；`uv` 只收
//! 本地子集，`tool` 装进用户 home，不在世界里。

use super::{reject, Target, ToolOutcome};
use crate::engine::Engine;
use std::io;

/// python 解释器的三种叫法。
const PYTHON: &[&str] = &["python", "python3", "py"];

/// pip 的两种叫法。
const PIP: &[&str] = &["pip", "pip3"];

/// `python -m` 只放行这两个：其余模块可能来自任意包。
const PYTHON_MODULES: &[&str] = &["compileall", "venv"];

/// pip 里不碰网络的子命令；其余子命令一律按出站算。
const PIP_OFFLINE: &[&str] = &["uninstall", "list", "freeze"];

/// 这些开关指向任意远端（`-i`/`-f` 是长写的短形式），指向哪里不可复现，直接拒。
const PIP_REMOTE: &[&str] = &[
    "--index-url",
    "--extra-index-url",
    "--find-links",
    "--trusted-host",
    "-i",
    "-f",
];

/// uv 收的子命令；`tool` 装进用户 home，不在世界里，所以拒。
///
/// `lock` 写的是 `uv.lock`——那正是「入站锁版本」要留下的文件，所以它属于本地子集，
/// 同时要 `Net`（解析版本要问索引）。
const UV_LOCAL: &[&str] = &["run", "sync", "pip", "venv", "lock"];

/// `uv python` 下收的子命令：`find`/`list` 只读，`pin` 写 `.python-version`（世界内容）。
///
/// `install`/`uninstall` 把解释器装到用户 home，世界外，拒。
const UV_PYTHON: &[&str] = &["find", "list", "pin"];

/// uv 要出站的子命令。
const UV_NETWORK: &[&str] = &["sync", "pip", "lock"];

/// 字节码目录由工具自己声明：派生面不进链。
/// 派生面：字节码与本机虚拟环境。`.venv` 也在这里——它是点开头的目录，本来就
/// 进不了世界（`resolve` 拒绝点开头的路径段），声明成派生面之后 `uv venv` 不再因为
/// 「写出的副本进不了世界」而整条失败。
const PYTHON_DERIVED: &[&str] = &["__pycache__", ".venv"];

/// python 家族的准入：脚本形态直接收，pip 只拒远端开关，uv 只收本地子集。
///
/// `argv` 是**整条命令**：`argv[0]` 是程序名（`python`/`python3`/`py`/`pip`/
/// `pip3`/`uv`），后面才是参数。解释器只认「脚本路径」这一种运行形态：
/// `-c` 是内联代码，`-m` 除 `compileall`/`venv` 外都可能是任意包。
pub fn classify_python(argv: &[String]) -> io::Result<()> {
    let Some((program, rest)) = argv.split_first() else {
        return Err(reject("python needs an interpreter or a script"));
    };
    let program = program.as_str();
    if PYTHON.contains(&program) {
        classify_interpreter(rest)
    } else if PIP.contains(&program) {
        classify_pip(rest)
    } else if program == "uv" {
        classify_uv(rest)
    } else {
        Err(reject(&format!(
            "{program} is not python/pip/uv; the wrapper dispatches by program name"
        )))
    }
}

/// 解释器只认 `python [脚本] [脚本参数...]`。
fn classify_interpreter(rest: &[String]) -> io::Result<()> {
    let Some(first) = rest.first() else {
        return Err(reject("python needs a script"));
    };
    let first = first.as_str();
    if first == "-c" {
        return Err(reject("python -c is inline code, not a file"));
    }
    if first == "-m" {
        let module = rest
            .get(1)
            .map(String::as_str)
            .ok_or_else(|| reject("python -m needs a module"))?;
        if !PYTHON_MODULES.contains(&module) {
            return Err(reject(&format!(
                "python -m {module} can be an arbitrary package"
            )));
        }
        return Ok(());
    }
    if first.starts_with('-') {
        return Err(reject(&format!(
            "python {first}: the script must be a path, not a flag"
        )));
    }
    Ok(())
}

/// pip 的子命令都收，但任何指向远端的索引开关让整条命令作废。
fn classify_pip(rest: &[String]) -> io::Result<()> {
    if let Some(flag) = rest.iter().find(|arg| points_at_remote(arg)) {
        return Err(reject(&format!(
            "{flag} points at an arbitrary remote; the wrapper pins the index"
        )));
    }
    Ok(())
}

fn points_at_remote(arg: &str) -> bool {
    PIP_REMOTE
        .iter()
        .any(|flag| arg == *flag || arg.starts_with(&format!("{flag}=")))
}

/// uv 的准入：本地子命令收，`tool` 装进用户 home 必须拒。
///
/// `uv run ... python FILE` 按脚本运行处理：越过 `uv run` 与开关找到解释器词，
/// 后面的参数再交给解释器规则。
fn classify_uv(rest: &[String]) -> io::Result<()> {
    let Some(sub) = rest.first() else {
        return Err(reject("uv needs a subcommand"));
    };
    let sub = sub.as_str();
    if sub.starts_with('-') {
        return Err(reject(
            "uv global options are not accepted; the wrapper sets them",
        ));
    }
    if sub == "tool" {
        return Err(reject("uv tool installs into the user's home"));
    }
    if sub == "run" {
        return classify_uv_run(&rest[1..]);
    }
    if sub == "python" {
        // 本机 PATH 上的 `python` 是坏别名，找解释器只能靠 `uv python find`；
        // `uv python pin` 把选择写进 `.python-version`，那是世界内容。
        return match rest.get(1).map(String::as_str) {
            Some(verb) if UV_PYTHON.contains(&verb) => Ok(()),
            Some(verb) => Err(reject(&format!(
                "uv python {verb} installs toolchains outside the world"
            ))),
            None => Err(reject("uv python needs find/list/pin")),
        };
    }
    if !UV_LOCAL.contains(&sub) {
        return Err(reject(&format!(
            "uv {sub} is outside the local subset we can merge"
        )));
    }
    Ok(())
}

/// `uv run [开关] python FILE`：跳过 `-` 开头的开关，找到显式解释器词再按脚本判。
///
/// 不写解释器的形态（直接 `uv run app.py`，或把别的词当脚本）一律拒——只有显式
/// 的脚本运行才落得进同一套规则。
fn classify_uv_run(rest: &[String]) -> io::Result<()> {
    for (index, token) in rest.iter().enumerate() {
        if token.starts_with('-') {
            continue;
        }
        if PYTHON.contains(&token.as_str()) {
            return classify_interpreter(&rest[index + 1..]);
        }
        return Err(reject(&format!(
            "uv run {token}: expected an explicit python interpreter word"
        )));
    }
    Err(reject("uv run needs a python interpreter word"))
}

/// 这条 python 家族命令要不要出站。
///
/// 解释器脚本与 `uv run`/`uv venv` 不走网络；pip 除 `uninstall`/`list`/`freeze` 外
/// 都按出站算；uv 的 `sync`/`pip`/`lock` 也要出站。远端索引开关在准入期已经拒掉，
/// 这里只判子命令。
pub fn needs_network_python(argv: &[String]) -> bool {
    match argv.first().map(String::as_str) {
        Some("pip" | "pip3") => !matches!(
            argv.get(1).map(String::as_str),
            Some(sub) if PIP_OFFLINE.contains(&sub)
        ),
        Some("uv") => matches!(
            argv.get(1).map(String::as_str),
            Some(sub) if UV_NETWORK.contains(&sub)
        ),
        _ => false,
    }
}

/// 跑一条 python/pip/uv 命令：影子 → 比对 → 合并。
///
/// 和 cargo 同一条路：`__pycache__/` 是本工具声明的派生面，字节码不进链；脚本
/// 非零退出只记退出码，不中止脚本（bash 体验优先）。
///
/// 程序名原样 spawn：`python` 不可用时报的就是「跑不起来 python」，而不是悄悄
/// 换一个解释器——换了解释器，用户看到的就不是他敲的那条命令。本机 PATH 上的
/// `python` 是坏别名，走 `uv run python app.py` 即可（`uv` 也在这里跑）。
pub fn run_python(engine: &mut Engine, argv: &[String], cwd: &str) -> io::Result<ToolOutcome> {
    classify_python(argv)?;
    let Some((program, rest)) = argv.split_first() else {
        return Err(reject("python needs a program name"));
    };
    let network = needs_network_python(argv);
    let mut env = vec![
        // user-site 走 %APPDATA%，改 HOME 改不到它，只能显式关掉。
        ("PYTHONNOUSERSITE".to_string(), "1".to_string()),
        // str 哈希默认随机化：不固定的话，同样的世界跑出不同的输出/字节码。
        ("PYTHONHASHSEED".to_string(), "0".to_string()),
        // Windows 默认代码页随机器变。
        ("PYTHONIOENCODING".to_string(), "utf-8".to_string()),
        // 清掉宿主注入的路径。
        ("PYTHONPATH".to_string(), String::new()),
        // pip/uv 的交互提示与缓存：缓存写到真实 %LOCALAPPDATA% 就不可复现。
        ("PIP_NO_INPUT".to_string(), "1".to_string()),
        ("PIP_DISABLE_PIP_VERSION_CHECK".to_string(), "1".to_string()),
        ("PIP_NO_CACHE_DIR".to_string(), "1".to_string()),
        ("UV_NO_CACHE".to_string(), "1".to_string()),
        ("UV_PYTHON_DOWNLOADS".to_string(), "never".to_string()),
        ("UV_LINK_MODE".to_string(), "copy".to_string()),
        // uv 认 VIRTUAL_ENV，不认 HOME 改道；空串等于没设。
        ("VIRTUAL_ENV".to_string(), String::new()),
    ];
    if !network {
        // 不该出站的命令就别留出站的口子。
        env.push(("UV_OFFLINE".to_string(), "1".to_string()));
        env.push(("PIP_NO_INDEX".to_string(), "1".to_string()));
    }
    super::run_in_shadow(
        engine,
        super::Program {
            target: Target::OnPath(program.as_str()),
            args: rest.to_vec(),
            cwd: cwd.to_string(),
            derived: PYTHON_DERIVED,
            env,
            home_env: &["APPDATA", "LOCALAPPDATA", "USERPROFILE"],
            tolerate_failure: true,
            deps: false,
        },
    )
}

#[cfg(test)]
mod python_tests {
    use super::*;
    use crate::instruction::StoredEvent;
    use std::fs;
    use std::path::{Path, PathBuf};

    fn argv(words: &[&str]) -> Vec<String> {
        words.iter().map(|w| w.to_string()).collect()
    }

    fn temp_root(tag: &str) -> PathBuf {
        let nanos = std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        std::env::temp_dir().join(format!("reassay-{tag}-{}-{nanos}", std::process::id()))
    }

    #[test]
    fn green_script_and_local_pip_are_admitted() {
        for program in ["python", "python3", "py"] {
            classify_python(&argv(&[program, "app.py"])).unwrap();
            assert!(!needs_network_python(&argv(&[program, "app.py"])));
        }
        classify_python(&argv(&["pip", "install", "x"])).unwrap();
        assert!(needs_network_python(&argv(&["pip", "install", "x"])));
        for sub in ["uninstall", "list", "freeze"] {
            classify_python(&argv(&["pip3", sub, "x"])).unwrap();
            assert!(!needs_network_python(&argv(&["pip3", sub, "x"])));
        }
        classify_python(&argv(&["uv", "sync"])).unwrap();
        assert!(needs_network_python(&argv(&["uv", "sync"])));
        classify_python(&argv(&["uv", "pip", "install", "x"])).unwrap();
        assert!(needs_network_python(&argv(&["uv", "pip", "install", "x"])));
        classify_python(&argv(&["uv", "venv"])).unwrap();
        assert!(!needs_network_python(&argv(&["uv", "venv"])));
        // uv run 显式解释器词按脚本运行
        classify_python(&argv(&["uv", "run", "python", "app.py"])).unwrap();
        assert!(!needs_network_python(&argv(&[
            "uv", "run", "python", "app.py"
        ])));
        classify_python(&argv(&["uv", "run", "--offline", "python", "app.py"])).unwrap();
    }

    #[test]
    fn red_inline_module_and_remote_index_are_refused() {
        assert!(classify_python(&argv(&["python", "-c", "print(1)"])).is_err());
        assert!(classify_python(&argv(&["python", "-m", "http.server"])).is_err());
        classify_python(&argv(&["python", "-m", "compileall"])).unwrap();
        classify_python(&argv(&["python", "-m", "venv", ".venv"])).unwrap();
        assert!(classify_python(&argv(&["python", "-u", "app.py"])).is_err());
        assert!(classify_python(&argv(&["python"])).is_err());
        assert!(classify_python(&argv(&["uv", "run", "python", "-c", "print(1)"])).is_err());
        assert!(classify_python(&argv(&["uv", "run", "app.py"])).is_err());
        for flag in [
            "--index-url",
            "--extra-index-url",
            "--find-links",
            "--trusted-host",
        ] {
            assert!(
                classify_python(&argv(&["pip", "install", flag, "http://x", "x"])).is_err(),
                "pip accepted {flag}"
            );
        }
        assert!(classify_python(&argv(&["pip", "install", "--index-url=http://x", "x"])).is_err());
        assert!(classify_python(&argv(&["uv", "tool", "install", "x"])).is_err());
    }

    // ---- 解释器解析：本机 PATH 上的 `python`/`python3`/`py` 是坏的 Store 别名
    // （0 字节，退出 9009），真 CPython 只在 uv 或 `.venv` 里。集成测试不能因此
    // 静默跳过，所以先按顺序找一只真能跑的解释器，再把它临时放到 PATH 最前，
    // 让 `run_python` 固定的 `python` 名字落到它身上。

    fn probe(exe: &Path) -> bool {
        std::process::Command::new(exe)
            .arg("--version")
            .stdout(std::process::Stdio::null())
            .stderr(std::process::Stdio::null())
            .status()
            .map(|status| status.success())
            .unwrap_or(false)
    }

    fn python_name() -> &'static str {
        if cfg!(windows) {
            "python.exe"
        } else {
            "python"
        }
    }

    /// `uv run --no-project python -V` 能跑，说明 uv 管着一只可用的 CPython。
    fn uv_run_probe() -> bool {
        std::process::Command::new("uv")
            .args(["run", "--no-project", "python", "-V"])
            .stdout(std::process::Stdio::null())
            .stderr(std::process::Stdio::null())
            .status()
            .map(|status| status.success())
            .unwrap_or(false)
    }

    /// 问 uv 要解释器路径；`uv python find` 比读 uvpy 的安装目录稳。
    fn uv_python() -> Option<PathBuf> {
        let output = std::process::Command::new("uv")
            .args(["python", "find", "--no-project"])
            .output()
            .ok()?;
        if !output.status.success() {
            return None;
        }
        let text = String::from_utf8_lossy(&output.stdout).trim().to_string();
        if text.is_empty() {
            return None;
        }
        Some(PathBuf::from(text))
    }

    /// uv 的已知安装位置（版本号会随 uv 更新，只做兜底）。
    fn known_uv_python() -> Option<PathBuf> {
        let appdata = std::env::var_os("APPDATA")?;
        Some(
            PathBuf::from(appdata)
                .join("uv")
                .join("python")
                .join("cpython-3.12.14-windows-x86_64-none")
                .join("python.exe"),
        )
    }

    /// 仓内 `.venv`：pytest/mypy 都装在这儿。
    fn repo_venv_python() -> PathBuf {
        let venv = Path::new(env!("CARGO_MANIFEST_DIR")).join(".venv");
        if cfg!(windows) {
            venv.join("Scripts").join("python.exe")
        } else {
            venv.join("bin").join("python")
        }
    }

    /// 依次试：PATH 上的 `python` → uv 托管 → uv 已知路径 → 仓内 `.venv`。
    /// 每一步都要求 `--version` 真的 `success()`，坏别名在这里就会掉队。
    fn resolve_python() -> Option<PathBuf> {
        let named = PathBuf::from("python");
        if probe(&named) {
            return Some(named);
        }
        if uv_run_probe() {
            if let Some(path) = uv_python() {
                if probe(&path) {
                    return Some(path);
                }
            }
        }
        if let Some(path) = known_uv_python() {
            if probe(&path) {
                return Some(path);
            }
        }
        let venv = repo_venv_python();
        if probe(&venv) {
            return Some(venv);
        }
        None
    }

    /// PATH 是进程级的，Drop 时复原；`run_python` 固定 spawn 名字 `python`，
    /// 所以只有把解释器目录放到最前才能让它落到真 CPython 上。
    struct PathRestore(Option<std::ffi::OsString>);

    impl Drop for PathRestore {
        fn drop(&mut self) {
            if let Some(old) = self.0.take() {
                std::env::set_var("PATH", old);
            }
        }
    }

    /// 把 `exe` 所在目录临时放到 PATH 最前；`exe` 就是 PATH 上的 `python` 时不用动。
    /// 目录里没有 `python` 这个入口名就无法顶替，返回 None。
    fn use_interpreter(exe: &Path) -> Option<PathRestore> {
        if exe == Path::new("python") {
            return Some(PathRestore(None));
        }
        let dir = exe.parent()?;
        if !dir.join(python_name()).is_file() {
            return None;
        }
        let old = std::env::var_os("PATH");
        let mut entries = vec![dir.to_path_buf()];
        if let Some(old) = old.as_ref() {
            entries.extend(std::env::split_paths(old));
        }
        let joined = std::env::join_paths(entries).ok()?;
        std::env::set_var("PATH", &joined);
        Some(PathRestore(old))
    }

    /// `uv` 是这台机器上唯一能用的 Python 入口（PATH 上的 `python` 是坏别名），
    /// 所以 `uv python find` 必须是准入的一条：它是「解释器在哪」的唯一答案。
    #[test]
    fn green_uv_python_find_and_pin_are_admitted() {
        for words in [
            vec!["uv", "python", "find"],
            vec!["uv", "python", "list"],
            vec!["uv", "python", "pin", "3.12"],
            vec!["uv", "lock"],
            vec!["uv", "run", "python", "app.py"],
        ] {
            classify_python(&argv(&words)).unwrap_or_else(|error| panic!("{words:?}: {error}"));
        }
        // 找解释器、pin 都不出站；`lock` 要问索引。
        assert!(!needs_network_python(&argv(&["uv", "python", "find"])));
        assert!(!needs_network_python(&argv(&[
            "uv", "python", "pin", "3.12"
        ])));
        assert!(needs_network_python(&argv(&["uv", "lock"])));
        // 装到用户 home 的（世界外）一律拒。
        for words in [
            vec!["uv", "python", "install", "3.12"],
            vec!["uv", "tool", "install", "ruff"],
        ] {
            let error = classify_python(&argv(&words)).unwrap_err();
            assert!(
                error.to_string().contains("outside the world")
                    || error.to_string().contains("home"),
                "{words:?}: {error}"
            );
        }
    }

    /// `uv` 在不在 PATH 上（本机在 `~/.local/bin/uv.exe`）。
    fn uv_is_installed() -> bool {
        std::process::Command::new("uv")
            .arg("--version")
            .output()
            .map(|out| out.status.success())
            .unwrap_or(false)
    }

    /// 真的跑一次 `uv python find`：输出一个存在的解释器路径。
    ///
    /// 这条既是集成测试也是事实记录——本机 PATH 上的 `python` 是坏的，能回答
    /// 「解释器在哪」的只有 uv。
    #[test]
    fn green_uv_python_find_reports_a_real_interpreter() {
        if !uv_is_installed() {
            eprintln!("skip: uv not found on PATH");
            return;
        }
        let root = temp_root("uvfind");
        let _ = fs::remove_dir_all(&root);
        fs::create_dir_all(&root).unwrap();
        let mut engine = Engine::open_as(&root, crate::user::UserId::local()).unwrap();
        let state = engine.state_dir().to_path_buf();

        let outcome = run_python(&mut engine, &argv(&["uv", "python", "find"]), "").unwrap();
        let found = outcome.text.trim().lines().last().unwrap_or("").trim();
        assert!(outcome.ok, "uv python find failed: {}", outcome.text);
        assert!(
            found.ends_with("python.exe") || found.ends_with("python"),
            "uv python find should print an interpreter path, got {found:?}"
        );
        assert!(Path::new(found).is_file(), "{found} does not exist");
        // 找解释器不写世界。
        assert_eq!(outcome.merged, 0, "text={}", outcome.text);

        let _ = fs::remove_dir_all(&root);
        let _ = fs::remove_dir_all(&state);
    }

    /// 脚本在影子里跑：`__pycache__` 是派生面，不该进链。
    #[test]
    fn green_script_run_uses_the_shadow_and_drops_pycache() {
        let Some(interpreter) = resolve_python() else {
            eprintln!("skip: no working CPython (PATH python, uv, .venv all failed)");
            return;
        };
        let Some(_restore) = use_interpreter(&interpreter) else {
            eprintln!(
                "skip: resolved interpreter {} cannot stand in for the name python",
                interpreter.display()
            );
            return;
        };

        let root = temp_root("python");
        let _ = fs::remove_dir_all(&root);
        fs::create_dir_all(&root).unwrap();
        let mut engine = Engine::open_as(&root, crate::user::UserId::local()).unwrap();
        let state = engine.state_dir().to_path_buf();
        engine
            .execute(StoredEvent::redirect(
                "app.py",
                b"import helper\nprint(helper.VALUE)\n".to_vec(),
            ))
            .unwrap();
        engine
            .execute(StoredEvent::redirect(
                "helper.py",
                b"VALUE = \"py-ok\"\n".to_vec(),
            ))
            .unwrap();

        let outcome = run_python(&mut engine, &argv(&["python", "app.py"]), "").unwrap();
        assert!(outcome.ok, "text={}", outcome.text);
        assert!(outcome.text.contains("py-ok"), "text={}", outcome.text);
        // 导入 helper 会在影子里写 __pycache__；派生面把它挡在链外，世界只该原样。
        assert_eq!(
            outcome.merged, 0,
            "only __pycache__ was written; text={}",
            outcome.text
        );
        for path in engine.workspace().list().unwrap() {
            assert!(
                !path.starts_with("__pycache__/"),
                "bytecode leaked into the world: {path}"
            );
        }
        drop(engine);
        let _ = fs::remove_dir_all(&root);
        let _ = fs::remove_dir_all(&state);
    }
}
