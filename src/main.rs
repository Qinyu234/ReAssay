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
    let args: Vec<String> = env::args().collect();
    match args.as_slice() {
        [_, command, root] if command == "init" => {
            let engine = Engine::open(root)?;
            println!("{}", engine.workspace().root().display());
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
            let engine = Engine::open(root)?;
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
            let engine = Engine::open(root)?;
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
            let engine = Engine::open(root)?;
            print!("{}", Projection::fold(&engine)?.render_text());
            Ok(())
        }
        [_, command, root, flag] if command == "model" && flag == "--json" => {
            let engine = Engine::open(root)?;
            print!("{}", Projection::fold(&engine)?.render_json());
            Ok(())
        }
        [_, command, left, right] if command == "compare" => {
            let left = Projection::fold(&Engine::open(left)?)?;
            let right = Projection::fold(&Engine::open(right)?)?;
            print!("{}", projection::compare(&left, &right).render_text());
            Ok(())
        }
        [_, command, left, right, flag] if command == "compare" && flag == "--json" => {
            let left = Projection::fold(&Engine::open(left)?)?;
            let right = Projection::fold(&Engine::open(right)?)?;
            print!("{}", projection::compare(&left, &right).render_json());
            Ok(())
        }
        [_, command, root, relative] if command == "read" => {
            let workspace = reassay::engine::open_workspace(root)?;
            print!("{}", workspace.read(relative)?);
            Ok(())
        }
        [_, command, root, relative] if command == "remove" => {
            let mut engine = Engine::open(root)?;
            let seq = engine.execute(StoredEvent::rm(relative.clone()))?;
            println!("{seq}");
            Ok(())
        }
        [_, command, root, seq] if command == "undo" => {
            let target = seq
                .parse::<u64>()
                .map_err(|_| io::Error::new(io::ErrorKind::InvalidInput, "seq must be a number"))?;
            let mut engine = Engine::open(root)?;
            let applied = engine.undo(target)?;
            println!("{applied}");
            Ok(())
        }
        [_, command, root, relative, content] if command == "write" => {
            let mut engine = Engine::open(root)?;
            let seq = engine.execute(StoredEvent::redirect(
                relative.clone(),
                content.as_bytes().to_vec(),
            ))?;
            println!("{seq}");
            Ok(())
        }
        [_, command, root, kind, contract, payload] if command == "event" => {
            let kind = EventKind::parse(kind)?;
            let mut engine = Engine::open(root)?;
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
            let engine = Engine::open(root)?;
            let path = checkpoint::save(&engine, name)?;
            println!("{}", path.display());
            Ok(())
        }
        [_, command, root, name] if command == "restore" => {
            let mut engine = Engine::open(root)?;
            checkpoint::restore(&mut engine, name)?;
            let state = engine.verify()?;
            println!("restored={name}\tmatched={}", state.matched);
            if !state.matched {
                process::exit(1);
            }
            Ok(())
        }
        [_, command, root, dialogue] if command == "messages" => {
            let engine = Engine::open(root)?;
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
            let engine = Engine::open(root)?;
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
            let user = fs::read_to_string(user_path)?;
            let assistant = fs::read_to_string(assistant_path)?;
            let mut engine = Engine::open(root)?;
            let result = complete::complete(&mut engine, dialogue, &user, &assistant, budget)?;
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
            let mut engine = Engine::open(root)?;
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
            run_script_cli(root, script, &[])
        }
        // 授予额外能力：`mcp-run <root> <script> net,rust`。
        // 「一次授予」必须能被说出来，否则网络和界面在命令行走不通。
        [_, command, root, script, grants] if command == "agent" || command == "mcp-run" => {
            let extra: Vec<&str> = grants.split(',').map(str::trim).collect();
            run_script_cli(root, script, &extra)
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
            let engine = Engine::open(root)?;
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
        [_, command, root] if command == "tool-map" => {
            let engine = Engine::open(root)?;
            for row in reassay::tool_map::list(engine.state_dir())? {
                println!("{}\t{}\t{}", row.tool, &row.argv_digest[..12], row.seq);
            }
            Ok(())
        }
        _ => {
            eprintln!(
                "usage: reassay init|list|records|verify|model|tools <root>\n       model <root> --json\n       compare <left> <right> [--json]\n       read|remove <root> <path>\n       undo <root> <seq>\n       write <root> <path> <content>\n       event <root> external|outbound <contract> <payload>\n       trial <left> <right>\n       agent|mcp-run <root> <script> [net,rust,sql,model,confidential]\n       plan <script>\n       checkpoint|restore <root> <name>\n       messages <root> <dialogue>\n       context <root> <dialogue> <budget>\n       complete <root> <dialogue> <user.txt> <assistant.txt> <budget>\n       mcp-message <root> <dialogue> <text>\n       objects-grep <root> <needle>\n       tool-map <root>"
            );
            process::exit(2);
        }
    }
}

/// 跑一份脚本。默认只开 `Fs` + `Exec`；额外能力要**显式说出**才授予
/// （`net`、`rust`、`sql`、`model`）——「一次授予」得有个能敲的地方。
fn run_script_cli(root: &str, script: &str, grants: &[&str]) -> io::Result<()> {
    let source = fs::read_to_string(script)?;
    let mut open = Caps::default_open().list().to_vec();
    for grant in grants.iter().filter(|grant| !grant.is_empty()) {
        let capability = Capability::parse(grant)?;
        if !open.contains(&capability) {
            open.push(capability);
        }
    }
    let mut engine = Engine::open(root)?;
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
}
