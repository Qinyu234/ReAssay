use reassay::capability::{Capability, Caps};
use reassay::checkpoint;
use reassay::complete;
use reassay::engine::Engine;
use reassay::instruction::{self, StoredEvent};
use reassay::mcp::{self, MessageRequest};
use reassay::message;
use reassay::monitor::EventKind;
use reassay::projection::{self, Projection};
use reassay::trial;
use std::env;
use std::fs;
use std::io;
use std::process;

fn main() {
    if let Err(error) = run() {
        eprintln!("error: {error}");
        process::exit(1);
    }
}

fn run() -> io::Result<()> {
    let mut args: Vec<String> = env::args().collect();
    // user_id 是接口参数：每条命令由调用方给；缺省值由接口取 local，内核不补。
    let user = take_user(&mut args)?;
    match args.as_slice() {
        [_, command, root] if command == "init" => {
            // 世界目录和账本目录是**兄弟**（`<root>` 与 `<root>.reassay`）。
            // 删了世界不删账本，旧的链会被重新接上，`verify` 立刻对不上——
            // 所以这里不猜意图：已有账本就拒绝，要重开请显式 `reset`。
            let engine = Engine::open_as(root, user.clone())?;
            let records = engine.records()?;
            if !records.is_empty() {
                return Err(io::Error::new(
                    io::ErrorKind::AlreadyExists,
                    format!(
                        "{} 已经有账本（{} 条记录）；重开世界请先 `reassay reset {}`",
                        root,
                        records.len(),
                        root
                    ),
                ));
            }
            println!("{}", engine.workspace().root().display());
            Ok(())
        }
        // 显式重开：账本与世界一起清掉，两者必须同时干净，否则又会链/盘不一致。
        [_, command, root] if command == "reset" => {
            let engine = Engine::open_as(root, user.clone())?;
            let state = engine.state_dir().to_path_buf();
            drop(engine);
            let _ = std::fs::remove_dir_all(&state);
            let _ = std::fs::remove_dir_all(root);
            println!("reset {root}（账本与世界都已清空）");
            Ok(())
        }
        [_, command, root] if command == "list" => {
            let workspace = reassay::engine::open_workspace(root)?;
            for path in workspace.list()? {
                println!("{path}");
            }
            Ok(())
        }
        [_, command, root] if command == "records" => {
            let engine = Engine::open_as(root, user.clone())?;
            for entry in engine.records()? {
                println!(
                    "{}\t{}\t{}",
                    entry.seq,
                    entry.kind,
                    display_payload(&entry.payload)
                );
            }
            Ok(())
        }
        [_, command, root] if command == "verify" => {
            let engine = Engine::open_as(root, user.clone())?;
            let state = engine.verify()?;
            println!(
                "instructions={} decisions={} reads={} external_events={} outbound_events={} denials={} matched={}",
                state.instructions,
                state.decisions,
                state.reads,
                state.external_events,
                state.outbound_events,
                state.denials,
                state.matched
            );
            if !state.matched {
                process::exit(1);
            }
            Ok(())
        }
        [_, command, root] if command == "model" => {
            let engine = Engine::open_as(root, user.clone())?;
            print!("{}", Projection::fold(&engine)?.render_text());
            Ok(())
        }
        [_, command, root, flag] if command == "model" && flag == "--json" => {
            let engine = Engine::open_as(root, user.clone())?;
            print!("{}", Projection::fold(&engine)?.render_json());
            Ok(())
        }
        [_, command, left, right] if command == "compare" => {
            let left = Projection::fold(&Engine::open_as(left, user.clone())?)?;
            let right = Projection::fold(&Engine::open_as(right, user.clone())?)?;
            print!("{}", projection::compare(&left, &right).render_text());
            Ok(())
        }
        [_, command, left, right, flag] if command == "compare" && flag == "--json" => {
            let left = Projection::fold(&Engine::open_as(left, user.clone())?)?;
            let right = Projection::fold(&Engine::open_as(right, user.clone())?)?;
            print!("{}", projection::compare(&left, &right).render_json());
            Ok(())
        }
        [_, command, root, relative] if command == "read" => {
            let workspace = reassay::engine::open_workspace(root)?;
            print!("{}", workspace.read(relative)?);
            Ok(())
        }
        [_, command, root, relative] if command == "remove" => {
            let mut engine = Engine::open_as(root, user.clone())?;
            let seq = engine.execute(StoredEvent::rm(relative.clone()))?;
            println!("{seq}");
            Ok(())
        }
        [_, command, root, seq] if command == "undo" => {
            let target = seq
                .parse::<u64>()
                .map_err(|_| io::Error::new(io::ErrorKind::InvalidInput, "seq must be a number"))?;
            let mut engine = Engine::open_as(root, user.clone())?;
            let applied = engine.undo(target)?;
            println!("{applied}");
            Ok(())
        }
        [_, command, root, relative, content] if command == "write" => {
            let mut engine = Engine::open_as(root, user.clone())?;
            let seq = engine.execute(StoredEvent::redirect(
                relative.clone(),
                content.as_bytes().to_vec(),
            ))?;
            println!("{seq}");
            Ok(())
        }
        [_, command, root, kind, contract, payload] if command == "event" => {
            let kind = EventKind::parse(kind)?;
            let mut engine = Engine::open_as(root, user.clone())?;
            let seq = engine.event(kind, contract, payload)?;
            println!("{seq}");
            Ok(())
        }
        [_, command, left, right] if command == "trial" => {
            let a = trial::snapshot(left)?;
            let b = trial::snapshot(right)?;
            match trial::first_difference(&a, &b) {
                Some(diff) => println!(
                    "matched=false\tfirst_difference={}\tpresent_left={}\tpresent_right={}\tfiles_left={}\tfiles_right={}",
                    diff.path, diff.present_left, diff.present_right, a.len(), b.len()
                ),
                None => println!("matched=true\tfiles_left={}\tfiles_right={}", a.len(), b.len()),
            }
            Ok(())
        }
        [_, command, root, name] if command == "checkpoint" => {
            let engine = Engine::open_as(root, user.clone())?;
            let path = checkpoint::save(&engine, name)?;
            println!("{}", path.display());
            Ok(())
        }
        [_, command, root, name] if command == "restore" => {
            let mut engine = Engine::open_as(root, user.clone())?;
            checkpoint::restore(&mut engine, name)?;
            let state = engine.verify()?;
            println!("restored={name}\tmatched={}", state.matched);
            if !state.matched {
                process::exit(1);
            }
            Ok(())
        }
        [_, command, root, dialogue] if command == "messages" => {
            let engine = Engine::open_as(root, user.clone())?;
            for block in message::list_blocks(&engine, dialogue)? {
                println!(
                    "{}\t{}\t{}",
                    block.seq,
                    block.role.as_str(),
                    display_payload(&block.body)
                );
            }
            Ok(())
        }
        [_, command, root, dialogue, budget_text] if command == "context" => {
            let budget = budget_text.parse::<u64>().map_err(|_| {
                io::Error::new(io::ErrorKind::InvalidInput, "budget must be a number")
            })?;
            let engine = Engine::open_as(root, user.clone())?;
            let (compiled, rendered) = complete::compile_dialogue(&engine, dialogue, budget, "")?;
            println!(
                "choice={:?}\torder={:?}\tblocks={}\tprice={}",
                compiled.choice,
                compiled.strategy.order(),
                compiled.strategy.len(),
                compiled.total_price
            );
            print!("{rendered}");
            Ok(())
        }
        [_, command, root, dialogue, user_path, assistant_path, budget_text]
            if command == "complete" =>
        {
            let budget = budget_text.parse::<u64>().map_err(|_| {
                io::Error::new(io::ErrorKind::InvalidInput, "budget must be a number")
            })?;
            let user_body = fs::read_to_string(user_path)?;
            let assistant = fs::read_to_string(assistant_path)?;
            let mut engine = Engine::open_as(root, user.clone())?;
            let result = complete::complete(&mut engine, dialogue, &user_body, &assistant, budget)?;
            for item in &result.executed {
                println!("executed={item}");
            }
            println!(
                "ok=true\tchoice={:?}\tuser_seq={}\tassistant_seq={}\tprice={}",
                result.choice, result.user_seq, result.assistant_seq, result.context_price
            );
            Ok(())
        }
        [_, command, root, dialogue, text] if command == "mcp-message" => {
            let mut engine = Engine::open_as(root, user.clone())?;
            let reply = mcp::message(
                &mut engine,
                &MessageRequest {
                    dialogue: dialogue.clone(),
                    text: text.clone(),
                },
            )?;
            println!(
                "accepted={}\tdialogue={}\tuser_seq={}\thint={}",
                reply.accepted, reply.dialogue, reply.user_seq, reply.hint
            );
            Ok(())
        }
        [_, command, root, script] if command == "agent" || command == "mcp-run" => {
            run_script_cli(root, script, &[], &user)
        }
        // 授予额外能力：`mcp-run <root> <script> net,rust`。
        // 「一次授予」必须能被说出来，否则网络和界面在命令行走不通。
        [_, command, root, script, grants] if command == "agent" || command == "mcp-run" => {
            let extra: Vec<&str> = grants.split(',').map(str::trim).collect();
            run_script_cli(root, script, &extra, &user)
        }
        // 预编译：只看语法，不碰世界、不写链。
        [_, command, script] if command == "plan" => {
            let source = fs::read_to_string(script)?;
            print!(
                "{}",
                reassay::plan::render(&reassay::plan::compile(&source)?)
            );
            Ok(())
        }
        [_, command] if command == "tools" => {
            for kind in instruction::KindSet::standard().kinds() {
                println!("{kind}");
            }
            Ok(())
        }
        [_, command, root, needle] if command == "objects-grep" => {
            let engine = Engine::open_as(root, user.clone())?;
            let hits = reassay::search::grep_objects(
                &engine.objects(),
                needle,
                reassay::search::GrepOptions {
                    ignore_case: false,
                    line_numbers: true,
                    invert: false,
                },
            )?;
            for hit in hits {
                println!("{}", hit.render(true));
            }
            Ok(())
        }
        // `check --record`：先判、再把判定记进链、再判一次报给用户（这次含台账自检 R20）。
        [_, command, sub, root, flag] if command == "req" && sub == "check" && flag == "--record" => {
            let set = requirement_set()?;
            let mut engine = Engine::open_as(root, user.clone())?;
            let readings = reassay::requirement::check(&reassay::requirement::collect(&engine)?);
            if reassay::requirement::status(&engine, set)?.stale {
                reassay::requirement::record_requirements(&mut engine, set)?;
            }
            reassay::requirement::record_check(&mut engine, set, &readings)?;
            let failures = report_readings(&reassay::requirement::check(
                &reassay::requirement::collect(&engine)?,
            ));
            if failures > 0 {
                process::exit(1);
            }
            Ok(())
        }
        // FRET 流程的命令面：需求不是文档摆件——能 lint、能导出语义、能对世界实跑、能入账。
        [_, command, sub] if command == "req" => match sub.as_str() {
            "list" => {
                let set = requirement_set()?;
                println!("## R 表");
                for row in &set.requirements {
                    println!(
                        "{}\t{}\t{}\t{}\t{}\t{}\t{}",
                        row.tier.label(),
                        row.id,
                        row.component.label(),
                        row.scope.label(),
                        row.timing.label(),
                        row.method.label(),
                        row.sentence
                    );
                }
                println!("## P 表");
                for row in &set.project {
                    println!(
                        "{}\t{}\t{}\t{}\t{}\t{}\t{}",
                        row.tier.label(),
                        row.id,
                        row.component.label(),
                        row.scope.label(),
                        row.timing.label(),
                        row.method.label(),
                        row.sentence
                    );
                }
                Ok(())
            }
            "lint" => {
                let set = requirement_set()?;
                let problems = reassay::requirement::lint(set);
                for problem in &problems {
                    println!("{problem}");
                }
                if problems.is_empty() {
                    println!(
                        "ok\ttrue\trequirements={}\tfeature={}\tproject={}",
                        set.requirements.len() + set.project.len(),
                        set.requirements.len(),
                        set.project.len()
                    );
                    Ok(())
                } else {
                    process::exit(1);
                }
            }
            "semantics" => {
                let set = requirement_set()?;
                print!("{}", reassay::requirement::render_semantics(set));
                Ok(())
            }
            other => Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                format!("unknown req subcommand {other}: list|lint|semantics|check"),
            )),
        },
        [_, command, sub, argument] if command == "req" => match sub.as_str() {
            // FRET 的 `formalize`：一句话先问形状，再决定要不要写进表。
            "formalize" => {
                let set = requirement_set()?;
                let formal = match reassay::requirement::formalize(set, argument) {
                    Ok(formal) => formal,
                    Err(error) => {
                        println!("error\t{error}");
                        process::exit(1);
                    }
                };
                println!("范围\t{}", formal.scope);
                println!("条件\t{}", formal.condition);
                println!("组件\t{}", formal.component);
                println!(
                    "行为\t{}{}",
                    if formal.negated { "not " } else { "" },
                    formal.behavior
                );
                println!("不变式\t{}", formal.invariant);
                println!("响应\t{}", formal.response);
                println!("过去时\t{}", formal.past);
                println!("谓词\t{}", formal.terms.join(","));
                if formal.undeclared.is_empty() {
                    println!("ok\ttrue");
                    Ok(())
                } else {
                    for word in &formal.undeclared {
                        println!("FRET-003\t未声明词 {word:?}");
                    }
                    println!("ok\tfalse");
                    process::exit(1);
                }
            }
            "record" => {
                let set = requirement_set()?;
                let mut engine = Engine::open_as(argument, user.clone())?;
                let seq = reassay::requirement::record_requirements(&mut engine, set)?;
                println!(
                    "seq={seq}\tcount={}\tdigest={}",
                    set.requirements.len() + set.project.len(),
                    reassay::requirement::set_digest(set)
                );
                Ok(())
            }
            "status" => {
                let set = requirement_set()?;
                let engine = Engine::open_as(argument, user.clone())?;
                let status = reassay::requirement::status(&engine, set)?;
                println!(
                    "count={}\tstale={}\tpassing={}\tpassed={}/{}\trecorded_at={}\tchecked_at={}\tdigest={}",
                    status.count,
                    status.stale,
                    status.passing,
                    status.passed,
                    reassay::requirement::monitors().len() - 1,
                    status
                        .recorded_at
                        .map(|seq| seq.to_string())
                        .unwrap_or_else(|| "-".into()),
                    status
                        .checked_at
                        .map(|seq| seq.to_string())
                        .unwrap_or_else(|| "-".into()),
                    status.digest
                );
                if !status.failed.is_empty() {
                    println!("failed={}", status.failed.join(","));
                }
                if !status.skipped.is_empty() {
                    println!("skipped={}", status.skipped.join(","));
                }
                if status.stale || !status.passing {
                    process::exit(1);
                }
                Ok(())
            }
            // 一次判定：`check` 只报，`check --record` 连判定一起入链（见 F20）。
            "check" => {
                let engine = Engine::open_as(argument, user.clone())?;
                let failures = report_readings(&reassay::requirement::check(
                    &reassay::requirement::collect(&engine)?,
                ));
                if failures > 0 {
                    process::exit(1);
                }
                Ok(())
            }
            other => Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                format!("unknown req subcommand {other}: list|lint|semantics|formalize|record|status|check"),
            )),
        },
        [_, command, root] if command == "tool-map" => {
            let engine = Engine::open_as(root, user.clone())?;
            for row in reassay::tool_map::list(engine.state_dir())? {
                println!("{}\t{}\t{}", row.tool, &row.argv_digest[..12], row.seq);
            }
            Ok(())
        }
        _ => {
            eprintln!(
                "usage: reassay init|reset|list|records|verify|model|tools <root>\n       model <root> --json\n       compare <left> <right> [--json]\n       read|remove <root> <path>\n       undo <root> <seq>\n       write <root> <path> <content>\n       event <root> external|outbound <contract> <payload>\n       trial <left> <right>\n       agent|mcp-run <root> <script> [net,rust,sql,model,confidential]\n       plan <script>\n       checkpoint|restore <root> <name>\n       messages <root> <dialogue>\n       context <root> <dialogue> <budget>\n       complete <root> <dialogue> <user.txt> <assistant.txt> <budget>\n       mcp-message <root> <dialogue> <text>\n       objects-grep <root> <needle>\n       tool-map <root>\n       req list|lint|semantics\n       req formalize '<sentence>'\n       req record|status <root>\n       req check <root> [--record]"
            );
            process::exit(2);
        }
    }
}

/// 需求表是编进二进制的（`include_str!`）：文档改了不重新编译，`req list` 与
/// `docs/requirements/features.md` 就会各说各话——所以只有一条读取路径。
fn requirement_set() -> io::Result<&'static reassay::requirement::Set> {
    reassay::requirement::load().map_err(|error| io::Error::new(io::ErrorKind::InvalidData, error))
}

/// 逐条打印判定，返回 fail 条数。`skip` 照报但不计通过（台账里也一样）。
fn report_readings(readings: &[reassay::requirement::Reading]) -> usize {
    let mut failures = 0;
    let mut skipped = 0;
    for reading in readings {
        println!(
            "{}\t{}\t{}",
            reading.id,
            reading.verdict.label(),
            reading.verdict.text()
        );
        match reading.verdict {
            reassay::requirement::Verdict::Fail(_) => failures += 1,
            reassay::requirement::Verdict::Skip(_) => skipped += 1,
            reassay::requirement::Verdict::Pass(_) => {}
        }
    }
    println!(
        "monitored={}\tpass={}\tfail={failures}\tskip={skipped}",
        readings.len(),
        readings.len() - failures - skipped
    );
    failures
}

/// 跑一份脚本。默认只开 `Fs` + `Exec`；额外能力要**显式说出**才授予
/// （`net`、`rust`、`sql`、`model`）——「一次授予」得有个能敲的地方。
fn run_script_cli(
    root: &str,
    script: &str,
    grants: &[&str],
    user: &reassay::user::UserId,
) -> io::Result<()> {
    let source = fs::read_to_string(script)?;
    let mut open = Caps::default_open().list().to_vec();
    for grant in grants.iter().filter(|grant| !grant.is_empty()) {
        let capability = Capability::parse(grant)?;
        if !open.contains(&capability) {
            open.push(capability);
        }
    }
    let mut engine = Engine::open_as(root, user.clone())?;
    let report = mcp::run_script(&mut engine, &Caps::with(open), &source)?;
    for line in &report.log {
        println!("{line}");
    }
    if let Some(stopped) = report.stopped_at {
        println!("ok=false\tstopped_at={stopped}");
        process::exit(1);
    }
    println!("ok=true");
    Ok(())
}

fn display_payload(value: &str) -> String {
    value
        .replace('\\', "\\\\")
        .replace('\t', "\\t")
        .replace('\n', "\\n")
        .replace('\r', "\\r")
        .replace('\u{1f}', " | ")
}

/// 取出 `--user <id>`／`--user=<id>`；缺省＝接口给 `local`。
///
/// 用户是接口参数，不是环境变量：同一个二进制可以被不同调用方以不同用户驱动。
fn take_user(args: &mut Vec<String>) -> io::Result<reassay::user::UserId> {
    let mut value: Option<String> = None;
    let mut kept: Vec<String> = Vec::with_capacity(args.len());
    let mut at = 0;
    while at < args.len() {
        let arg = &args[at];
        if arg == "--user" {
            let next = args.get(at + 1).cloned().ok_or_else(|| {
                io::Error::new(io::ErrorKind::InvalidInput, "--user needs a value")
            })?;
            value = Some(next);
            at += 2;
            continue;
        }
        if let Some(rest) = arg.strip_prefix("--user=") {
            value = Some(rest.to_string());
            at += 1;
            continue;
        }
        kept.push(arg.clone());
        at += 1;
    }
    *args = kept;
    match value {
        Some(value) => reassay::user::UserId::parse(&value),
        None => Ok(reassay::user::UserId::local()),
    }
}
