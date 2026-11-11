use crate::capability::{self, Caps, PermissionId};
use crate::context::{self, Compiled, DialogueChoice};
use crate::engine::Engine;
use crate::instruction::Command;
use crate::message::{self, Block, Role};
use crate::monitor::EventKind;
use std::io;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ParsedOp {
    Write { path: String, content: String },
    Delete { path: String },
    SessionCreate { child: String },
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RoundResult {
    pub choice: DialogueChoice,
    pub executed: Vec<String>,
    pub user_seq: u64,
    pub assistant_seq: u64,
    pub context_price: u64,
    /// 权限 id（走消息/事件）；与 API `user_id` 无关。
    pub permission_id: PermissionId,
}

pub fn parse_ops(assistant: &str) -> io::Result<Vec<ParsedOp>> {
    let mut ops = Vec::new();
    for raw in assistant.lines() {
        let line = raw.trim();
        if line.is_empty() {
            continue;
        }
        let Some(rest) = line.strip_prefix("/reassay ") else {
            continue;
        };
        let mut parts = rest.splitn(2, char::is_whitespace);
        let verb = parts.next().unwrap_or("");
        let arg = parts.next().unwrap_or("").trim();
        match verb {
            "write" => {
                let mut fields = arg.splitn(2, char::is_whitespace);
                let path = fields
                    .next()
                    .unwrap_or("")
                    .trim()
                    .to_string();
                let content = fields.next().unwrap_or("").to_string();
                if path.is_empty() {
                    return Err(invalid("write needs path"));
                }
                ops.push(ParsedOp::Write { path, content });
            }
            "delete" => {
                if arg.is_empty() || arg.contains(char::is_whitespace) {
                    return Err(invalid("delete needs one path"));
                }
                ops.push(ParsedOp::Delete {
                    path: arg.to_string(),
                });
            }
            "session" => {
                let mut fields = arg.splitn(2, char::is_whitespace);
                let action = fields.next().unwrap_or("");
                let child = fields.next().unwrap_or("").trim();
                if action != "create" || child.is_empty() {
                    return Err(invalid("session create needs child id"));
                }
                message::validate_dialogue(child)?;
                ops.push(ParsedOp::SessionCreate {
                    child: child.to_string(),
                });
            }
            _ => return Err(invalid("unknown /reassay verb")),
        }
    }
    Ok(ops)
}

pub fn complete(
    engine: &mut Engine,
    dialogue: &str,
    user: &str,
    assistant: &str,
    budget: u64,
) -> io::Result<RoundResult> {
    complete_with(
        engine,
        dialogue,
        user,
        assistant,
        budget,
        &Caps::complete_open(),
        &PermissionId::new("local")?,
        None,
    )
}

/// Context 建完后过 `allow_model_call`；`permission_id` 写入消息侧；`api_user_id` 另线且不得相等。
pub fn complete_with(
    engine: &mut Engine,
    dialogue: &str,
    user: &str,
    assistant: &str,
    budget: u64,
    caps: &Caps,
    permission_id: &PermissionId,
    api_user_id: Option<&str>,
) -> io::Result<RoundResult> {
    message::validate_dialogue(dialogue)?;
    let existing = message::list_blocks(engine, dialogue)?;
    let compiled = context::compile(&existing, budget, user);
    capability::allow_model_call(caps)?;
    capability::api_user_id_decoupled(permission_id, api_user_id)?;
    let target_dialogue = match compiled.choice {
        DialogueChoice::Reuse => dialogue.to_string(),
        DialogueChoice::Fresh => format!("{dialogue}_fresh"),
    };
    if compiled.choice == DialogueChoice::Fresh {
        message::validate_dialogue(&target_dialogue)?;
    }

    engine.event(
        EventKind::Outbound,
        "model/complete",
        &format!(
            "dialogue={dialogue}\tuser_bytes={}\t{}",
            user.len(),
            permission_id.wire()
        ),
    )?;
    engine.event(
        EventKind::External,
        "model/complete",
        &format!(
            "assistant_bytes={}\t{}",
            assistant.len(),
            permission_id.wire()
        ),
    )?;

    let mut executed = Vec::new();
    for op in parse_ops(assistant)? {
        match op {
            ParsedOp::Write { path, content } => {
                let seq = engine.execute(Command::write(path.clone(), content.into_bytes()))?;
                executed.push(format!("write:{path}:{seq}"));
            }
            ParsedOp::Delete { path } => {
                let seq = engine.execute(Command::delete(path.clone()))?;
                executed.push(format!("delete:{path}:{seq}"));
            }
            ParsedOp::SessionCreate { child } => {
                strip_trailing_users(engine, dialogue)?;
                let meta = format!(
                    "session\nparent={dialogue}\n{}\n",
                    permission_id.wire()
                );
                let block = message::append_block(engine, &child, Role::System, &meta)?;
                executed.push(format!("session_create:{}:{}", child, block.seq));
            }
        }
    }

    let user_block = message::append_block(engine, &target_dialogue, Role::User, user)?;
    let assistant_block =
        message::append_block(engine, &target_dialogue, Role::Assistant, assistant)?;

    Ok(RoundResult {
        choice: compiled.choice,
        executed,
        user_seq: user_block.seq,
        assistant_seq: assistant_block.seq,
        context_price: compiled.total_price,
        permission_id: permission_id.clone(),
    })
}

pub fn compile_dialogue(
    engine: &Engine,
    dialogue: &str,
    budget: u64,
    new_user: &str,
) -> io::Result<(Compiled, String)> {
    let existing = message::list_blocks(engine, dialogue)?;
    let compiled = context::compile(&existing, budget, new_user);
    let rendered = context::render_strategy(&compiled.strategy, Some(new_user));
    Ok((compiled, rendered))
}

fn strip_trailing_users(engine: &mut Engine, dialogue: &str) -> io::Result<()> {
    let mut blocks = message::list_blocks(engine, dialogue)?;
    let mut to_delete: Vec<Block> = Vec::new();
    while let Some(last) = blocks.last() {
        if last.role != Role::User {
            break;
        }
        to_delete.push(blocks.pop().unwrap());
    }
    for block in to_delete.iter().rev() {
        message::delete_block(engine, block)?;
    }
    Ok(())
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
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> (PathBuf, PathBuf, Engine) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-complete-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        let state = dir.with_file_name(format!(
            "{}-state",
            dir.file_name().unwrap().to_string_lossy()
        ));
        fs::create_dir_all(&dir).unwrap();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let monitor = Monitor::open(&state).unwrap();
        (
            dir,
            state.clone(),
            Engine::with_registry(workspace, Registry::standard(), monitor, state),
        )
    }

    #[test]
    fn green_dual_sync_write_and_blocks() {
        let (dir, state, mut engine) = temp_engine();
        let result = complete(
            &mut engine,
            "main",
            "please write",
            "/reassay write out.txt hello\nok",
            10_000,
        )
        .unwrap();
        assert_eq!(result.choice, DialogueChoice::Reuse);
        assert_eq!(engine.workspace().read("out.txt").unwrap(), "hello");
        let blocks = message::list_blocks(&engine, "main").unwrap();
        assert_eq!(blocks.len(), 2);
        assert_eq!(blocks[0].role, Role::User);
        assert_eq!(blocks[1].role, Role::Assistant);
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn green_session_create_strips_trailing_users() {
        let (dir, state, mut engine) = temp_engine();
        message::append_block(&mut engine, "main", Role::Assistant, "prev").unwrap();
        message::append_block(&mut engine, "main", Role::User, "dangling1").unwrap();
        message::append_block(&mut engine, "main", Role::User, "dangling2").unwrap();
        complete(
            &mut engine,
            "main",
            "branch now",
            "/reassay session create kid\n",
            10_000,
        )
        .unwrap();
        let parent = message::list_blocks(&engine, "main").unwrap();
        assert!(parent.iter().all(|block| block.role != Role::User
            || block.body == "branch now"));
        assert!(!parent.iter().any(|block| block.body == "dangling1"));
        let child = message::list_blocks(&engine, "kid").unwrap();
        assert_eq!(child[0].role, Role::System);
        assert!(child[0].body.contains("parent=main"));
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn red_unknown_reassay_verb() {
        assert!(parse_ops("/reassay explode x").is_err());
    }

    #[test]
    fn green_delete_op_and_compile_dialogue() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine_res()?;
        engine.execute(Command::write("gone.txt", b"x".to_vec()))?;
        let result = complete(
            &mut engine,
            "main",
            "rm it",
            "/reassay delete gone.txt\n",
            10_000,
        )?;
        assert!(result.executed.iter().any(|e| e.starts_with("delete:gone.txt:")));
        assert!(!engine.workspace().exists_file("gone.txt")?);
        let (compiled, rendered) = compile_dialogue(&engine, "main", 10_000, "next")?;
        assert_eq!(compiled.choice, DialogueChoice::Reuse);
        assert!(rendered.contains("user\tnext\n"));
        fs::remove_dir_all(dir)?;
        fs::remove_dir_all(state)?;
        Ok(())
    }

    #[test]
    fn green_fresh_when_budget_tiny() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine_res()?;
        message::append_block(&mut engine, "main", Role::User, &"x".repeat(200))?;
        message::append_block(&mut engine, "main", Role::Assistant, &"y".repeat(200))?;
        let result = complete(&mut engine, "main", "z", "plain", 30)?;
        assert_eq!(result.choice, DialogueChoice::Fresh);
        assert!(message::list_blocks(&engine, "main_fresh")?.len() >= 2);
        fs::remove_dir_all(dir)?;
        fs::remove_dir_all(state)?;
        Ok(())
    }

    fn temp_engine_res() -> io::Result<(PathBuf, PathBuf, Engine)> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-complete-{}-{}-{}",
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
        Ok((
            dir,
            state.clone(),
            Engine::with_registry(workspace, Registry::standard(), monitor, state),
        ))
    }
}
