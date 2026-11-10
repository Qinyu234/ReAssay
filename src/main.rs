mod engine;
mod feature;
mod fs_workspace;
mod instruction;
mod monitor;
mod record;
mod trial;

use engine::Engine;
use feature::run as run_feature;
use fs_workspace::FsWorkspace;
use instruction::Command;
use monitor::EventKind;
use std::env;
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
        [_, command, root, manifest] if command == "feature" => {
            let mut engine = Engine::open(root)?;
            let last = run_feature(&mut engine, manifest)?;
            println!("{last}");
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
                "usage: reassay init|list|records|verify|tools <root>\n       read|remove <root> <path>\n       undo <root> <seq>\n       write <root> <path> <content>\n       event <root> external|outbound <contract> <payload>\n       feature <root> <manifest>\n       trial <left> <right>"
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
