//! Minimal agent: one dialogue, append-only, tool output fed back, todo kept in context.
//!
//! The loop is deliberately small. A round is: build the context from the dialogue blocks (the
//! session picker already chooses the form with the largest frozen prefix), call the model, let the
//! kernel compile and execute whatever commands the answer contains, then hand the list of executed
//! commands back as the next user turn. It stops when an answer contains no executable command, or
//! when the round cap is reached.
//!
//! Two things are *not* here on purpose: no tool schema in the request (the kernel's command surface
//! is the tool schema), and no hidden state: every turn is a block under `ctx/<dialogue>/`.

use crate::client::Completer;
use crate::server::{self, RoundRequest, ServerRound};
use reassay::engine::Engine;
use reassay::message::{self, Role};
use std::io;

/// A single agent run. `round` carries the parts that do not change between turns.
#[derive(Debug, Clone)]
pub struct AgentRequest {
    pub round: RoundRequest,
    pub prompt: String,
    /// 1..=32; the loop never runs away.
    pub max_rounds: u32,
}

impl AgentRequest {
    pub fn new(round: RoundRequest, prompt: impl Into<String>) -> Self {
        Self {
            round,
            prompt: prompt.into(),
            max_rounds: 8,
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Stop {
    /// The model answered without producing a command.
    Settled,
    /// The round cap was hit with commands still coming.
    MaxRounds,
}

#[derive(Debug, Clone)]
pub struct AgentOutcome {
    pub rounds: Vec<ServerRound>,
    /// The todo lines the model wrote this run, in order.
    pub todo: Vec<String>,
    pub stop: Stop,
}

pub fn run_agent(
    engine: &mut Engine,
    completer: &dyn Completer,
    req: &AgentRequest,
) -> io::Result<AgentOutcome> {
    if req.max_rounds == 0 || req.max_rounds > 32 {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "max_rounds must be 1..=32",
        ));
    }
    message::validate_dialogue(&req.round.dialogue)?;

    let mut rounds = Vec::new();
    let mut todo = Vec::new();
    let mut stop = Stop::MaxRounds;
    let mut user = req.prompt.clone();

    for _ in 0..req.max_rounds {
        let mut round_req = req.round.clone();
        round_req.user = user.clone();
        let outcome = server::run_round(engine, completer, &round_req)?;

        let written = extract_todo(&outcome.assistant);
        if !written.is_empty() {
            let body = written.join("\n");
            message::append_block(engine, &req.round.dialogue, Role::Tool, &body)?;
            todo.extend(written);
        }

        let executed = outcome.round.executed.clone();
        rounds.push(outcome);
        if executed.is_empty() {
            stop = Stop::Settled;
            break;
        }
        user = tool_output(&executed);
    }

    Ok(AgentOutcome { rounds, todo, stop })
}

/// `todo:` lines in an answer are the agent's plan; they are appended as a Tool block so the next
/// round's context contains them (append-only, never rewritten in place).
fn extract_todo(assistant: &str) -> Vec<String> {
    assistant
        .lines()
        .map(str::trim)
        .filter_map(|line| {
            let lower = line.to_lowercase();
            if lower.starts_with("todo:") {
                let item = line[5..].trim();
                (!item.is_empty()).then(|| item.to_string())
            } else {
                None
            }
        })
        .collect()
}

/// The next user turn is the result of the previous one: what ran, in order. It names commands, not
/// their stdout, because the model can read any path it needs through the same surface.
fn tool_output(executed: &[String]) -> String {
    let mut out = String::from("[tool output]\n");
    for command in executed {
        out.push_str("executed: ");
        out.push_str(command);
        out.push('\n');
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::client::Completer;
    use crate::pricing::ModelRate;
    use reassay::capability::{Caps, PermissionId};
    use reassay::message::Block;
    use std::cell::RefCell;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    struct Scripted {
        answers: RefCell<Vec<String>>,
        seen: RefCell<Vec<usize>>,
    }

    impl Scripted {
        fn new(answers: &[&str]) -> Self {
            Self {
                answers: RefCell::new(answers.iter().map(|s| s.to_string()).collect()),
                seen: RefCell::new(Vec::new()),
            }
        }
    }

    impl Completer for Scripted {
        fn complete(
            &self,
            _rate: &ModelRate,
            blocks: &[Block],
            _user: &str,
            _api_user_id: Option<&str>,
        ) -> io::Result<String> {
            self.seen.borrow_mut().push(blocks.len());
            let mut answers = self.answers.borrow_mut();
            if answers.is_empty() {
                return Ok("done.".into());
            }
            Ok(answers.remove(0))
        }
    }

    fn temp_engine() -> io::Result<(PathBuf, PathBuf, Engine)> {
        let nanos = std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!("reassay-agent-{nanos}-{seq}"));
        std::fs::create_dir_all(&dir)?;
        let state = dir.with_file_name(format!(
            "{}-state",
            dir.file_name().unwrap_or_default().to_string_lossy()
        ));
        let engine = Engine::open_as(&dir, reassay::user::UserId::kernel())?;
        Ok((dir, state, engine))
    }

    fn request(dialogue: &str) -> AgentRequest {
        let mut round = RoundRequest::new(dialogue, String::new(), 5_000_000);
        round.caps = Caps::complete_open();
        round.permission_id = PermissionId::new("local").unwrap();
        round.model = crate::server::ModelSelect::Id(crate::pricing::catalog()[0].id.to_string());
        AgentRequest::new(round, "make the file")
    }

    #[test]
    fn green_command_runs_and_settles_on_the_next_turn() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let scripted = Scripted::new(&["todo: write a.txt\necho hi > a.txt\n", "done."]);
        let outcome = run_agent(&mut engine, &scripted, &request("main"))?;
        assert_eq!(outcome.stop, Stop::Settled);
        assert_eq!(outcome.rounds.len(), 2);
        assert_eq!(outcome.todo, vec!["write a.txt".to_string()]);
        assert_eq!(engine.workspace().read("a.txt")?, "hi\n");
        // The tool output is the next user turn, so the second request saw more blocks.
        let seen = scripted.seen.borrow();
        assert!(seen[1] > seen[0], "context must grow: {seen:?}");
        std::fs::remove_dir_all(&dir).ok();
        std::fs::remove_dir_all(&state).ok();
        Ok(())
    }

    #[test]
    fn red_cap_stops_a_model_that_never_settles() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let scripted = Scripted::new(&["echo a > a.txt\n", "echo b > b.txt\n", "echo c > c.txt\n"]);
        let mut req = request("cap");
        req.max_rounds = 2;
        let outcome = run_agent(&mut engine, &scripted, &req)?;
        assert_eq!(outcome.stop, Stop::MaxRounds);
        assert_eq!(outcome.rounds.len(), 2);
        std::fs::remove_dir_all(&dir).ok();
        std::fs::remove_dir_all(&state).ok();
        Ok(())
    }

    #[test]
    fn red_zero_rounds_is_refused() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let mut req = request("zero");
        req.max_rounds = 0;
        let err = run_agent(&mut engine, &Scripted::new(&[]), &req).expect_err("must refuse");
        assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
        std::fs::remove_dir_all(&dir).ok();
        std::fs::remove_dir_all(&state).ok();
        Ok(())
    }
}
