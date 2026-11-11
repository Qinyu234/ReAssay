use crate::engine::Engine;
use crate::instruction::Command;
use std::io;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct StepResult {
    pub index: usize,
    pub action: String,
    pub seq: Option<u64>,
    pub detail: String,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RunResult {
    pub ok: bool,
    pub stopped_at: Option<usize>,
    pub steps: Vec<StepResult>,
}

pub fn run(engine: &mut Engine, script: &str) -> io::Result<RunResult> {
    let mut steps = Vec::new();
    for (index, raw) in script.lines().enumerate() {
        let line = raw.trim();
        if line.is_empty() || line.starts_with('#') {
            continue;
        }
        match execute_line(engine, line) {
            Ok((action, seq, detail)) => steps.push(StepResult {
                index,
                action,
                seq,
                detail,
            }),
            Err(error) => {
                steps.push(StepResult {
                    index,
                    action: "error".to_string(),
                    seq: None,
                    detail: error.to_string(),
                });
                return Ok(RunResult {
                    ok: false,
                    stopped_at: Some(index),
                    steps,
                });
            }
        }
    }
    Ok(RunResult {
        ok: true,
        stopped_at: None,
        steps,
    })
}

fn execute_line(engine: &mut Engine, line: &str) -> io::Result<(String, Option<u64>, String)> {
    let mut parts = line.splitn(2, char::is_whitespace);
    let verb = parts
        .next()
        .ok_or_else(|| invalid("empty agent line"))?;
    let rest = parts.next().unwrap_or("").trim();
    match verb {
        "read" => {
            let path = require_path(rest, "read")?;
            let content = engine.workspace().read(path)?;
            Ok(("read".to_string(), None, content))
        }
        "write" => {
            let (path, content) = split_path_content(rest, "write")?;
            let seq = engine.execute(Command::write(path, content.as_bytes().to_vec()))?;
            Ok(("write".to_string(), Some(seq), path.to_string()))
        }
        "delete" => {
            let path = require_path(rest, "delete")?;
            let seq = engine.execute(Command::delete(path))?;
            Ok(("delete".to_string(), Some(seq), path.to_string()))
        }
        _ => Err(invalid("unknown agent verb")),
    }
}

fn require_path<'a>(rest: &'a str, verb: &str) -> io::Result<&'a str> {
    let path = rest.trim();
    if path.is_empty() || path.contains(char::is_whitespace) {
        return Err(invalid(&format!("{verb} needs a single path")));
    }
    Ok(path)
}

fn split_path_content<'a>(rest: &'a str, verb: &str) -> io::Result<(&'a str, &'a str)> {
    let mut parts = rest.splitn(2, char::is_whitespace);
    let path = parts
        .next()
        .map(str::trim)
        .filter(|value| !value.is_empty())
        .ok_or_else(|| invalid(&format!("{verb} needs path and content")))?;
    let content = parts.next().unwrap_or("");
    Ok((path, content))
}

fn invalid(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::fs_workspace::FsWorkspace;
    use crate::instruction::Registry;
    use crate::monitor::Monitor;
    use std::fs;
    use std::path::{Path, PathBuf};
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> io::Result<(PathBuf, PathBuf, Engine)> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-agent-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        let name = dir
            .file_name()
            .ok_or_else(|| invalid("temp dir missing file name"))?
            .to_string_lossy();
        let state = dir.with_file_name(format!("{name}-state"));
        fs::create_dir_all(&dir)?;
        let workspace = FsWorkspace::open(&dir)?;
        let monitor = Monitor::open(&state)?;
        let engine = Engine::with_registry(
            workspace,
            Registry::standard(),
            monitor,
            state.clone(),
        );
        Ok((dir, state, engine))
    }

    fn path_str(path: &Path) -> io::Result<&str> {
        path.to_str()
            .ok_or_else(|| invalid("path is not valid utf-8"))
    }

    #[test]
    fn green_write_read_script() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let result = run(&mut engine, "write a.txt hello\nread a.txt\n")?;
        assert!(result.ok);
        assert_eq!(result.steps.len(), 2);
        assert_eq!(result.steps[1].detail, "hello");
        assert!(engine.verify()?.matched);
        fs::remove_dir_all(dir)?;
        fs::remove_dir_all(state)?;
        Ok(())
    }

    #[test]
    fn red_unknown_verb_stops() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let result = run(&mut engine, "write a.txt x\nexplode a.txt\n")?;
        assert!(!result.ok);
        assert_eq!(result.stopped_at, Some(1));
        assert_eq!(engine.workspace().read("a.txt")?, "x");
        fs::remove_dir_all(dir)?;
        fs::remove_dir_all(state)?;
        Ok(())
    }

    #[test]
    fn red_failed_delete_stops_after_success() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let result = run(&mut engine, "write a.txt x\ndelete missing.txt\n")?;
        assert!(!result.ok);
        assert_eq!(result.stopped_at, Some(1));
        assert!(result.steps[0].seq.is_some());
        fs::remove_dir_all(dir)?;
        fs::remove_dir_all(state)?;
        Ok(())
    }

    /// ADR-0017 AB0：就地写 vs 写新删旧——只指认首差，不选优；可 checkpoint→扰动→restore。
    #[test]
    fn ab0_inplace_vs_write_new_delete_old() -> io::Result<()> {
        use crate::checkpoint::{restore, save};
        use crate::trial::{first_difference, snapshot};

        let (left_dir, left_state, mut left) = temp_engine()?;
        let (right_dir, right_state, mut right) = temp_engine()?;

        run(&mut left, "write note.txt v1\n")?;
        run(&mut right, "write note.txt v1\n")?;
        assert!(first_difference(
            &snapshot(path_str(&left_dir)?)?,
            &snapshot(path_str(&right_dir)?)?,
        )
        .is_none());

        let left_run = run(&mut left, "write note.txt v2\n")?;
        let right_run = run(&mut right, "write note.new v2\ndelete note.txt\n")?;
        assert!(left_run.ok && right_run.ok);

        let diff = first_difference(
            &snapshot(path_str(&left_dir)?)?,
            &snapshot(path_str(&right_dir)?)?,
        )
        .ok_or_else(|| invalid("AB0 arms must differ"))?;
        assert!(
            diff.path == "note.txt" || diff.path == "note.new",
            "unexpected first_difference={}",
            diff.path
        );

        save(&left, "arm-left")?;
        save(&right, "arm-right")?;
        run(&mut left, "write noise.txt x\n")?;
        run(&mut right, "write noise.txt y\n")?;
        restore(&mut left, "arm-left")?;
        restore(&mut right, "arm-right")?;
        assert!(!left.workspace().exists_file("noise.txt")?);
        assert!(!right.workspace().exists_file("noise.txt")?);
        assert_eq!(left.workspace().read("note.txt")?, "v2");
        assert_eq!(right.workspace().read("note.new")?, "v2");
        assert!(!right.workspace().exists_file("note.txt")?);
        assert!(left.verify()?.matched);
        assert!(right.verify()?.matched);

        fs::remove_dir_all(left_dir)?;
        fs::remove_dir_all(left_state)?;
        fs::remove_dir_all(right_dir)?;
        fs::remove_dir_all(right_state)?;
        Ok(())
    }
}
