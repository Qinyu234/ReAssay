use crate::engine::Engine;
use crate::fs_workspace::FsWorkspace;
use crate::instruction::Command;
use crate::monitor::EventKind;
use std::io;

pub const PROVIDERS: &[&str] = &[
    "py3", "uv", "rust", "go", "ts", "java", "c", "sqlite", "pgsql",
];

#[derive(Debug)]
pub enum Observation {
    Read(String),
    ListDir(String),
    StatPath(String),
    StatBlob(String),
}

impl Observation {
    pub fn describe(&self) -> String {
        match self {
            Observation::Read(path) => format!("read {path}"),
            Observation::ListDir(path) => format!("list_dir {path}"),
            Observation::StatPath(path) => format!("stat_path {path}"),
            Observation::StatBlob(path) => format!("stat_blob {path}"),
        }
    }
}

pub struct FeatureSpec {
    pub provider: String,
    pub name: String,
    pub commands: Vec<Command>,
    pub observations: Vec<Observation>,
}

pub fn extract(workspace: &FsWorkspace, manifest: &str) -> io::Result<FeatureSpec> {
    let raw = workspace.read(manifest)?;
    parse(&raw)
}

pub fn run(engine: &mut Engine, manifest: &str) -> io::Result<u64> {
    let spec = match extract(engine.workspace(), manifest) {
        Ok(spec) => spec,
        Err(error) => {
            let _ = engine.record_denial(manifest, &error.to_string());
            let _ = engine.workspace().remove(manifest);
            return Err(error);
        }
    };
    let registration = engine.event(
        EventKind::External,
        "feature-extraction/1",
        &format!(
            "provider={} name={} commands={} observations={}",
            spec.provider,
            spec.name,
            spec.commands.len(),
            spec.observations.len()
        ),
    )?;
    let mut last = registration;
    for command in &spec.commands {
        last = engine.execute(command.clone())?;
    }
    for observation in &spec.observations {
        last = engine.event(
            EventKind::External,
            "feature-extraction/observation",
            &observation.describe(),
        )?;
    }
    engine.workspace().remove(manifest)?;
    Ok(last)
}

fn parse(raw: &str) -> io::Result<FeatureSpec> {
    if let Some(marker) = shell_marker(raw) {
        return Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            format!("declaration carries shell marker `{marker}`"),
        ));
    }
    let mut lines = raw.lines();
    let header = lines.next().ok_or_else(|| invalid("empty declaration"))?;
    let (provider, name) = parse_header(header)?;
    if !PROVIDERS.contains(&provider.as_str()) {
        return Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            format!("provider `{provider}` is not whitelisted"),
        ));
    }
    let mut commands = Vec::new();
    let mut observations = Vec::new();
    for line in lines {
        if line.trim().is_empty() {
            continue;
        }
        let (command, observation) = parse_operation(line)?;
        if let Some(command) = command {
            commands.push(command);
        } else if let Some(observation) = observation {
            observations.push(observation);
        }
    }
    Ok(FeatureSpec {
        provider,
        name,
        commands,
        observations,
    })
}

fn parse_header(line: &str) -> io::Result<(String, String)> {
    let tokens: Vec<&str> = line.split_whitespace().collect();
    if tokens.len() != 3 || tokens[0] != "feature" {
        return Err(invalid("first line must be: feature <provider> <name>"));
    }
    Ok((tokens[1].to_string(), tokens[2].to_string()))
}

fn parse_operation(line: &str) -> io::Result<(Option<Command>, Option<Observation>)> {
    let bytes = line.as_bytes();
    let mut idx = 0;
    while idx < bytes.len() && bytes[idx].is_ascii_whitespace() {
        idx += 1;
    }
    let verb_start = idx;
    while idx < bytes.len() && !bytes[idx].is_ascii_whitespace() {
        idx += 1;
    }
    let verb = &line[verb_start..idx];
    while idx < bytes.len() && bytes[idx].is_ascii_whitespace() {
        idx += 1;
    }
    let args_start = idx;
    let args: Vec<&str> = line[args_start..].split_whitespace().collect();
    match verb {
        "write" => {
            let (path, content) = require_path_and_content(&line[args_start..], &args)?;
            Ok((Some(Command::write(path, content)), None))
        }
        "append" => {
            let (path, content) = require_path_and_content(&line[args_start..], &args)?;
            Ok((Some(Command::Append { path, content }), None))
        }
        "edit" => {
            if args.len() < 4 {
                return Err(invalid("edit needs: path from to content"));
            }
            let from = args[1].parse::<u64>().map_err(|_| invalid("edit from not a number"))?;
            let to = args[2].parse::<u64>().map_err(|_| invalid("edit to not a number"))?;
            let content = tail_after(&line[args_start..], 3)?;
            Ok((
                Some(Command::Edit {
                    path: args[0].to_string(),
                    from,
                    to,
                    content,
                }),
                None,
            ))
        }
        "insert" => {
            if args.len() < 3 {
                return Err(invalid("insert needs: path after content"));
            }
            let after = args[1]
                .parse::<u64>()
                .map_err(|_| invalid("insert after not a number"))?;
            let content = tail_after(&line[args_start..], 2)?;
            Ok((
                Some(Command::Insert {
                    path: args[0].to_string(),
                    after,
                    content,
                }),
                None,
            ))
        }
        "delete_path" => {
            require_single_path(&args)?;
            Ok((Some(Command::delete(args[0].to_string())), None))
        }
        "restore_path" => {
            require_single_path(&args)?;
            Ok((
                Some(Command::RestorePath {
                    path: args[0].to_string(),
                }),
                None,
            ))
        }
        "copy_path" => {
            require_two_paths(&args)?;
            Ok((
                Some(Command::CopyPath {
                    src: args[0].to_string(),
                    dst: args[1].to_string(),
                }),
                None,
            ))
        }
        "move_path" => {
            require_two_paths(&args)?;
            Ok((
                Some(Command::MovePath {
                    src: args[0].to_string(),
                    dst: args[1].to_string(),
                }),
                None,
            ))
        }
        "read" => {
            require_single_path(&args)?;
            Ok((None, Some(Observation::Read(args[0].to_string()))))
        }
        "list_dir" => {
            require_single_path(&args)?;
            Ok((None, Some(Observation::ListDir(args[0].to_string()))))
        }
        "stat_path" => {
            require_single_path(&args)?;
            Ok((None, Some(Observation::StatPath(args[0].to_string()))))
        }
        "stat_blob" => {
            require_single_path(&args)?;
            Ok((None, Some(Observation::StatBlob(args[0].to_string()))))
        }
        other => Err(invalid(&format!("unknown verb `{other}`"))),
    }
}

fn require_single_path(args: &[&str]) -> io::Result<()> {
    if args.len() != 1 {
        return Err(invalid("operation needs exactly one path"));
    }
    Ok(())
}

fn require_two_paths(args: &[&str]) -> io::Result<()> {
    if args.len() != 2 {
        return Err(invalid("operation needs exactly two paths"));
    }
    Ok(())
}

fn require_path_and_content(
    rest: &str,
    args: &[&str],
) -> io::Result<(String, Vec<u8>)> {
    if args.is_empty() {
        return Err(invalid("operation is missing a path"));
    }
    let content = tail_after(rest, 1)?;
    Ok((args[0].to_string(), content))
}

fn tail_after(rest: &str, skip_tokens: usize) -> io::Result<Vec<u8>> {
    let mut tokens = rest.split_whitespace();
    for _ in 0..skip_tokens {
        if tokens.next().is_none() {
            return Err(invalid("operation has too few fields"));
        }
    }
    let remainder = tokens.collect::<Vec<&str>>().join(" ");
    unescape(&remainder)
}

fn unescape(value: &str) -> io::Result<Vec<u8>> {
    let mut out = Vec::new();
    let mut chars = value.chars();
    while let Some(c) = chars.next() {
        if c == '\\' {
            match chars.next() {
                Some('n') => out.push(b'\n'),
                Some('t') => out.push(b'\t'),
                Some('\\') => out.push(b'\\'),
                _ => return Err(invalid("invalid escape in manifest content")),
            }
        } else {
            let mut buf = [0u8; 4];
            let encoded = c.encode_utf8(&mut buf);
            out.extend_from_slice(encoded.as_bytes());
        }
    }
    Ok(out)
}

fn shell_marker(raw: &str) -> Option<&'static str> {
    let lowered = raw.to_ascii_lowercase();
    const MARKERS: &[&str] = &["`", "$(", "bash", "powershell", "sh -c", "cmd /c"];
    for marker in MARKERS {
        if lowered.contains(marker) {
            return Some(marker);
        }
    }
    None
}

fn invalid(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidData, message)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::engine::Engine;
    use std::fs;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp() -> (PathBuf, PathBuf) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-feature-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        let name = dir.file_name().unwrap().to_string_lossy().to_string();
        let state = dir.with_file_name(format!("{name}.reassay"));
        fs::create_dir_all(&dir).unwrap();
        (dir, state)
    }

    #[test]
    fn extraction_rejects_non_whitelisted_provider() {
        let (dir, state) = temp();
        let mut engine = Engine::open(&dir).unwrap();
        engine
            .workspace()
            .write_bytes("m.txt", b"feature node demo\nwrite a.txt hello\n")
            .unwrap();
        assert!(run(&mut engine, "m.txt").is_err());
        assert_eq!(engine.denial_count().unwrap(), 1);
        assert!(!engine.workspace().exists_file("m.txt").unwrap());
        fs::remove_dir_all(&dir).unwrap();
        fs::remove_dir_all(&state).unwrap();
    }

    #[test]
    fn extraction_rejects_shell_marker() {
        let (dir, state) = temp();
        let mut engine = Engine::open(&dir).unwrap();
        engine
            .workspace()
            .write_bytes("m.txt", b"feature rust demo\nwrite a.txt `echo hi`\n")
            .unwrap();
        assert!(run(&mut engine, "m.txt").is_err());
        assert_eq!(engine.denial_count().unwrap(), 1);
        assert!(!engine.workspace().exists_file("m.txt").unwrap());
        fs::remove_dir_all(&dir).unwrap();
        fs::remove_dir_all(&state).unwrap();
    }

    #[test]
    fn extraction_rejects_unknown_verb() {
        let (dir, state) = temp();
        let mut engine = Engine::open(&dir).unwrap();
        engine
            .workspace()
            .write_bytes("m.txt", b"feature rust demo\nexec a.txt hi\n")
            .unwrap();
        assert!(run(&mut engine, "m.txt").is_err());
        assert_eq!(engine.denial_count().unwrap(), 1);
        assert!(!engine.workspace().exists_file("m.txt").unwrap());
        fs::remove_dir_all(&dir).unwrap();
        fs::remove_dir_all(&state).unwrap();
    }

    #[test]
    fn feature_applies_all_twelve_verbs() {
        let (dir, state) = temp();
        let mut engine = Engine::open(&dir).unwrap();
        let manifest = "\
feature rust demo
write src/main.rs line1\\nline2\\n
append src/main.rs line3\\n
edit src/main.rs 2 2 line2b\\n
insert src/main.rs 0 head\\n
read src/main.rs
list_dir src
stat_path src/main.rs
stat_blob src/main.rs
copy_path src/main.rs src/copy.rs
move_path src/copy.rs src/moved.rs
delete_path src/moved.rs
restore_path src/moved.rs
";
        engine.workspace().write_bytes("m.txt", manifest.as_bytes()).unwrap();
        let last = run(&mut engine, "m.txt").unwrap();
        assert!(last >= 13);
        assert_eq!(
            engine.workspace().read("src/moved.rs").unwrap(),
            "head\nline1\nline2b\nline3\n"
        );
        assert!(engine.workspace().exists_file("src/main.rs").unwrap());
        assert!(!engine.workspace().exists_file("m.txt").unwrap());
        let report = engine.verify().unwrap();
        assert!(report.matched);
        assert_eq!(report.instructions, 8);
        assert_eq!(report.external_events, 5);
        assert_eq!(report.denials, 0);
        fs::remove_dir_all(&dir).unwrap();
        fs::remove_dir_all(&state).unwrap();
    }

    #[test]
    fn failed_extraction_leaves_no_world_change() {
        let (dir, state) = temp();
        let mut engine = Engine::open(&dir).unwrap();
        engine
            .workspace()
            .write_bytes("m.txt", b"feature rust demo\nwrite a.txt `bad`\n")
            .unwrap();
        assert!(run(&mut engine, "m.txt").is_err());
        assert!(!engine.workspace().exists_file("a.txt").unwrap());
        assert!(!engine.workspace().exists_file("m.txt").unwrap());
        let report = engine.verify().unwrap();
        assert!(report.matched);
        assert_eq!(report.denials, 1);
        assert_eq!(report.instructions, 0);
        fs::remove_dir_all(&dir).unwrap();
        fs::remove_dir_all(&state).unwrap();
    }
}
