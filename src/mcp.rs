use crate::capability::Caps;
use crate::engine::Engine;
use crate::machine::{self, RunReport};
use crate::message::{self, Role};
use std::io;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MessageRequest {
    pub dialogue: String,
    pub text: String,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MessageReply {
    pub accepted: bool,
    pub dialogue: String,
    pub user_seq: u64,
    pub hint: String,
}

/// 轻量 message 请求：把用户消息落入 FS 块，返回可续跑提示（不调模型）。
pub fn message(engine: &mut Engine, req: &MessageRequest) -> io::Result<MessageReply> {
    message::validate_dialogue(&req.dialogue)?;
    let block = message::append_block(engine, &req.dialogue, Role::User, &req.text)?;
    Ok(MessageReply {
        accepted: true,
        dialogue: req.dialogue.clone(),
        user_seq: block.seq,
        hint: "run script via mcp-run; model optional".into(),
    })
}

pub fn run_script(engine: &mut Engine, caps: &Caps, script: &str) -> io::Result<RunReport> {
    let steps = machine::parse(script)?;
    let compiled = crate::plan::compile(script)?;
    crate::plan::record_header(engine, &compiled)?;
    let (report, executed) = machine::run_planned(engine, caps, &steps)?;
    for step in &executed {
        crate::plan::record_step(engine, step)?;
    }
    Ok(report)
}

pub fn open_caps_from_list(names: &[&str]) -> io::Result<Caps> {
    let mut open = vec![crate::capability::Capability::Fs];
    for name in names {
        let cap = crate::capability::Capability::parse(name)?;
        if !open.contains(&cap) {
            open.push(cap);
        }
    }
    Ok(Caps::with(open))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::fs_workspace::FsWorkspace;
    use crate::instruction::Registry;
    use crate::monitor::Monitor;
    use std::fs;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn invalid(message: &str) -> io::Error {
        io::Error::new(io::ErrorKind::InvalidInput, message.to_string())
    }

    fn temp_engine() -> io::Result<(PathBuf, PathBuf, Engine)> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-mcp-{}-{}-{}",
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
        let engine = Engine::with_registry(workspace, Registry::standard(), monitor, state.clone());
        Ok((dir, state, engine))
    }

    fn cleanup(dir: &PathBuf, state: &PathBuf) -> io::Result<()> {
        fs::remove_dir_all(dir)?;
        fs::remove_dir_all(state)?;
        Ok(())
    }

    #[test]
    fn green_message_lands_in_fs_blocks() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let reply = message(
            &mut engine,
            &MessageRequest {
                dialogue: "main".into(),
                text: "hello".into(),
            },
        )?;
        assert!(reply.accepted);
        let blocks = message::list_blocks(&engine, "main")?;
        assert_eq!(blocks[0].body, "hello");
        cleanup(&dir, &state)?;
        Ok(())
    }

    #[test]
    fn green_run_script_echo_redirect() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = open_caps_from_list(&["fs"])?;
        let report = run_script(&mut engine, &caps, "echo hi > a.txt\n")?;
        assert!(report.ok);
        assert_eq!(engine.workspace().read("a.txt")?, "hi\n");
        cleanup(&dir, &state)?;
        Ok(())
    }

    #[test]
    fn green_open_caps_from_list_fs_only() -> io::Result<()> {
        let caps = open_caps_from_list(&["fs"])?;
        assert_eq!(caps.list().len(), 1);
        assert!(caps.allows(crate::capability::Capability::Fs));
        Ok(())
    }

    #[test]
    fn red_open_caps_from_list_rejects_git_allows_subset_sql() -> io::Result<()> {
        let git_err = open_caps_from_list(&["git"]).expect_err("git must be rejected");
        assert_eq!(git_err.kind(), io::ErrorKind::InvalidInput);
        let caps = open_caps_from_list(&["sql"])?;
        assert!(caps.allows(crate::capability::Capability::Sql));
        Ok(())
    }

    #[test]
    fn red_message_rejects_bad_dialogue_name() -> io::Result<()> {
        let (_dir, _state, mut engine) = temp_engine()?;
        let err = message(
            &mut engine,
            &MessageRequest {
                dialogue: "bad id".into(),
                text: "x".into(),
            },
        )
        .expect_err("dialogue id must be validated");
        assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
        Ok(())
    }
}
