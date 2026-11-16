use crate::capability::{self, Caps, PermissionId};
use crate::context::{self, Compiled, DialogueChoice};
use crate::engine::Engine;
use crate::machine;
use crate::message::{self, Block, Role};
use crate::monitor::EventKind;
use std::io;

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

/// 从 assistant 文本抽出可执行面：与 MCP 同一套拦截 bash；`session create` 为白名单扩展。
/// 散文行忽略；不可识别的「像命令」行交给 `machine::parse` 拒绝。
pub fn extract_script(assistant: &str) -> String {
    let mut out = Vec::new();
    for raw in assistant.lines() {
        let line = raw.trim();
        if line.is_empty() {
            continue;
        }
        if is_executable_line(line) {
            out.push(line);
        }
    }
    out.join("\n")
}

fn is_executable_line(line: &str) -> bool {
    if line.starts_with("echo ") {
        return line.contains(" > ") || line.contains(" >> ") || has_trailing_redirect(line);
    }
    if line.starts_with("session create ") {
        return true;
    }
    let verb = line.split_whitespace().next().unwrap_or("");
    if matches!(verb, "else" | "fi" | "endif") {
        return true;
    }
    if verb == "if" {
        // 仅 bash 条件；忽略 Rust 源码行 `if foo {`（多行 echo 撕裂时常见）
        return line.starts_with("if [")
            || line.starts_with("if test ")
            || line.starts_with("if exists ")
            || line.starts_with("if not exists ");
    }
    // 表面动词的唯一来源在 machine；这里不再手写清单（避免与 parse_action 漂移）。
    machine::is_surface_verb(verb)
}

fn has_trailing_redirect(line: &str) -> bool {
    // echo ...>file  /  echo ...>>file （无空格）
    if let Some(idx) = line.rfind(">>") {
        let path = line[idx + 2..].trim();
        return !path.is_empty() && !path.contains(char::is_whitespace);
    }
    if let Some(idx) = line.rfind('>') {
        let path = line[idx + 1..].trim();
        return !path.is_empty() && !path.contains(char::is_whitespace);
    }
    false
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

/// Context 建完后过 `allow_model_call`；工具面＝MCP bash；`api_user_id` 另线。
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

    let executed = apply_assistant(engine, caps, dialogue, permission_id, assistant)?;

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

fn apply_assistant(
    engine: &mut Engine,
    caps: &Caps,
    dialogue: &str,
    permission_id: &PermissionId,
    assistant: &str,
) -> io::Result<Vec<String>> {
    let mut executed = Vec::new();
    let mut bash_buf: Vec<String> = Vec::new();

    let flush_bash = |engine: &mut Engine,
                      caps: &Caps,
                      buf: &mut Vec<String>,
                      executed: &mut Vec<String>|
     -> io::Result<()> {
        if buf.is_empty() {
            return Ok(());
        }
        let script = buf.join("\n");
        buf.clear();
        let steps = machine::parse(&script)?;
        let plan_id = crate::plan::plan_id(&script);
        // F09：把对话里的 permission_id 带进 path×op 门（默认 root 不收紧）。
        let run_caps = caps.clone().with_permission_id(permission_id.clone());
        let (report, _calls) = machine::run_planned(engine, &run_caps, &steps, &plan_id)?;
        executed.extend(report.log);
        if !report.ok {
            return Err(io::Error::new(
                io::ErrorKind::Other,
                format!(
                    "bash sm stopped at {:?}: last={}",
                    report.stopped_at,
                    executed.last().cloned().unwrap_or_default()
                ),
            ));
        }
        Ok(())
    };

    for raw in assistant.lines() {
        let line = raw.trim();
        if line.is_empty() || !is_executable_line(line) {
            continue;
        }
        if let Some(child) = parse_session_create(line)? {
            flush_bash(engine, caps, &mut bash_buf, &mut executed)?;
            strip_trailing_users(engine, dialogue)?;
            let meta = format!("session\nparent={dialogue}\n{}\n", permission_id.wire());
            let block = message::append_block(engine, &child, Role::System, &meta)?;
            executed.push(format!("session_create:{}:{}", child, block.seq));
            continue;
        }
        bash_buf.push(line.to_string());
    }
    flush_bash(engine, caps, &mut bash_buf, &mut executed)?;
    Ok(executed)
}

fn parse_session_create(line: &str) -> io::Result<Option<String>> {
    let Some(rest) = line.strip_prefix("session create ") else {
        return Ok(None);
    };
    let child = rest.trim();
    if child.is_empty() || child.contains(char::is_whitespace) {
        return Err(invalid("session create needs one child id"));
    }
    message::validate_dialogue(child)?;
    Ok(Some(child.to_string()))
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
    use crate::instruction::{KindSet, StoredEvent};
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
            Engine::with_kinds(workspace, KindSet::standard(), monitor, state),
        )
    }

    #[test]
    fn green_dual_sync_bash_echo_and_blocks() {
        let (dir, state, mut engine) = temp_engine();
        let result = complete(
            &mut engine,
            "main",
            "please write",
            "sure\necho hello > out.txt\nok\n",
            10_000,
        )
        .unwrap();
        assert_eq!(result.choice, DialogueChoice::Reuse);
        assert_eq!(engine.workspace().read("out.txt").unwrap(), "hello\n");
        assert!(result
            .executed
            .iter()
            .any(|e| e.starts_with("write\tout.txt\t")));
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
            "session create kid\n",
            10_000,
        )
        .unwrap();
        let parent = message::list_blocks(&engine, "main").unwrap();
        assert!(parent
            .iter()
            .all(|block| block.role != Role::User || block.body == "branch now"));
        assert!(!parent.iter().any(|block| block.body == "dangling1"));
        let child = message::list_blocks(&engine, "kid").unwrap();
        assert_eq!(child[0].role, Role::System);
        assert!(child[0].body.contains("parent=main"));
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn red_unknown_bash_verb_rejected() {
        let script = extract_script("wget http://x\n");
        assert!(script.is_empty() || machine::parse(&script).is_err());
        let (dir, state, mut engine) = temp_engine();
        // 看起来像命令但非白名单动词：extract 会忽略 wget；显式喂 machine 得到
        // 一个「运行期停步」而不是解析期否决整份脚本。
        let steps = machine::parse("wget http://x").unwrap();
        assert!(matches!(steps[0], crate::machine::Step::Unsupported { .. }));
        let err = complete(&mut engine, "main", "x", "rm\n", 10_000);
        assert!(err.is_err());
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    /// 可执行行判定复用 `machine::is_surface_verb`：FS 面 + SQL 子语法 + 登记过的工具。
    #[test]
    fn green_executable_lines_cover_implemented_surface() {
        for line in [
            "sed -i s/a/b/ a.txt",
            "mkdir d",
            "pwd",
            "python a.py",
            "node a.js",
            "glob *",
            "logq x",
            "head a.txt",
            "diff a.txt b.txt",
        ] {
            assert!(is_executable_line(line), "dropped surface verb: {line}");
        }
        assert!(!is_executable_line("restore a.txt"));
    }

    #[test]
    fn green_delete_op_and_compile_dialogue() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine_res()?;
        engine.execute(StoredEvent::redirect("gone.txt", b"x".to_vec()))?;
        let result = complete(&mut engine, "main", "rm it", "rm gone.txt\n", 10_000)?;
        assert!(result
            .executed
            .iter()
            .any(|e| e.starts_with("rm\tgone.txt\t")));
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
            Engine::with_kinds(workspace, KindSet::standard(), monitor, state),
        ))
    }
}
