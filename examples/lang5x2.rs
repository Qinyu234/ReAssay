//! 5×2 实跑：五语 ×（sweet，agent）各一格，逐格给结论和原因。
//!
//!     cargo run --example lang5x2
//!
//! 工具链只从 PATH 找：缺了就报 `skip`，**不**假装通过（`skip` 说明这一格没被测到）。
//! 退出码：全过 0；有 `fail` 1；没失败但有 `skip` 3。

use reassay::capability::{Capability, Caps};
use reassay::engine::Engine;
use reassay::mcp::run_script;
use reassay::user::UserId;
use std::path::{Path, PathBuf};
use std::process::{Command, Stdio};
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{Instant, SystemTime, UNIX_EPOCH};

static NEXT: AtomicU64 = AtomicU64::new(0);

enum Verdict {
    Pass,
    Fail(String),
    Skip(String),
}

struct Cell {
    lang: &'static str,
    task: &'static str,
    verdict: Verdict,
    ms: u128,
}

struct Tools {
    python: Option<String>,
    go: bool,
    node: bool,
    rustc: bool,
    java: bool,
}

fn main() {
    let (dir, mut engine) = temp_engine();
    load_fixtures(&mut engine);
    reassay::capability::fs_redirect(&mut engine, "note.txt", "hello agent\n").unwrap();
    let caps = Caps::with(vec![Capability::Fs, Capability::Exec, Capability::Rust]);
    let tools = detect();

    let mut cells = Vec::new();
    let mut spent: Vec<(&'static str, u128)> = Vec::new();
    for (lang, run) in [
        (
            "py",
            py_cells as fn(&mut Engine, &Caps, &Tools) -> Vec<Cell>,
        ),
        ("go", go_cells),
        ("ts", ts_cells),
        ("rs", rs_cells),
        ("jvm", jvm_cells),
    ] {
        let started = std::time::Instant::now();
        cells.extend(run(&mut engine, &caps, &tools));
        spent.push((lang, started.elapsed().as_millis()));
    }

    let mut passed = 0;
    let mut failed = 0;
    let mut skipped = 0;
    for cell in &cells {
        let (tag, detail) = match &cell.verdict {
            Verdict::Pass => {
                passed += 1;
                ("PASS", String::new())
            }
            Verdict::Fail(why) => {
                failed += 1;
                ("FAIL", why.clone())
            }
            Verdict::Skip(why) => {
                skipped += 1;
                ("SKIP", why.clone())
            }
        };
        println!(
            "{:<4} {:<6} {:<5} {:>6}ms {}",
            cell.lang, cell.task, tag, cell.ms, detail
        );
    }
    println!(
        "\n{} 格：{} 过，{} 败，{} 跳过",
        cells.len(),
        passed,
        failed,
        skipped
    );
    if skipped > 0 && failed == 0 {
        println!("有格被跳过：这不是完整的 5×2，只是能跑的那部分。");
    }
    let timings: Vec<String> = spent
        .iter()
        .map(|(lang, ms)| format!("{lang} {}ms", ms))
        .collect();
    println!("{}", timings.join("  "));

    // 跑通不等于账对了：这些格子刚才的写入必须全在链里、投影等于磁盘、
    // 并且撤一条写就真的回到没有它的世界。缺这一节，5×2 只是「语言能跑」。
    println!();
    let mechanism = mechanism_checks(&mut engine, &dir);
    if mechanism.iter().any(|(_, verdict)| verdict.is_err()) {
        failed += 1;
    }

    let state = engine.state_dir().to_path_buf();
    drop(engine);
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_dir_all(&state);

    std::process::exit(if failed > 0 {
        1
    } else if skipped > 0 {
        3
    } else {
        0
    });
}

/// 三条机制判据：链能自校验、**每语**的写入是链上一条 `fs.redirect` 且能撤、重开引擎后投影不变。
fn mechanism_checks(
    engine: &mut Engine,
    root: &Path,
) -> Vec<(&'static str, Result<String, String>)> {
    let mut out = Vec::new();

    out.push((
        "verify",
        match engine.verify() {
            Ok(state) if state.matched => Ok(format!(
                "{} 条指令 / {} 事件 / {} denial，投影=磁盘",
                state.instructions, state.external_events, state.denials
            )),
            Ok(state) => Err(format!(
                "投影与磁盘不一致：{} 条指令（matched=false）",
                state.instructions
            )),
            Err(error) => Err(error.to_string()),
        },
    ));

    let paths = [
        "out/py.txt",
        "out/go.txt",
        "out/ts.txt",
        "out/rs.txt",
        "out/jvm.txt",
    ];
    let present: Vec<&str> = paths
        .into_iter()
        .filter(|path| engine.workspace().exists_file(path).unwrap_or(false))
        .collect();
    let records = engine.records().unwrap_or_default();

    // F10：工具的差异必须落成**受限原语**（`fs.redirect`），不是一条「跑过了」；
    // F02：同一条指令里带着逆元（`fs.rm`），撤销不必回头猜。
    out.push((
        "chain",
        if present.is_empty() {
            Err("世界里没有 agent 写入，查不了指令形状".to_string())
        } else {
            let mut problems = Vec::new();
            for path in &present {
                let hits: Vec<_> = records
                    .iter()
                    .filter(|record| record.kind == "instruction" && record.payload.contains(*path))
                    .collect();
                if hits.len() != 1 {
                    problems.push(format!(
                        "{path}: 链上有 {} 条指令（应恰好 1 条）",
                        hits.len()
                    ));
                    continue;
                }
                let payload = &hits[0].payload;
                if !payload.contains("fs.redirect") {
                    problems.push(format!("{path}: 不是 fs.redirect"));
                }
                if !payload.contains("fs.rm") {
                    problems.push(format!("{path}: 指令里没带逆元 fs.rm"));
                }
            }
            if problems.is_empty() {
                Ok(format!(
                    "{}/{} 次写入各一条 fs.redirect＋逆元",
                    present.len(),
                    present.len()
                ))
            } else {
                Err(problems.join("; "))
            }
        },
    ));

    // F02 / F10：每语的写入都要能撤，撤完真的不在世界里。
    out.push((
        "undo",
        if present.is_empty() {
            Err("世界里没有 agent 写入，撤不了".to_string())
        } else {
            let mut undone = Vec::new();
            let mut problems = Vec::new();
            for path in &present {
                let target = records
                    .iter()
                    .rev()
                    .find(|record| record.kind == "instruction" && record.payload.contains(*path));
                match target {
                    None => problems.push(format!("{path}: 链里没有写它的指令")),
                    Some(record) => match engine.undo(record.seq) {
                        Err(error) => {
                            problems.push(format!("{path}: undo seq={} 失败：{error}", record.seq))
                        }
                        Ok(_) => match engine.workspace().exists_file(path) {
                            Ok(false) => undone.push(format!("{path}@{}", record.seq)),
                            Ok(true) => problems.push(format!("{path}: 撤完还在")),
                            Err(error) => problems.push(format!("{path}: {error}")),
                        },
                    },
                }
            }
            if problems.is_empty() {
                Ok(format!("撤了 {} 条：{}", undone.len(), undone.join(" ")))
            } else {
                Err(problems.join("; "))
            }
        },
    ));

    out.push((
        "reopen",
        match Engine::open_as(root, UserId::local()) {
            Ok(fresh) => match fresh.verify() {
                Ok(state) if state.matched => Ok(format!(
                    "重开后仍是 {} 条指令，投影=磁盘",
                    state.instructions
                )),
                Ok(_) => Err("重开后投影与磁盘不一致".to_string()),
                Err(error) => Err(error.to_string()),
            },
            Err(error) => Err(error.to_string()),
        },
    ));

    for (name, verdict) in &out {
        match verdict {
            Ok(detail) => println!("机制 {name:<7} OK   {detail}"),
            Err(why) => println!("机制 {name:<7} FAIL {why}"),
        }
    }
    out
}

// —— 五语 × 两任务 —— //

/// 每门语言一格自己的**主场**：不是把同一个任务翻五遍，而是各打各的长处。
/// 期望值一律**整行**比对——「跑通了」不算判据。
const PY_SWEET: &[&str] = &[
    "train=320 val=80 epochs=40 loss=0.31 acc=0.90",
    "w=1.75 -1.22 0.80 0.35 b=-0.62",
];

/// 远端部署／并发控制：路由、限流、合并、扇出、截止时间。
const GO_SWEET: &[&str] = &[
    "get /orders/o1001 200 o1001:120000",
    "get /orders/o9999 404 not found",
    "burst=6 allowed=3 limited=3",
    "singleflight upstream=1 clients=3",
    "fanout sources=6 max=2",
    "deadline=504",
];

/// 前端框架：vnode → keyed diff → patch，并且真的把 patch 应用回去。
const TS_SWEET: &[&str] = &[
    "render=<main><h1>ReAssay</h1><ul><li key=a>A</li><li key=b>B</li></ul></main>",
    "patch=text /0/0 \"ReAssay v2\"",
    "patch=text /1/0/0 \"A2\"",
    "patch=remove /1 slot=1",
    "patch=insert /1 <li key=c>C</li>",
    "patched=<main><h1>ReAssay v2</h1><ul><li key=a>A2</li><li key=c>C</li></ul></main>",
];

/// 内存安全 + 硬件掌控：定长帧、零分配、环形缓冲的常数内存。
const RS_SWEET: &[&str] = &[
    "frames=8 ok=6 magic_bad=1 crc_bad=1",
    "ring cap=4 pushed=6 overwritten=2",
    "drained seq=5,6,7,8 payload=[05, 00, 00, 00]",
];

/// 纯业务云端：复式记账，数组式与 BigDecimal 式同结果。
const JVM_SWEET: &[&str] = &[
    "entries=8 balanced=true",
    "1001 CASH -860",
    "2001 PAYABLE -1125",
    "3001 FEE 1985",
    "total=0",
    "paths_equal=true",
];

fn py_cells(engine: &mut Engine, caps: &Caps, tools: &Tools) -> Vec<Cell> {
    let Some(py) = tools.python.as_deref() else {
        return skipped(
            "py",
            "PATH 上没有真解释器（WindowsApps 的 python.exe 存根不算）",
        );
    };
    let sweet_at = Instant::now();
    let mut sweet = Checks::default();
    let path = "py/sweet/risk.py";
    let line = line_of(engine, path, "SEED = 7");
    // ① 故意改坏：正确结果**不能**出现。
    sweet.lacks(
        engine,
        caps,
        &format!("sed -i {line}c \"SEED = 7 +\" {path}\n{py} {path}\n"),
        PY_SWEET[1],
    );
    // ② 改回来：这次要出正确结果。
    sweet.all_exact(
        engine,
        caps,
        &format!("sed -i {line}c \"SEED = 7\" {path}\n{py} {path}\n"),
        PY_SWEET,
    );
    // ③ 撤掉刚那次修复：又回到坏版本，正确结果再次消失。
    undo_last_edit(engine, path);
    sweet.lacks(engine, caps, &format!("{py} {path}\n"), PY_SWEET[1]);

    let agent_at = Instant::now();
    let mut agent = Checks::default();
    agent.exact(
        engine,
        caps,
        &format!("{py} py/agent/tools.py read note.txt\n"),
        "hello agent",
    );
    agent.exact(
        engine,
        caps,
        &format!("{py} py/agent/tools.py grep hello note.txt\n"),
        "note.txt:1:hello agent",
    );
    agent.exact(
        engine,
        caps,
        &format!("{py} py/agent/tools.py glob note*.txt\n"),
        "note.txt",
    );
    agent.listing(
        engine,
        caps,
        &format!("{py} py/agent/tools.py read py/agent\n"),
        &["py/agent/tools.py"],
    );
    agent.writes(
        engine,
        caps,
        &format!("{py} py/agent/tools.py write out/py.txt hi\n"),
        "out/py.txt",
        "hi",
    );
    agent.refuses(engine, caps, &format!("{py} py/agent/tools.py read .env\n"));
    agent.refuses(
        engine,
        caps,
        &format!("{py} py/agent/tools.py write .env leaked\n"),
    );

    vec![
        cell("py", "sweet", sweet, sweet_at),
        cell("py", "agent", agent, agent_at),
    ]
}

fn go_cells(engine: &mut Engine, caps: &Caps, tools: &Tools) -> Vec<Cell> {
    if !tools.go {
        return skipped(
            "go",
            "PATH 上没有 go（探针用 `go version`，不是 `--version`）",
        );
    }
    let sweet_at = Instant::now();
    let mut sweet = Checks::default();
    let path = "go/sweet/main.go";
    let line = line_of(engine, path, "func main() {");
    let run = "cd go/sweet\ngo run .\ncd ../..\n";
    sweet.lacks(
        engine,
        caps,
        &format!("sed -i {line}c \"func main() {{{{\" {path}\n{run}"),
        GO_SWEET[5],
    );
    sweet.all_exact(
        engine,
        caps,
        &format!("sed -i {line}c \"func main() {{\" {path}\n{run}"),
        GO_SWEET,
    );
    undo_last_edit(engine, path);
    sweet.lacks(engine, caps, run, GO_SWEET[5]);

    let agent_at = Instant::now();
    let mut agent = Checks::default();
    agent.exact(
        engine,
        caps,
        "cd go/agent\ngo run . read ../../note.txt\ncd ../..\n",
        "hello agent",
    );
    agent.exact(
        engine,
        caps,
        "cd go/agent\ngo run . grep package *.go\ncd ../..\n",
        "main.go:1:package main",
    );
    agent.exact(
        engine,
        caps,
        "cd go/agent\ngo run . glob *.go\ncd ../..\n",
        "main.go",
    );
    agent.listing(
        engine,
        caps,
        "cd go/agent\ngo run . read .\ncd ../..\n",
        &["main.go", "go.mod"],
    );
    agent.writes(
        engine,
        caps,
        "cd go/agent\ngo run . write ../../out/go.txt hi\ncd ../..\n",
        "out/go.txt",
        "hi",
    );
    agent.refuses(
        engine,
        caps,
        "cd go/agent\ngo run . read ../../.env\ncd ../..\n",
    );
    agent.refuses(
        engine,
        caps,
        "cd go/agent\ngo run . write ../../.env leaked\ncd ../..\n",
    );

    vec![
        cell("go", "sweet", sweet, sweet_at),
        cell("go", "agent", agent, agent_at),
    ]
}

fn ts_cells(engine: &mut Engine, caps: &Caps, tools: &Tools) -> Vec<Cell> {
    if !tools.node {
        return skipped("ts", "PATH 上没有 node");
    }
    let sweet_at = Instant::now();
    let mut sweet = Checks::default();
    let path = "ts/sweet/view.js";
    let line = line_of(engine, path, "const index = new Map();");
    let run = "node ts/sweet/view.js\n";
    sweet.lacks(
        engine,
        caps,
        &format!("sed -i {line}c \"const index = new Map(\" {path}\n{run}"),
        TS_SWEET[2],
    );
    sweet.all_exact(
        engine,
        caps,
        &format!("sed -i {line}c \"const index = new Map();\" {path}\n{run}"),
        TS_SWEET,
    );
    undo_last_edit(engine, path);
    sweet.lacks(engine, caps, run, TS_SWEET[2]);

    let agent_at = Instant::now();
    let mut agent = Checks::default();
    agent.exact(
        engine,
        caps,
        "node ts/agent/tools.js read note.txt\n",
        "hello agent",
    );
    agent.exact(
        engine,
        caps,
        "node ts/agent/tools.js grep hello note.txt\n",
        "note.txt:1:hello agent",
    );
    agent.exact(
        engine,
        caps,
        "node ts/agent/tools.js glob note*.txt\n",
        "note.txt",
    );
    agent.listing(
        engine,
        caps,
        "node ts/agent/tools.js read ts/agent\n",
        &["ts/agent/tools.js"],
    );
    agent.writes(
        engine,
        caps,
        "node ts/agent/tools.js write out/ts.txt hi\n",
        "out/ts.txt",
        "hi",
    );
    agent.refuses(engine, caps, "node ts/agent/tools.js read .env\n");
    agent.refuses(engine, caps, "node ts/agent/tools.js write .env leaked\n");

    vec![
        cell("ts", "sweet", sweet, sweet_at),
        cell("ts", "agent", agent, agent_at),
    ]
}

fn rs_cells(engine: &mut Engine, caps: &Caps, tools: &Tools) -> Vec<Cell> {
    if !tools.rustc {
        return skipped("rs", "PATH 上没有 rustc");
    }
    let sweet_at = Instant::now();
    let mut sweet = Checks::default();
    let path = "rs/sweet/main.rs";
    let line = line_of(engine, path, "const MAGIC: u8 = 0xA5;");
    let run = "rustc rs/sweet/main.rs\n./main\n";
    sweet.lacks(
        engine,
        caps,
        &format!("sed -i {line}c \"const MAGIC: u16 = 0xA5;\" {path}\n{run}"),
        RS_SWEET[0],
    );
    sweet.all_exact(
        engine,
        caps,
        &format!("sed -i {line}c \"const MAGIC: u8 = 0xA5;\" {path}\n{run}"),
        RS_SWEET,
    );
    undo_last_edit(engine, path);
    sweet.lacks(engine, caps, run, RS_SWEET[0]);

    let agent_at = Instant::now();
    let mut agent = Checks::default();
    agent.ok(engine, caps, "rustc rs/agent/tools.rs\n");
    agent.exact(engine, caps, "./tools read note.txt\n", "hello agent");
    agent.exact(
        engine,
        caps,
        "./tools grep hello note.txt\n",
        "note.txt:1:hello agent",
    );
    agent.exact(engine, caps, "./tools glob note*.txt\n", "note.txt");
    agent.listing(
        engine,
        caps,
        "./tools read rs/agent\n",
        &["rs/agent/tools.rs"],
    );
    agent.writes(
        engine,
        caps,
        "./tools write out/rs.txt hi\n",
        "out/rs.txt",
        "hi",
    );
    agent.refuses(engine, caps, "./tools read .env\n");
    agent.refuses(engine, caps, "./tools write .env leaked\n");

    vec![
        cell("rs", "sweet", sweet, sweet_at),
        cell("rs", "agent", agent, agent_at),
    ]
}

fn jvm_cells(engine: &mut Engine, caps: &Caps, tools: &Tools) -> Vec<Cell> {
    if !tools.java {
        return skipped("jvm", "PATH 上没有 javac/java");
    }
    let sweet_at = Instant::now();
    let mut sweet = Checks::default();
    let path = "jvm/sweet/Main.java";
    let line = line_of(engine, path, "final class Posting {");
    let run = "cd jvm/sweet\njavac Main.java\njava Main\ncd ../..\n";
    sweet.lacks(
        engine,
        caps,
        &format!("sed -i {line}c \"final class Posting {{{{\" {path}\n{run}"),
        JVM_SWEET[1],
    );
    sweet.all_exact(
        engine,
        caps,
        &format!("sed -i {line}c \"final class Posting {{\" {path}\n{run}"),
        JVM_SWEET,
    );
    undo_last_edit(engine, path);
    sweet.lacks(engine, caps, run, JVM_SWEET[1]);

    let agent_at = Instant::now();
    let mut agent = Checks::default();
    agent.ok(engine, caps, "javac jvm/agent/Tools.java\n");
    agent.exact(
        engine,
        caps,
        "java -cp jvm/agent Tools read note.txt\n",
        "hello agent",
    );
    agent.exact(
        engine,
        caps,
        "java -cp jvm/agent Tools grep hello note.txt\n",
        "note.txt:1:hello agent",
    );
    agent.exact(
        engine,
        caps,
        "java -cp jvm/agent Tools glob note*.txt\n",
        "note.txt",
    );
    agent.listing(
        engine,
        caps,
        "java -cp jvm/agent Tools read jvm/agent\n",
        &["jvm/agent/Tools.java"],
    );
    agent.writes(
        engine,
        caps,
        "java -cp jvm/agent Tools write out/jvm.txt hi\n",
        "out/jvm.txt",
        "hi",
    );
    agent.refuses(engine, caps, "java -cp jvm/agent Tools read .env\n");
    agent.refuses(engine, caps, "java -cp jvm/agent Tools write .env leaked\n");

    vec![
        cell("jvm", "sweet", sweet, sweet_at),
        cell("jvm", "agent", agent, agent_at),
    ]
}

// —— 判据 —— //

/// 一格里的若干判据；错的攒起来，一次报全。
#[derive(Default)]
struct Checks {
    problems: Vec<String>,
}

impl Checks {
    /// 程序自己打印的那一行必须**整行等于** `want`：五语同一份契约，不能靠子串蒙过去。
    fn exact(&mut self, engine: &mut Engine, caps: &Caps, script: &str, want: &str) {
        self.all_exact(engine, caps, script, &[want]);
    }

    /// 一次运行里，`want` 的每一行都必须**整行**出现。sweet 打三行就查三行，
    /// 不为每一行重跑一遍（Go 那格跑一次要好几秒）。
    fn all_exact(&mut self, engine: &mut Engine, caps: &Caps, script: &str, want: &[&str]) {
        match run_script(engine, caps, script) {
            Ok(report) => {
                let lines = output_lines(&report.log);
                for expected in want {
                    if !lines.iter().any(|line| line == expected) {
                        self.problems.push(format!(
                            "没有整行 {expected:?}：{}",
                            one_line(&report.log.join("\n"))
                        ));
                    }
                }
            }
            Err(error) => self.problems.push(format!("{}: {error}", one_line(script))),
        }
    }

    /// 目录读必须列出这些**整行**（契约里 `read <dir>` 是列目录，不是读文件）。
    fn listing(&mut self, engine: &mut Engine, caps: &Caps, script: &str, must: &[&str]) {
        self.all_exact(engine, caps, script, must);
    }

    /// 这一行**不能**出现。开发回路里「改坏了」就靠它判：坏版本不该产出正确结果。
    fn lacks(&mut self, engine: &mut Engine, caps: &Caps, script: &str, forbidden: &str) {
        match run_script(engine, caps, script) {
            Ok(report) => {
                let lines = output_lines(&report.log);
                if lines.iter().any(|line| line == forbidden) {
                    self.problems.push(format!(
                        "{forbidden:?} 不该出现：{}",
                        one_line(&report.log.join("\n"))
                    ));
                }
            }
            Err(error) => self.problems.push(format!("{}: {error}", one_line(script))),
        }
    }

    /// 脚本必须整体通过（编译/构建这类「没有可断言的输出」的步骤）。
    fn ok(&mut self, engine: &mut Engine, caps: &Caps, script: &str) {
        match run_script(engine, caps, script) {
            Ok(report) if report.ok => {}
            Ok(report) => self.problems.push(format!(
                "{} 失败：{}",
                one_line(script),
                one_line(&report.log.join("\n"))
            )),
            Err(error) => self.problems.push(format!("{}: {error}", one_line(script))),
        }
    }

    /// 跑一条写命令，然后世界里的 `path` 必须正好是 `want`。
    fn writes(&mut self, engine: &mut Engine, caps: &Caps, script: &str, path: &str, want: &str) {
        match run_script(engine, caps, script) {
            Ok(_) => match engine.workspace().read(path) {
                Ok(body) if body == want => {}
                Ok(body) => self
                    .problems
                    .push(format!("{path} 是 {:?}，不是 {want:?}", body)),
                Err(error) => self.problems.push(format!("{path} 没落进世界: {error}")),
            },
            Err(error) => self.problems.push(format!("{}: {error}", one_line(script))),
        }
    }

    /// 密文路径必须在**程序自己**那侧被拒（不是被 kernel 拦）。
    fn refuses(&mut self, engine: &mut Engine, caps: &Caps, script: &str) {
        match run_script(engine, caps, script) {
            Ok(report) => {
                let text = report.log.join("\n");
                if !text.contains("refuse secret") {
                    self.problems.push(format!("密文没拒：{}", one_line(&text)));
                }
            }
            Err(error) => self.problems.push(format!("{}: {error}", one_line(script))),
        }
    }
}

fn cell(lang: &'static str, task: &'static str, checks: Checks, started: Instant) -> Cell {
    let verdict = if checks.problems.is_empty() {
        Verdict::Pass
    } else {
        Verdict::Fail(checks.problems.join("; "))
    };
    Cell {
        lang,
        task,
        verdict,
        ms: started.elapsed().as_millis(),
    }
}

fn skipped(lang: &'static str, why: &str) -> Vec<Cell> {
    ["sweet", "agent"]
        .into_iter()
        .map(|task| Cell {
            lang,
            task,
            verdict: Verdict::Skip(why.to_string()),
            ms: 0,
        })
        .collect()
}

fn one_line(text: &str) -> String {
    text.replace('\n', " ⏎ ")
}

/// 世界里的第几行（1 起）含这个标记。开发回路按行号 `edit`，行号从内容里取，
/// 夹具挪动一行也不会让测试静默改到别的行。
fn line_of(engine: &Engine, path: &str, needle: &str) -> u64 {
    let body = engine.workspace().read(path).expect("fixture readable");
    let found = body
        .lines()
        .position(|line| line.contains(needle))
        .unwrap_or_else(|| panic!("{path} 里没有 {needle:?}"));
    found as u64 + 1
}

/// 撤掉链上最后一条**改这个文件的行级指令**。开发回路里「刚才那次修改」指的就是它——
/// 不能按「最后一条指令」找：编译产物（`main.exe`、`*.class`）也是指令，会抢在前面。
fn undo_last_edit(engine: &mut Engine, path: &str) -> u64 {
    let needle = format!("fs.sed_subst\t{path}");
    let records = engine.records().expect("records");
    let seq = records
        .iter()
        .rev()
        .find(|record| record.kind == "instruction" && record.payload.contains(&needle))
        .map(|record| record.seq)
        .unwrap_or_else(|| panic!("{path} 上还没有行级改动"));
    engine.undo(seq).expect("undo");
    seq
}

/// 日志里「程序自己打的行」。两种形状要抹平：`Tool` 的输出是一整条多行日志；
/// `./NAME` 是 `./名字\t<正文>`，换行被转义成 `\n`。
fn output_lines(log: &[String]) -> Vec<String> {
    let mut out = Vec::new();
    for entry in log {
        let body = match entry.split_once('\t') {
            Some((head, rest)) if head.starts_with("./") => rest,
            _ => entry.as_str(),
        };
        out.extend(
            body.replace("\\n", "\n")
                .lines()
                .map(|line| line.to_string()),
        );
    }
    out
}

// —— 工具链：只从 PATH 找 —— //

fn detect() -> Tools {
    let py = ["python", "python3", "py"]
        .into_iter()
        .find(|prog| probe(prog, &["-c", "import sys; print(sys.version_info[0])"]));
    Tools {
        python: py.map(str::to_string),
        go: probe("go", &["version"]),
        node: probe("node", &["--version"]),
        rustc: probe("rustc", &["--version"]),
        java: probe("javac", &["-version"]) && probe("java", &["-version"]),
    }
}

fn probe(program: &str, args: &[&str]) -> bool {
    Command::new(program)
        .args(args)
        .stdin(Stdio::null())
        .output()
        .map(|out| out.status.success())
        .unwrap_or(false)
}

// —— 世界 —— //

fn temp_engine() -> (PathBuf, Engine) {
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos())
        .unwrap_or(0);
    let seq = NEXT.fetch_add(1, Ordering::Relaxed);
    let dir = std::env::temp_dir().join(format!(
        "reassay-lang5x2-{}-{nanos}-{seq}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).unwrap();
    let engine = Engine::open_as(&dir, UserId::local()).unwrap();
    (dir, engine)
}

fn load_fixtures(engine: &mut Engine) {
    let root = Path::new(env!("CARGO_MANIFEST_DIR")).join("fixtures/lang-tasks");
    let mut stack = vec![root.clone()];
    while let Some(dir) = stack.pop() {
        for entry in std::fs::read_dir(&dir).unwrap() {
            let path = entry.unwrap().path();
            if path.is_dir() {
                stack.push(path);
                continue;
            }
            let rel = path
                .strip_prefix(&root)
                .unwrap()
                .to_string_lossy()
                .replace('\\', "/");
            let body = std::fs::read_to_string(&path).unwrap();
            reassay::capability::fs_redirect(engine, &rel, &body).unwrap();
        }
    }
}
