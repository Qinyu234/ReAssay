//! `javac` / `java` / `jar`：都是本地工具，产物落在世界树里。
//!
//! 准入只放安全子集：编译器不跑注解处理器、JVM 不加载 agent、`mvn` / `gradle`
//! 一概不收——插件是任意代码，而且两者都要网络。
//!
//! 局限：`mod.rs` 的 `run_in_shadow` 不开放额外环境变量，所以这里设不了
//! `JAVA_HOME`、`JAVA_TOOL_OPTIONS` 之类的开关，JDK 只能按 PATH 上的来。

use super::{reject, run_in_shadow, Program, Target, ToolOutcome};
use crate::engine::Engine;
use std::io;

/// 认 `argv[0]` 是哪个程序：剥掉目录与 Windows 的 `.exe`，只留小写名。
///
/// `Target::OnPath` 要 `&'static str`，所以这里直接回字面量，而不是 `String`。
fn program_of(argv: &[String]) -> Option<&'static str> {
    let program = argv.first()?;
    let base = program
        .rsplit(|ch: char| ch == '/' || ch == '\\')
        .next()
        .unwrap_or(program);
    let stem = base.strip_suffix(".exe").unwrap_or(base);
    match stem {
        "javac" => Some("javac"),
        "java" => Some("java"),
        "jar" => Some("jar"),
        "mvn" => Some("mvn"),
        "gradle" => Some("gradle"),
        _ => None,
    }
}

/// `javac` / `java` / `jar` 的准入门；`mvn` / `gradle` 在这里就被挡掉。
pub fn classify_java(argv: &[String]) -> io::Result<()> {
    let Some(name) = program_of(argv) else {
        let program = argv.first().map(String::as_str).unwrap_or("");
        return Err(reject(&format!(
            "java tooling {program} is not one of javac / java / jar"
        )));
    };
    if name == "mvn" || name == "gradle" {
        return Err(reject(
            "mvn and gradle are refused: plugins are arbitrary code, and both need the network",
        ));
    }
    let args = &argv[1..];
    match name {
        "javac" => classify_javac(args),
        "java" => classify_java_run(args),
        "jar" => classify_jar(args),
        _ => Err(reject("java tooling is outside the accepted subset")),
    }
}

/// `javac` 的准入：只收源文件与 `-d` 输出目录。
///
/// `-processor` / `-processorpath` 拒：注解处理器在编译进程里跑，能做任意 IO；
/// `-J` 拒：那是把 JVM 开关直接透传给启动器，我们管不住。`@argfile` 也不收，
/// 否则上面这些都能从文件里绕进来。
fn classify_javac(args: &[String]) -> io::Result<()> {
    let mut sources = 0usize;
    let mut index = 0;
    while index < args.len() {
        let arg = &args[index];
        if arg == "-d" {
            // 输出目录：javac 会把它建出来，落进世界。
            match args.get(index + 1) {
                Some(dir) if !dir.is_empty() && !dir.starts_with('-') => {}
                _ => return Err(reject("javac -d needs an output directory")),
            }
            index += 2;
            continue;
        }
        if arg.starts_with("-processor") {
            return Err(reject(
                "javac annotation processors run in-process and can do arbitrary IO; \
                 -processor / -processorpath are refused",
            ));
        }
        if arg.starts_with("-J") {
            return Err(reject(
                "javac -J passes JVM flags straight to the launcher, which we cannot constrain",
            ));
        }
        if arg.starts_with('@') {
            return Err(reject(
                "javac @argfile would smuggle refused options past this gate",
            ));
        }
        if arg.starts_with('-') {
            return Err(reject(&format!(
                "javac option {arg} is outside the accepted subset"
            )));
        }
        sources += 1;
        index += 1;
    }
    if sources == 0 {
        return Err(reject("javac needs a source file"));
    }
    Ok(())
}

/// `java` 的准入：`-cp` / `-classpath` / `-jar` / 一个主类。
///
/// `-agentlib` / `-agentpath` / `-javaagent` 拒：native agent 或任意 agent
/// 都是把外部代码装进 JVM。主类之后的参数属于程序自己，不再检查。
fn classify_java_run(args: &[String]) -> io::Result<()> {
    let mut index = 0;
    let mut jar = false;
    while index < args.len() {
        let arg = &args[index];
        if arg.starts_with("-agentlib")
            || arg.starts_with("-agentpath")
            || arg.starts_with("-javaagent")
        {
            return Err(reject(
                "java agents load native or arbitrary code; \
                 -agentlib / -agentpath / -javaagent are refused",
            ));
        }
        match arg.as_str() {
            "-cp" | "-classpath" => {
                match args.get(index + 1) {
                    Some(path) if !path.is_empty() => {}
                    _ => return Err(reject("java -cp needs a class path")),
                }
                index += 2;
            }
            "-jar" => {
                match args.get(index + 1) {
                    Some(path) if !path.is_empty() => {}
                    _ => return Err(reject("java -jar needs an archive")),
                }
                jar = true;
                index += 2;
            }
            _ if arg.starts_with('@') => {
                return Err(reject(
                    "java @argfile would smuggle refused options past this gate",
                ));
            }
            _ if arg.starts_with('-') => {
                return Err(reject(&format!(
                    "java option {arg} is outside the accepted subset"
                )));
            }
            // 第一个非选项就是主类，后面全是程序自己的参数。
            _ => return Ok(()),
        }
    }
    if !jar {
        return Err(reject("java needs a main class (or -jar)"));
    }
    Ok(())
}

/// `jar` 的准入：模式只收 `cf` / `tf` / `xf`（可带 `v` / `0` / `M` 修饰），
/// 模式之后的归档名与文件列表原样放行（`-C dir .` 也在其中）。
///
/// 注意：`jar cf` 会把条目的 mtime 写进归档，同样的输入每次产出不同字节，
/// 所以合进链的那条 `fs.redirect` 不是字节稳定的。这是工具本身的行为，
/// 不在这里绕（要稳定得先让时间戳不进归档，那是另一件事）。
fn classify_jar(args: &[String]) -> io::Result<()> {
    let Some(mode) = args.first() else {
        return Err(reject("jar needs a mode (cf / tf / xf)"));
    };
    if mode.starts_with('-') {
        return Err(reject("jar long options are outside the accepted subset"));
    }
    let mut chars = mode.chars();
    let Some(first) = chars.next() else {
        return Err(reject("jar needs a mode (cf / tf / xf)"));
    };
    // 模式首字母定动作，修饰字母只认 file / verbose / store / no-manifest。
    if !matches!(first, 'c' | 't' | 'x') || !chars.all(|ch| matches!(ch, 'f' | 'v' | '0' | 'M')) {
        return Err(reject(&format!("jar mode {mode} is outside cf / tf / xf")));
    }
    if args.len() < 2 {
        return Err(reject("jar needs an archive name"));
    }
    Ok(())
}

/// 这条命令要不要出站。收下的 `javac` / `java` / `jar` 都是本地的，恒为 `false`。
pub fn needs_network_java(_argv: &[String]) -> bool {
    false
}

/// 跑一条 `javac` / `java` / `jar`：影子 → 比对 → 合并。
///
/// `derived: &[]`：`javac -d out` 的输出落到 `out/`，那是世界内容（看得见、
/// 可逆），不是派生物。失败照常报错（`tolerate_failure: false`）。
///
/// 局限：`JAVA_HOME` 之类只能听 PATH 的；这里只固定不随机器变的那几项。
pub fn run_java(engine: &mut Engine, argv: &[String], cwd: &str) -> io::Result<ToolOutcome> {
    classify_java(argv)?;
    let program = program_of(argv).ok_or_else(|| reject("java tooling needs a program name"))?;
    // `javac`/`jar` 不认 `-D`（那是 JVM 的选项），只有 `java` 认。所以按程序名注入。
    let mut args: Vec<String> = Vec::new();
    if program == "java" {
        // 输出编码走命令行开关，不走 `JAVA_TOOL_OPTIONS`：后者会让每次调用都往
        // stderr 多打一行「Picked up JAVA_TOOL_OPTIONS」，`-D` 是静默的。
        // 不加的话，Windows 控制台代码页（GBK）会钻进诊断信息，日志里全是乱码。
        args.push("-Dstdout.encoding=UTF-8".to_string());
        args.push("-Dstderr.encoding=UTF-8".to_string());
    }
    args.extend_from_slice(&argv[1..]);
    run_in_shadow(
        engine,
        Program {
            target: Target::OnPath(program),
            args,
            cwd: cwd.to_string(),
            derived: &[],
            env: vec![("NO_COLOR".to_string(), "1".to_string())],
            home_env: &["APPDATA", "LOCALAPPDATA", "USERPROFILE"],
            tolerate_failure: false,
            deps: false,
        },
    )
}

#[cfg(test)]
mod java_tests {
    use super::*;
    use crate::instruction::StoredEvent;

    fn argv(words: &[&str]) -> Vec<String> {
        words.iter().map(|word| word.to_string()).collect()
    }

    #[test]
    fn green_admitted_java_commands_stay_off_the_network() {
        let cases: [&[&str]; 6] = [
            &["javac", "src/App.java"],
            &["javac", "-d", "out", "src/App.java"],
            &["java", "-cp", "out", "demo.App"],
            &["jar", "cf", "app.jar", "-C", "out", "."],
            &["jar", "tf", "app.jar"],
            &["jar", "xf", "app.jar"],
        ];
        for words in cases {
            classify_java(&argv(words)).unwrap();
            assert!(!needs_network_java(&argv(words)));
        }
    }

    #[test]
    fn red_annotation_processors_and_jvm_flags_are_refused() {
        for words in [
            &["javac", "-processor", "P", "src/App.java"][..],
            &["javac", "-processorpath", "p.jar", "src/App.java"],
            &["javac", "-J-Xmx1g", "src/App.java"],
        ] {
            assert!(classify_java(&argv(words)).is_err(), "{words:?}");
        }
    }

    #[test]
    fn red_java_agents_are_refused() {
        for words in [
            &["java", "-agentlib:x=y", "Demo"][..],
            &["java", "-agentpath:n.dll", "Demo"],
            &["java", "-javaagent:a.jar", "Demo"],
        ] {
            assert!(classify_java(&argv(words)).is_err(), "{words:?}");
        }
    }

    #[test]
    fn red_build_tools_are_refused() {
        assert!(classify_java(&argv(&["mvn", "package"])).is_err());
        assert!(classify_java(&argv(&["gradle", "build"])).is_err());
    }

    /// `javac` 在不在 PATH 上：不在就跳过编译集成测试。
    fn javac_is_installed() -> bool {
        std::process::Command::new("javac")
            .arg("-version")
            .output()
            .map(|output| output.status.success())
            .unwrap_or(false)
    }

    #[test]
    fn green_javac_writes_a_class_file_that_undo_removes() {
        if !javac_is_installed() {
            eprintln!("javac not on PATH; skipping the compile integration test");
            return;
        }
        let root = std::env::temp_dir().join(format!(
            "reassay-java-{}-{}",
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
                "src/demo/App.java",
                b"package demo;\n\npublic class App {\n    public static void main(String[] a) {}\n}\n"
                    .to_vec(),
            ))
            .unwrap();

        let outcome = run_java(
            &mut engine,
            &argv(&["javac", "-d", "out", "src/demo/App.java"]),
            "",
        )
        .unwrap();
        assert!(outcome.ok, "{}", outcome.text);
        assert!(
            engine
                .workspace()
                .exists_file("out/demo/App.class")
                .unwrap(),
            "javac merged no class file: {}",
            outcome.text
        );

        for seq in outcome.seqs.clone() {
            engine.undo(seq).unwrap();
        }
        assert!(!engine
            .workspace()
            .exists_file("out/demo/App.class")
            .unwrap());

        let state = engine.state_dir().to_path_buf();
        drop(engine);
        let _ = std::fs::remove_dir_all(&root);
        let _ = std::fs::remove_dir_all(state);
    }
}
