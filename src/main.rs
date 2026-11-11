use reassay::agent;
use reassay::capability::Caps;
use reassay::checkpoint;
use reassay::complete;
use reassay::engine::Engine;
use reassay::fs_workspace::FsWorkspace;
use reassay::instruction::{self, Command};
use reassay::mcp::{self, MessageRequest};
use reassay::message;
use reassay::monitor::EventKind;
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
            let workspace = FsWorkspace::open(root)?;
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
                "instructions={} external_events={} outbound_events={} denials={} matched={}",
                state.instructions,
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
        [_, command, root, relative] if command == "read" => {
            let workspace = FsWorkspace::open(root)?;
            print!("{}", workspace.read(relative)?);
            Ok(())
        }
        [_, command, root, relative] if command == "remove" => {
            let mut engine = Engine::open(root)?;
            let seq = engine.execute(Command::delete(relative.clone()))?;
            println!("{seq}");
            Ok(())
        }
        [_, command, root, seq] if command == "undo" => {
            let target = seq.parse::<u64>().map_err(|_| {
                io::Error::new(io::ErrorKind::InvalidInput, "seq must be a number")
            })?;
            let mut engine = Engine::open(root)?;
            let applied = engine.undo(target)?;
            println!("{applied}");
            Ok(())
        }
        [_, command, root, relative, content] if command == "write" => {
            let mut engine = Engine::open(root)?;
            let seq = engine.execute(Command::write(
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
        [_, command, root, script] if command == "agent" => {
            let source = fs::read_to_string(script)?;
            let mut engine = Engine::open(root)?;
            let result = agent::run(&mut engine, &source)?;
            for step in &result.steps {
                match step.seq {
                    Some(seq) => println!(
                        "step={}\taction={}\tseq={}\tdetail={}",
                        step.index,
                        step.action,
                        seq,
                        display_payload(&step.detail)
                    ),
                    None => println!(
                        "step={}\taction={}\tdetail={}",
                        step.index,
                        step.action,
                        display_payload(&step.detail)
                    ),
                }
            }
            if let Some(stopped) = result.stopped_at {
                println!("ok=false\tstopped_at={stopped}");
                process::exit(1);
            }
            println!("ok=true\tsteps={}", result.steps.len());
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
        [_, command, root, script] if command == "mcp-run" => {
            let source = fs::read_to_string(script)?;
            let mut engine = Engine::open(root)?;
            let report = mcp::run_script(&mut engine, &Caps::default_open(), &source)?;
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
        [_, command] if command == "tools" => {
            for entry in instruction::REGISTERED {
                println!(
                    "{}\t{}\t{}\t{}",
                    entry.prefix,
                    entry.permission.as_str(),
                    entry.capability,
                    entry.mutates
                );
            }
            Ok(())
        }
        _ => {
            eprintln!(
                "usage: reassay init|list|records|verify|tools <root>\n       read|remove <root> <path>\n       undo <root> <seq>\n       write <root> <path> <content>\n       event <root> external|outbound <contract> <payload>\n       trial <left> <right>\n       agent <root> <script>\n       checkpoint|restore <root> <name>\n       messages <root> <dialogue>\n       context <root> <dialogue> <budget>\n       complete <root> <dialogue> <user.txt> <assistant.txt> <budget>\n       mcp-message <root> <dialogue> <text>\n       mcp-run <root> <script>"
            );
            process::exit(2);
        }
    }
}

fn display_payload(value: &str) -> String {
    value
        .replace('\\', "\\\\")
        .replace('\t', "\\t")
        .replace('\n', "\\n")
        .replace('\r', "\\r")
}
