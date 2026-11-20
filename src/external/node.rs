//! node：脚本按世界里的文件跑，看得见的写入走差分合并。
//!
//! 和 `cargo` 同一条路：影子 → 比对 → 合并。但 node 没有「构建产物」这种
//! 声明得出的派生面，所以 `derived` 是空表，脚本写出的任何文件都算世界内容。
//!
//! 局限：本模块改不了 `mod.rs`，因此没有额外的环境注入（比如 `NODE_OPTIONS`），
//! 能借到的只有 `run_in_shadow` 统一给的 `HOME` / `TMP` / `TEMP`（都指向影子）。

use super::{reject, run_in_shadow, Program, Target, ToolOutcome};
use crate::engine::Engine;
use crate::instruction::StoredEvent;
use std::fs;
use std::io;

/// 内联代码：不是文件，所以没有可比的「前像与后像」，一律拒。
const NODE_INLINE: &[&str] = &["-e", "--eval", "-p", "--print"];

/// 预加载：只有出现在第一个参数时才拒（后面的算脚本自己的参数）。
const NODE_PRELOAD: &[&str] = &["-r", "--require", "--import"];

/// 只读的 npm 子命令：不改世界，也不起项目脚本。
const NPM_READ: &[&str] = &["ls", "view"];

/// 要动注册表的 npm 子命令：由 `Capability::Net` 授予，不在这里一刀切。
const NPM_NETWORK: &[&str] = &["install", "ci", "add", "publish", "update"];

/// 安装期会跑生命周期脚本的子命令：准入收（要 `Net`），跑之前补 `--ignore-scripts`
/// （见 `disable_lifecycle_scripts`）。
const NPM_LIFECYCLE: &[&str] = &["install", "ci", "add"];

/// 执行项目脚本的子命令：脚本内容是任意命令，世界影响不在文件增删改这一档里。
const NPM_PROJECT_SCRIPT: &[&str] = &["run", "run-script", "test"];

/// 这条 `node` 命令要不要出站。
pub fn needs_network_node(argv: &[String]) -> bool {
    let (tool, args) = split(argv);
    if tool != "npm" {
        return false;
    }
    args.first()
        .map(|sub| NPM_NETWORK.contains(&sub.as_str()))
        .unwrap_or(false)
}

/// `node` 的准入（编译期）：脚本路径直接收，内联代码与项目脚本拒。
///
/// `argv[0]` 是脚本路径（`node app.js` / `node app.ts`）时直接收；
/// `argv[0]` 是开关时（`node --test`）只认得出「不能变成文件差异」的那几个。
pub fn classify_node(argv: &[String]) -> io::Result<()> {
    let (tool, args) = split(argv);
    match tool {
        "npx" => Err(reject(
            "npx downloads and runs arbitrary packages, so it is not accepted",
        )),
        "pnpm" => Err(reject(
            "pnpm is not accepted; its scripts and store are outside the world",
        )),
        "npm" => classify_npm(args),
        _ => classify_script(args),
    }
}

/// 安装期生命周期脚本的处理：**不拒，改成关掉**。
///
/// `npm install` / `ci` / `add` 会跑 `postinstall` 之类，那些脚本是任意命令，
/// 起什么进程、写什么绝对路径都不在差分里。文档（`docs/06-tools.md`）承诺的是
/// 「入站：锁 + `--ignore-scripts`」，所以这里给命令补上 `--ignore-scripts`，
/// 让它在影子里跑完该跑的（下载、解包、写 lockfile），只是不执行安装脚本。
///
/// 返回 argv 是否被改过：日志里要说清楚「跑的不是你敲的那条，是加了开关的那条」。
pub fn disable_lifecycle_scripts(argv: &mut Vec<String>) -> bool {
    let (tool, args) = split(argv);
    if tool != "npm" {
        return false;
    }
    let Some(sub) = args.first() else {
        return false;
    };
    if !NPM_LIFECYCLE.contains(&sub.as_str()) {
        return false;
    }
    if args.iter().any(|arg| arg == "--ignore-scripts") {
        return false;
    }
    // 开关放在子命令之后：`npm install --ignore-scripts`。
    let at = 2.min(argv.len());
    argv.insert(at, "--ignore-scripts".to_string());
    true
}

/// 跑一条 node / npm 命令：影子 → 比对 → 合并。
///
/// `classify_node` 已把不可能是文件差异的命令挡掉；安装类命令在这里补上
/// `--ignore-scripts`（见 [`disable_lifecycle_scripts`]）。非零退出由
/// `run_in_shadow` 报错，但合并先做——进程可能已经写了一半。
///
/// 例外是装依赖：那条走进 [`run_npm_install`]，在工具链缓存里跑，不复制世界——
/// 依赖树是 cache，不该让每次安装都为整个世界付一次影子成本。
pub fn run_node(engine: &mut Engine, argv: &[String], cwd: &str) -> io::Result<ToolOutcome> {
    classify_node(argv)?;
    let mut argv = argv.to_vec();
    disable_lifecycle_scripts(&mut argv);
    let (tool, args) = split(&argv);
    if tool == "npm"
        && args
            .first()
            .is_some_and(|sub| NPM_INSTALLS.contains(&sub.as_str()))
    {
        return run_npm_install(engine, args, cwd);
    }
    // 项目脚本：`npm run X` 是查表，不是跑 npm。表在世界里，所以展开是确定的。
    if tool == "npm" {
        match args.first().map(String::as_str) {
            Some("run" | "run-script") => return run_project_script(engine, &args[1], cwd),
            Some("test") => return run_project_script(engine, "test", cwd),
            _ => {}
        }
    }
    // Windows 上的 `npm` 是 `npm.cmd` 批处理垫片，不是 exe；`Command::new("npm")`
    // 找不到它（CreateProcess 只认可执行文件）。所以过一层 `cmd /c`——那就等于把
    // 参数交给 shell 重新拼，故先确认参数里没有 shell 元字符。
    let (target, args) = if cfg!(windows) && tool == "npm" {
        reject_metacharacters(args)?;
        let mut wrapped = vec!["/c".to_string(), "npm".to_string()];
        wrapped.extend(args.iter().cloned());
        ("cmd", wrapped)
    } else {
        (tool, args.to_vec())
    };
    run_in_shadow(
        engine,
        Program {
            target: Target::OnPath(target),
            args,
            cwd: cwd.to_string(),
            // node 没有声明得出的派生面：脚本写出的都是世界内容。
            derived: &[],
            env: npm_env(),
            home_env: &["APPDATA", "LOCALAPPDATA", "USERPROFILE"],
            tolerate_failure: false,
            // 依赖树接在 `<state>/deps` 上：脚本能 require 到它，但它不进世界。
            deps: true,
        },
    )
}

/// 装依赖的子命令：依赖树落在工具链缓存里，世界只收清单。
const NPM_INSTALLS: &[&str] = &["install", "ci", "add", "update"];

/// 世界里的清单名。只有这两份会回到世界里。
const MANIFESTS: [&str; 2] = ["package.json", "package-lock.json"];

/// npm 的固定环境：更新检查、赞助提示、审计都会写宿主状态或污染输出。
fn npm_env() -> Vec<(String, String)> {
    vec![
        (
            "NPM_CONFIG_UPDATE_NOTIFIER".to_string(),
            "false".to_string(),
        ),
        ("NPM_CONFIG_FUND".to_string(), "false".to_string()),
        ("NPM_CONFIG_AUDIT".to_string(), "false".to_string()),
        ("NO_COLOR".to_string(), "1".to_string()),
    ]
}

/// 装依赖那一档再加几条：缓存、用户配置、家目录都落在工具链缓存里。
///
/// 不落在宿主 `%LOCALAPPDATA%`：那儿既可能被别的进程占着，又是「同样的清单换台
/// 机器就不一样」的来源。更要紧的是 `~/.npmrc`——里面是 registry 与凭证，和
/// `curl` 拒收 `-u/-H` 同一条理由：不能把宿主的身份带出去。
fn npm_install_env(store: &std::path::Path) -> Vec<(String, String)> {
    let mut env = npm_env();
    let home = store.join("home");
    env.push((
        "NPM_CONFIG_CACHE".to_string(),
        store.join("cache").display().to_string(),
    ));
    env.push((
        "NPM_CONFIG_USERCONFIG".to_string(),
        store.join("npmrc").display().to_string(),
    ));
    env.push(("HOME".to_string(), home.display().to_string()));
    env.push(("USERPROFILE".to_string(), home.display().to_string()));
    env.push(("TMP".to_string(), home.display().to_string()));
    env.push(("TEMP".to_string(), home.display().to_string()));
    env
}

/// `npm install` 这一类：在**工具链缓存**里跑，不在影子里。
///
/// 依赖树由清单唯一确定（`package.json` + lockfile），所以它是 cache，不是世界内容——
/// 和 `cargo` 的 registry 同一档。世界因此永远不含 `node_modules`，`node_modules/.bin`
/// 那种点开头的路径也就不必去动世界模型的路径规范。
///
/// 来回都只有两份文件：先把世界里的清单抄进缓存目录，跑完再把变了的那份合并回世界
/// （`install --save-dev` 会改 `package.json`，`install` 会写 lockfile）。
fn run_npm_install(engine: &mut Engine, args: &[String], cwd: &str) -> io::Result<ToolOutcome> {
    let store = crate::external::deps_dir(engine.state_dir());
    prepare_store(&store)?;
    let world = engine.workspace().snapshot()?;
    stage_manifests(&store, &world, cwd)?;
    let output = npm_command(&store, args)?
        .output()
        .map_err(|error| io::Error::new(error.kind(), format!("cannot spawn npm: {error}")))?;
    // 清单回填：只有变了的才落成指令（逆元＝世界里的旧字节）。
    let seqs = merge_manifests(engine, &store, &world, cwd)?;
    let text = join_streams(&output.stdout, &output.stderr);
    let exit = exit_text(output.status.code(), output.status.to_string());
    if !output.status.success() {
        return Err(io::Error::new(
            io::ErrorKind::Other,
            format!("exit {exit}: {}", text.trim()),
        ));
    }
    Ok(ToolOutcome {
        merged: seqs.len(),
        seqs,
        text,
        ok: true,
        exit,
    })
}

/// 装依赖的那条命令行：工作目录是缓存，环境里有一份空的 npmrc。
fn npm_command(store: &std::path::Path, args: &[String]) -> io::Result<std::process::Command> {
    let mut wrapped = vec!["/c".to_string(), "npm".to_string()];
    wrapped.extend(args.iter().cloned());
    reject_metacharacters(&wrapped)?;
    let mut command = std::process::Command::new("cmd");
    command.args(&wrapped).current_dir(store);
    for (name, value) in npm_install_env(store) {
        command.env(name, value);
    }
    Ok(command)
}

/// stdout 与 stderr 拼成一段文本：stderr 前补一个换行，别让两段黏成一行。
fn join_streams(stdout: &[u8], stderr: &[u8]) -> String {
    let mut text = String::from_utf8_lossy(stdout).into_owned();
    if !stderr.is_empty() {
        if !text.is_empty() && !text.ends_with('\n') {
            text.push('\n');
        }
        text.push_str(&String::from_utf8_lossy(stderr));
    }
    text
}

/// 退出码的文本形态：没有码（被信号杀掉）就用状态自己的说法。
fn exit_text(code: Option<i32>, fallback: String) -> String {
    code.map(|code| code.to_string()).unwrap_or(fallback)
}

/// 工具链缓存目录的三件小事：两个子目录 + 一个**空** npmrc。
///
/// 空 npmrc 是权限口径：宿主 `~/.npmrc` 里可能有 registry token，读它等于把凭证
/// 带进一次可重放的执行。
fn prepare_store(store: &std::path::Path) -> io::Result<()> {
    fs::create_dir_all(store.join("node_modules"))?;
    fs::create_dir_all(store.join("home"))?;
    fs::write(store.join("npmrc"), b"")
}

/// 世界里的清单 → 缓存目录。世界没有的那份要**删掉**缓存里的旧的，
/// 否则上一次的清单会冒充这一次（同名的旧 lockfile 会改变解析结果）。
fn stage_manifests(
    store: &std::path::Path,
    world: &std::collections::BTreeMap<String, Vec<u8>>,
    cwd: &str,
) -> io::Result<()> {
    for name in MANIFESTS {
        let cache = store.join(name);
        match world.get(&join(cwd, name)) {
            Some(bytes) => fs::write(&cache, bytes)?,
            None => {
                let _ = fs::remove_file(&cache);
            }
        }
    }
    Ok(())
}

/// 缓存里的清单 → 世界：字节没变就不产指令（`merged=0` 是常态）。
fn merge_manifests(
    engine: &mut Engine,
    store: &std::path::Path,
    world: &std::collections::BTreeMap<String, Vec<u8>>,
    cwd: &str,
) -> io::Result<Vec<u64>> {
    let mut seqs = Vec::new();
    for name in MANIFESTS {
        let Ok(bytes) = fs::read(store.join(name)) else {
            continue;
        };
        let relative = join(cwd, name);
        if world.get(&relative) == Some(&bytes) {
            continue;
        }
        seqs.push(engine.execute(StoredEvent::redirect(relative, bytes))?);
    }
    Ok(seqs)
}

/// `cwd` 是影子里的相对前缀（空＝根），拼成世界路径。
fn join(cwd: &str, name: &str) -> String {
    let cwd = cwd.trim_matches('/');
    if cwd.is_empty() {
        name.to_string()
    } else {
        format!("{cwd}/{name}")
    }
}

/// 展开后的程序不在依赖树里时，认这几门我们已经接过准入门工具。
const BOOTSTRAP: &[&str] = &[
    "node", "cargo", "git", "go", "python", "uv", "java", "javac", "jar", "curl",
];

/// 展开后属于**常驻**形状的词：起一个不会退出的进程。
///
/// 影子是「跑完 → 差分 → 丢影子」，一个不退出的进程会让这一步永远不结束。所以这
/// 类脚本在入口就拒，理由说清；等有了一层常驻进程再放开。
const LONG_RUNNING: &[&str] = &["dev", "serve", "watch", "preview", "--watch", "-w"];

/// `npm run X`：把 `scripts.X` 从世界里的 `package.json` 取出来，当成一条 argv 跑。
///
/// 这不是「跑 npm 子进程让它自己起 shell」——那正是原来拒它的理由。脚本体是世界
/// 里的字节，所以展开是确定的：一条命令、没有 shell 语法，程序要么是依赖树里的
/// bin，要么是我们已经准入的那几门工具。日志里记的是**展开后**的那条，跑的不是
/// 你敲的那条，这一点不能含糊。
fn run_project_script(engine: &mut Engine, name: &str, cwd: &str) -> io::Result<ToolOutcome> {
    let manifest = engine.workspace().read(&join(cwd, "package.json"))?;
    let body = script_body(&manifest, name).ok_or_else(|| {
        reject(&format!(
            "no script named {name} in {}, so there is nothing to expand",
            join(cwd, "package.json")
        ))
    })?;
    let words = script_line(&body)?;
    if let Some(word) = words
        .iter()
        .find(|word| LONG_RUNNING.contains(&word.as_str()))
    {
        return Err(reject(&format!(
            "npm run {name} expands to `{body}`, which starts a long-running process ({word}); the shadow runs to completion, so a server cannot be hosted here yet"
        )));
    }
    // 依赖树里的 bin 优先：npm 的脚本本来就是这么解析的。
    let bin = crate::external::deps_dir(engine.state_dir())
        .join("node_modules")
        .join(".bin");
    let (target, args) = if cfg!(windows) && bin.join(format!("{}.cmd", words[0])).is_file() {
        // 垫片是批处理，只能过 `cmd /c`。路径单独当一个参数递进去（带空格的路径由
        // `Command` 自己加引号）；不要自己拼一整条命令行——Rust 会把里面的 `"`
        // 转义成 `\"`，cmd 认不出来。
        let shim = bin.join(format!("{}.cmd", words[0]));
        let mut args = vec!["/c".to_string(), crate::external::plain(&shim)];
        args.extend(words[1..].iter().cloned());
        ("cmd".to_string(), args)
    } else if bin.join(&words[0]).is_file() {
        // 非 Windows 的 bin 没有扩展名，直接就是可执行文件。
        (
            crate::external::plain(&bin.join(&words[0])),
            words[1..].to_vec(),
        )
    } else if BOOTSTRAP.contains(&words[0].as_str()) {
        (words[0].clone(), words[1..].to_vec())
    } else {
        return Err(reject(&format!(
            "project script {name} runs {}, which is neither a bin in the dependency tree nor an admitted tool",
            words[0]
        )));
    };
    let outcome = run_in_shadow(
        engine,
        Program {
            target: Target::OnPath(&target),
            args,
            cwd: cwd.to_string(),
            derived: &[],
            env: npm_env(),
            home_env: &["APPDATA", "LOCALAPPDATA", "USERPROFILE"],
            tolerate_failure: false,
            deps: true,
        },
    )?;
    // 说清跑的是哪条：`npm run build` 与 `vite build` 是同一件事，但日志要能对上。
    Ok(ToolOutcome {
        text: format!("npm run {name} → {body}\n{}", outcome.text),
        ..outcome
    })
}

/// 从 `package.json` 里取 `scripts.<name>` 的命令行。零依赖，只认这一条路径。
///
/// 不引 JSON 库：根 crate 零依赖，而这里要的只是「在 `scripts` 对象里找一个字符串」。
fn script_body(manifest: &str, name: &str) -> Option<String> {
    let brace = manifest.find("\"scripts\"")? + "\"scripts\"".len();
    let inner = &manifest[manifest[brace..].find('{')? + brace + 1..];
    let bytes = inner.as_bytes();
    let mut at = 0;
    while at < bytes.len() {
        while at < bytes.len() && (bytes[at].is_ascii_whitespace() || bytes[at] == b',') {
            at += 1;
        }
        if bytes.get(at) != Some(&b'"') {
            return None;
        }
        let (key, next) = json_string(inner, at)?;
        at = next;
        while at < bytes.len() && bytes[at].is_ascii_whitespace() {
            at += 1;
        }
        if bytes.get(at) != Some(&b':') {
            return None;
        }
        at += 1;
        while at < bytes.len() && bytes[at].is_ascii_whitespace() {
            at += 1;
        }
        if bytes.get(at) != Some(&b'"') {
            return None;
        }
        let (value, next) = json_string(inner, at)?;
        at = next;
        if key == name {
            return Some(value);
        }
    }
    None
}

/// 读一个 JSON 字符串字面量：返回（解码后的值, 结束位置）。
fn json_string(text: &str, start: usize) -> Option<(String, usize)> {
    let bytes = text.as_bytes();
    if bytes.get(start) != Some(&b'"') {
        return None;
    }
    let mut out = String::new();
    let mut at = start + 1;
    while at < bytes.len() {
        match bytes[at] {
            b'"' => return Some((out, at + 1)),
            b'\\' => {
                match *bytes.get(at + 1)? {
                    b'n' => out.push('\n'),
                    b't' => out.push('\t'),
                    b'r' => out.push('\r'),
                    b'"' => out.push('"'),
                    b'\\' => out.push('\\'),
                    b'/' => out.push('/'),
                    // 脚本命令行里不会有 `\uXXXX`；认成问号比猜错好。
                    _ => return None,
                }
                at += 2;
            }
            _ => {
                let ch = text[at..].chars().next()?;
                out.push(ch);
                at += ch.len_utf8();
            }
        }
    }
    None
}

/// 项目脚本是一条**命令行**：切词，并把 shell 语法挡在外面。
///
/// 认不得 `&&`、`|`、`$VAR`、引号、重定向——那不是「没实现」，是「展开不出确定的
/// 一条 argv」。这类脚本在入口就拒，别等跑起来才发现它是两条命令。
fn script_line(body: &str) -> io::Result<Vec<String>> {
    let mut words = Vec::new();
    for word in body.split_whitespace() {
        if let Some(bad) = word.chars().find(|ch| "&|<>^%!$`()'\";".contains(*ch)) {
            return Err(reject(&format!(
                "project script uses shell syntax ({bad:?}); only a single command with plain arguments is accepted"
            )));
        }
        words.push(word.to_string());
    }
    if words.is_empty() {
        return Err(reject("project script is empty"));
    }
    // `VAR=value cmd` 是环境赋值前缀：脚本不读宿主环境，这条也不认。
    if words[0].contains('=') {
        return Err(reject(
            "project script sets an environment variable; assignments are not accepted",
        ));
    }
    Ok(words)
}

/// 过 `cmd /c` 之前先确认参数里没有 shell 元字符：`&` `|` `<` `>` `^` `"` `%` `!`
/// 会被 cmd 重新解释，一条 `npm install foo&calc` 就是两条命令。
fn reject_metacharacters(args: &[String]) -> io::Result<()> {
    for arg in args {
        if let Some(bad) = arg
            .chars()
            .find(|ch| matches!(ch, '&' | '|' | '<' | '>' | '^' | '"' | '%' | '!'))
        {
            return Err(reject(&format!(
                "npm argument {arg:?} contains {bad:?}; cmd would re-split it"
            )));
        }
    }
    Ok(())
}

/// 把 `node app.js` / `app.js` / `npm install` 拆成「程序名 + 参数」。
///
/// 程序名只可能是 `node` / `npm` / `pnpm` / `npx`；不带程序名的调用按 node 脚本算。
fn split(argv: &[String]) -> (&'static str, &[String]) {
    match argv.first().map(String::as_str) {
        Some("node") | Some("node.exe") => ("node", &argv[1..]),
        Some("npm") => ("npm", &argv[1..]),
        Some("pnpm") => ("pnpm", &argv[1..]),
        Some("npx") => ("npx", &argv[1..]),
        _ => ("node", argv),
    }
}

/// `node` 自己的准入：参数是「脚本路径」还是「开关」。
fn classify_script(args: &[String]) -> io::Result<()> {
    let Some(first) = args.first() else {
        return Err(reject("node needs a script"));
    };
    if !first.starts_with('-') {
        // 脚本路径：node app.js / node app.ts 都走这条。
        return Ok(());
    }
    if is_flag(first, NODE_INLINE) {
        return Err(reject(&format!(
            "{first} is inline code, not a file, so it cannot be tracked"
        )));
    }
    if is_flag(first, NODE_PRELOAD) {
        return Err(reject(&format!(
            "{first} preloads code that is not in the world, so it is not accepted as the first argument"
        )));
    }
    // `node --test` 这类：脚本由 node 自己去发现（目录里所有 `*.test.js`），我们指认
    // 不出那个文件，逃逸扫描也就无从谈起。所以准入期就拒，别等运行期把开关当路径读。
    Err(reject(&format!(
        "{first} makes node discover files itself; pass the script path instead"
    )))
}

/// `npm` 的准入：只读命令收，注册表命令收但要 `Net`，项目脚本与未知子命令拒。
fn classify_npm(args: &[String]) -> io::Result<()> {
    let Some(sub) = args.first() else {
        return Err(reject("npm needs a subcommand"));
    };
    if sub.starts_with('-') {
        if sub == "--version" {
            return Ok(());
        }
        return Err(reject(
            "npm global options are not accepted; the wrapper sets them",
        ));
    }
    if NPM_PROJECT_SCRIPT.contains(&sub.as_str()) {
        // 项目脚本不是「任意命令」：脚本体在世界里的 `package.json` 中，是确定的
        // 字节。所以收，但形状要收紧——一次一条命令，名字必须给。
        let named = match sub.as_str() {
            "test" => args.len() == 1,
            _ => args.len() == 2,
        };
        if !named {
            return Err(reject(&format!(
                "npm {sub} takes exactly one script name; extra arguments are not accepted"
            )));
        }
        return Ok(());
    }
    if !NPM_READ.contains(&sub.as_str()) && !NPM_NETWORK.contains(&sub.as_str()) {
        return Err(reject(&format!(
            "npm {sub} is outside the read-only subset we can merge"
        )));
    }
    Ok(())
}

/// 开关是不是这几个之一（`--flag=value` 也算）。
fn is_flag(arg: &str, names: &[&str]) -> bool {
    names
        .iter()
        .any(|name| arg == *name || arg.starts_with(&format!("{name}=")))
}

#[cfg(test)]
mod node_tests {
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
            "reassay-node-{name}-{}-{}",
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

    #[test]
    fn green_node_scripts_are_admitted_and_local() {
        for words in [vec!["app.js"], vec!["app.ts"], vec!["node", "app.js"]] {
            classify_node(&argv(&words)).unwrap();
            assert!(!needs_network_node(&argv(&words)), "{words:?} runs locally");
        }
    }

    /// 让 node 自己发现文件的开关一律拒：我们指认不出那个文件，逃逸扫描就无从谈起。
    #[test]
    fn red_discovery_flags_are_refused() {
        for words in [
            vec!["--test"],
            vec!["--test", "app.test.js"],
            vec!["--watch"],
        ] {
            let error = classify_node(&argv(&words)).unwrap_err();
            assert!(
                error.to_string().contains("discover files"),
                "{words:?} should be refused as a discovery flag, got {error}"
            );
        }
    }

    #[test]
    fn green_npm_read_only_commands_are_admitted() {
        for words in [
            vec!["npm", "ls"],
            vec!["npm", "view"],
            vec!["npm", "--version"],
        ] {
            classify_node(&argv(&words)).unwrap();
            assert!(!needs_network_node(&argv(&words)), "{words:?} is local");
        }
    }

    #[test]
    fn green_npm_network_commands_are_admitted_and_flagged() {
        // 准入（classify_node）收下，但标成要 Net；安装期脚本由运行前补的
        // `--ignore-scripts` 关掉——两件事分别在准入和运行两处。
        for words in [
            vec!["npm", "install"],
            vec!["npm", "ci"],
            vec!["npm", "add"],
            vec!["npm", "publish"],
            vec!["npm", "update"],
        ] {
            classify_node(&argv(&words)).unwrap();
            assert!(
                needs_network_node(&argv(&words)),
                "{words:?} should need a grant"
            );
        }
        assert!(!needs_network_node(&argv(&["app.js"])));
    }

    #[test]
    fn red_inline_code_is_refused() {
        for words in [
            vec!["-e", "console.log(1)"],
            vec!["--eval", "console.log(1)"],
            vec!["-p", "1 + 1"],
            vec!["--print", "1 + 1"],
            vec!["node", "-e", "console.log(1)"],
        ] {
            let error = classify_node(&argv(&words)).unwrap_err();
            assert!(
                error.to_string().contains("not a file"),
                "{words:?} should be refused as inline code, got {error}"
            );
        }
    }

    #[test]
    fn red_preload_is_refused_only_as_the_first_argument() {
        for words in [
            vec!["-r", "x"],
            vec!["--require", "x"],
            vec!["--import", "x"],
        ] {
            assert!(
                classify_node(&argv(&words)).is_err(),
                "{words:?} should be refused as the first argument"
            );
        }
        // 脚本自己的参数（或第二个开关）不管：规则只盯第一个。
        classify_node(&argv(&["app.js", "--require", "x"])).unwrap();
    }

    #[test]
    fn green_project_scripts_are_admitted_by_name() {
        // 脚本体在世界里的 package.json 中，是确定的字节，所以准入收下；
        // 形状收紧成「一条命令、名字必须给」。
        for words in [
            vec!["npm", "run", "build"],
            vec!["npm", "run-script", "build"],
            vec!["npm", "test"],
        ] {
            classify_node(&argv(&words)).unwrap();
        }
        for words in [
            vec!["npm", "run"],
            vec!["npm", "run", "build", "extra"],
            vec!["npm", "test", "extra"],
        ] {
            let error = classify_node(&argv(&words)).unwrap_err();
            assert!(
                error.to_string().contains("exactly one script name"),
                "{words:?} should be refused on shape, got {error}"
            );
        }
    }

    #[test]
    fn green_script_body_is_read_from_the_manifest() {
        let manifest = r#"{
            "name": "x",
            "scripts": { "build": "vite build", "test": "node --test", "q": "a \"b\"" },
            "after": 1
        }"#;
        assert_eq!(script_body(manifest, "build").unwrap(), "vite build");
        assert_eq!(script_body(manifest, "test").unwrap(), "node --test");
        // 转义要解，不然命令行里会多出反斜杠。
        assert_eq!(script_body(manifest, "q").unwrap(), "a \"b\"");
        // 没有 scripts 段、没有这个名字，都是 None（调用方报「没有这个脚本」）。
        assert!(script_body(r#"{"name":"x"}"#, "build").is_none());
        assert!(script_body(manifest, "missing").is_none());
    }

    #[test]
    fn red_project_scripts_with_shell_syntax_are_refused() {
        for body in [
            "vite build && rm -rf dist",
            "vite build | tee out.txt",
            "NODE_ENV=prod vite build",
            "vite build --mode=$MODE",
            "sh -c \"vite build\"",
            "",
        ] {
            let error = script_line(body).unwrap_err();
            assert!(
                error.to_string().contains("shell syntax")
                    || error.to_string().contains("empty")
                    || error.to_string().contains("environment variable"),
                "{body:?} should be refused, got {error}"
            );
        }
        // 普通一条命令照收。
        assert_eq!(
            script_line("vite build --outDir out").unwrap(),
            vec!["vite", "build", "--outDir", "out"]
        );
    }

    #[test]
    fn red_long_running_project_scripts_are_refused() {
        let (root, mut engine) = engine(
            "run-dev",
            &[(
                "package.json",
                r#"{"name":"x","scripts":{"dev":"vite dev","build":"vite build"}}"#,
            )],
        );
        let error = run_node(&mut engine, &argv(&["npm", "run", "dev"]), "").unwrap_err();
        assert!(
            error.to_string().contains("long-running"),
            "a dev server cannot be hosted yet: {error}"
        );
        // 没有这个脚本名也要说清，别让它悄悄跑空。
        let error = run_node(&mut engine, &argv(&["npm", "run", "missing"]), "").unwrap_err();
        assert!(
            error.to_string().contains("no script named missing"),
            "{error}"
        );
        cleanup(root, &engine);
    }

    #[test]
    fn green_install_gains_ignore_scripts_before_running() {
        // 文档承诺的是「入站：锁 + --ignore-scripts」，所以不是拒，是补开关。
        for words in [
            vec!["npm", "install"],
            vec!["npm", "ci"],
            vec!["npm", "add", "left-pad"],
        ] {
            let mut argv = argv(&words);
            assert!(
                disable_lifecycle_scripts(&mut argv),
                "{words:?} should be patched"
            );
            // `npm install --ignore-scripts`：开关跟在子命令后面。
            assert_eq!(argv[1], words[1], "the subcommand must stay first");
            assert_eq!(argv[2], "--ignore-scripts");
        }
        // 已经带了就不重复加。
        let mut already = argv(&["npm", "install", "--ignore-scripts"]);
        assert!(!disable_lifecycle_scripts(&mut already));
        // 不跑安装脚本的子命令不动。
        let mut publish = argv(&["npm", "publish"]);
        assert!(!disable_lifecycle_scripts(&mut publish));
        assert_eq!(publish, argv(&["npm", "publish"]));
        let mut script = argv(&["app.js"]);
        assert!(!disable_lifecycle_scripts(&mut script));
    }

    #[test]
    fn red_pnpm_and_npx_are_refused() {
        for words in [
            vec!["npx", "create-app"],
            vec!["pnpm", "install"],
            vec!["pnpm", "run", "build"],
        ] {
            let tool = words[0];
            let error = classify_node(&argv(&words)).unwrap_err();
            assert!(
                error.to_string().contains(tool),
                "{words:?} should be refused by name, got {error}"
            );
        }
    }

    #[test]
    fn red_unknown_subcommands_are_refused() {
        for words in [
            vec!["npm", "fly"],
            vec!["npm"],
            vec!["npm", "--global", "install", "x"],
        ] {
            assert!(
                classify_node(&argv(&words)).is_err(),
                "{words:?} should be refused"
            );
        }
        assert!(classify_node(&argv(&[])).is_err());
    }

    fn node_is_installed() -> bool {
        std::process::Command::new("node")
            .arg("--version")
            .output()
            .map(|out| out.status.success())
            .unwrap_or(false)
    }

    fn npm_is_installed() -> bool {
        std::process::Command::new("cmd")
            .args(["/c", "npm", "--version"])
            .output()
            .map(|out| out.status.success())
            .unwrap_or(false)
    }

    /// 清单缺失时 `npm install` 会失败：那条退出码要变成错误，并且带上 npm 的说法。
    /// 这一支只能靠真跑一次 npm 覆盖，所以没装 npm 就跳过。
    #[test]
    fn red_install_without_a_manifest_reports_npms_reason() {
        if !npm_is_installed() {
            return;
        }
        let (root, mut engine) = engine("install-fail", &[]);
        // `npm ci` 不带 lockfile 是确定性的用法错误：不联网、几秒内退。
        let error = run_node(&mut engine, &argv(&["npm", "ci"]), "").unwrap_err();
        let message = error.to_string();
        assert!(
            message.contains("exit ") && message.contains("package-lock.json"),
            "a failed install must report npm's reason: {message}"
        );
        cleanup(root, &engine);
    }

    #[test]
    fn green_node_script_writes_are_merged_and_reversible() {
        if !node_is_installed() {
            return;
        }
        let (root, mut engine) = engine(
            "run",
            &[(
                "app.js",
                "const fs = require('fs');\nconsole.log('hi');\nfs.writeFileSync('out.txt', 'from node\\n');\n",
            )],
        );

        let outcome = run_node(&mut engine, &argv(&["app.js"]), "").unwrap();
        assert!(outcome.ok, "{}", outcome.text);
        assert!(
            outcome.text.contains("hi"),
            "stdout should reach the log: {}",
            outcome.text
        );
        // 脚本写的是影子，合并之后才在世界里出现——这就是「写入走合并」的证明。
        assert!(
            engine.workspace().exists_file("out.txt").unwrap(),
            "out.txt should be merged into the world"
        );
        assert_eq!(engine.workspace().read("out.txt").unwrap(), "from node\n");

        // 合并进来的每一条都能撤销：世界回到脚本没跑之前。
        for seq in outcome.seqs.iter().rev() {
            engine.undo(*seq).unwrap();
        }
        assert!(
            !engine.workspace().exists_file("out.txt").unwrap(),
            "undo should remove the file node wrote"
        );
        cleanup(root, &engine);
    }

    /// 依赖树是缓存：脚本往 `node_modules/` 里写，东西落缓存，世界不长东西。
    #[test]
    fn green_the_dependency_tree_is_a_cache_not_world_content() {
        let (root, mut engine) = engine(
            "deps-cache",
            &[(
                "app.js",
                "const fs = require('fs');\nfs.writeFileSync('node_modules/probe.txt', 'cache\\n');\n",
            )],
        );
        let outcome = run_node(&mut engine, &argv(&["app.js"]), "").unwrap();
        assert!(outcome.ok, "{}", outcome.text);
        assert!(
            outcome.seqs.is_empty(),
            "nothing under node_modules may merge: {:?}",
            outcome.seqs
        );
        assert!(
            !engine
                .workspace()
                .exists_file("node_modules/probe.txt")
                .unwrap(),
            "the dependency tree is a cache, not world content"
        );
        let store = crate::external::deps_dir(engine.state_dir()).join("node_modules");
        assert!(
            store.join("probe.txt").is_file(),
            "the write should land in the toolchain cache"
        );
        cleanup(root, &engine);
    }

    /// `npm install` 的两半（都在 spawn 之外）：
    /// 世界的清单进缓存、缓存里变了的清单回世界，字节没变就不产指令。
    #[test]
    fn green_manifest_roundtrip_through_the_cache() -> io::Result<()> {
        let (root, mut engine) = engine(
            "manifest",
            &[
                ("package.json", r#"{"name":"x","version":"1.0.0"}"#),
                ("sub/package.json", r#"{"name":"sub"}"#),
            ],
        );
        let store = crate::external::deps_dir(engine.state_dir());
        prepare_store(&store)?;
        // 空 npmrc 是权限口径：宿主凭证不进这次执行。
        assert_eq!(fs::read(store.join("npmrc"))?, b"");
        assert!(store.join("home").is_dir());
        assert!(store.join("node_modules").is_dir());

        let world = engine.workspace().snapshot()?;
        stage_manifests(&store, &world, "")?;
        assert_eq!(
            fs::read_to_string(store.join("package.json"))?,
            r#"{"name":"x","version":"1.0.0"}"#
        );
        // 世界没有 lockfile ⇒ 缓存里不留上一轮的。
        assert!(!store.join("package-lock.json").exists());

        // 没有变化：不该产指令。
        let seqs = merge_manifests(&mut engine, &store, &world, "")?;
        assert!(seqs.is_empty(), "unchanged manifests must not merge");

        // npm 改了 package.json 并写了 lockfile：两条各自成指令。
        fs::write(
            store.join("package.json"),
            br#"{"name":"x","version":"1.0.0","devDependencies":{"vite":"^8"}}"#,
        )?;
        fs::write(store.join("package-lock.json"), b"{\"lockfileVersion\":3}")?;
        let seqs = merge_manifests(&mut engine, &store, &world, "")?;
        assert_eq!(seqs.len(), 2, "package.json and the lockfile, one each");
        assert!(engine.workspace().read("package.json")?.contains("vite"));
        assert!(engine.workspace().exists_file("package-lock.json")?);
        // 合进来的每条都能撤销：世界回到合并之前。
        for seq in seqs.iter().rev() {
            engine.undo(*seq)?;
        }
        assert_eq!(
            engine.workspace().read("package.json")?,
            r#"{"name":"x","version":"1.0.0"}"#
        );
        assert!(!engine.workspace().exists_file("package-lock.json")?);

        // 子目录：清单按 cwd 取，缓存目录仍是一份（工具链是全局的）。
        let world = engine.workspace().snapshot()?;
        stage_manifests(&store, &world, "sub")?;
        assert_eq!(
            fs::read_to_string(store.join("package.json"))?,
            r#"{"name":"sub"}"#
        );
        // 世界里的 `sub/package.json` 没有 lockfile，缓存里的那份要被清掉。
        assert!(!store.join("package-lock.json").exists());
        cleanup(root, &engine);
        Ok(())
    }

    /// 查表替换真的跑起来：脚本体是 `node app.js`，走的是已准入的那门工具。
    #[test]
    fn green_project_script_expands_to_one_command() {
        if !node_is_installed() {
            return;
        }
        let (root, mut engine) = engine(
            "run-script",
            &[
                (
                    "package.json",
                    r#"{"name":"x","scripts":{"hello":"node app.js"}}"#,
                ),
                ("app.js", "console.log('from the script');\n"),
            ],
        );
        let outcome = run_node(&mut engine, &argv(&["npm", "run", "hello"]), "").unwrap();
        // 日志里是展开后的那条，不是 `npm run hello`——两者对不上就是记账在撒谎。
        assert!(
            outcome.text.starts_with("npm run hello → node app.js\n"),
            "expanded command must be logged: {}",
            outcome.text
        );
        assert!(
            outcome.text.contains("from the script"),
            "stdout should reach the log: {}",
            outcome.text
        );
        // 运行期不留世界差异。
        assert!(outcome.seqs.is_empty(), "{:?}", outcome.seqs);
        cleanup(root, &engine);
    }

    /// 展开后既不在依赖树、也不是已准入的工具：拒，并且说清是哪一个。
    #[test]
    fn red_project_script_outside_the_dependency_tree() {
        let (root, mut engine) = engine(
            "run-unknown",
            &[(
                "package.json",
                r#"{"name":"x","scripts":{"x":"totally-unknown-tool --flag"}}"#,
            )],
        );
        let error = run_node(&mut engine, &argv(&["npm", "run", "x"]), "").unwrap_err();
        assert!(
            error.to_string().contains("totally-unknown-tool"),
            "{error}"
        );
        cleanup(root, &engine);
    }

    /// 装依赖那条命令行与两段文本拼接：都在 spawn 之外，所以能离线验。
    #[test]
    fn green_npm_command_and_output_rendering() -> io::Result<()> {
        let (root, engine) = engine("npm-cmd", &[("package.json", r#"{"name":"x"}"#)]);
        let store = crate::external::deps_dir(engine.state_dir());
        prepare_store(&store)?;

        // 工作目录必须钉在缓存里：在那里跑，`node_modules` 才落在缓存上。
        let command = npm_command(&store, &argv(&["install", "--save-dev", "vite"]))?;
        assert_eq!(command.get_current_dir(), Some(store.as_path()));
        // 参数里带 cmd 元字符：拒绝，不能让 cmd 重切。
        let error = npm_command(&store, &argv(&["install", "a&calc"])).unwrap_err();
        assert!(error.to_string().contains("cmd would re-split"), "{error}");

        // 两段输出：stderr 前补换行，别黏成一行。
        assert_eq!(join_streams(b"hello", b""), "hello");
        assert_eq!(join_streams(b"hello\n", b"warn\n"), "hello\nwarn\n");
        assert_eq!(join_streams(b"hello", b"warn\n"), "hello\nwarn\n");
        assert_eq!(join_streams(b"", b"warn\n"), "warn\n");
        assert_eq!(join_streams(b"", b""), "");

        // 退出码文本：没有码（被信号杀掉）就用状态自己的说法。
        assert_eq!(exit_text(Some(0), "signal".into()), "0");
        assert_eq!(exit_text(None, "signal: 9".into()), "signal: 9");
        cleanup(root, &engine);
        Ok(())
    }
}
