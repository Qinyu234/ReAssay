use crate::engine::Engine;
use crate::instruction::StoredEvent;
use std::io;

pub const CTX_ROOT: &str = "ctx";

/// Transcript / 厂商 `messages[].role`。不是权限 id。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Role {
    User,
    Assistant,
    System,
    Tool,
}

pub type MessageRole = Role;

impl Role {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::User => "user",
            Self::Assistant => "assistant",
            Self::System => "system",
            Self::Tool => "tool",
        }
    }

    pub fn parse(value: &str) -> io::Result<Self> {
        match value {
            "user" => Ok(Self::User),
            "assistant" => Ok(Self::Assistant),
            "system" => Ok(Self::System),
            "tool" => Ok(Self::Tool),
            _ => Err(invalid("unknown message role")),
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Block {
    pub dialogue: String,
    pub seq: u64,
    pub role: Role,
    pub body: String,
}

impl Block {
    pub fn path(&self) -> String {
        block_path(&self.dialogue, self.seq, self.role)
    }
}

pub fn validate_dialogue(name: &str) -> io::Result<()> {
    if name.is_empty()
        || !name
            .chars()
            .all(|c| c.is_ascii_alphanumeric() || c == '-' || c == '_')
    {
        return Err(invalid("dialogue id must be [A-Za-z0-9_-]+"));
    }
    Ok(())
}

pub fn block_path(dialogue: &str, seq: u64, role: Role) -> String {
    format!("{CTX_ROOT}/{dialogue}/{seq:06}.{}", role.as_str())
}

pub fn list_dialogues(engine: &Engine) -> io::Result<Vec<String>> {
    let prefix = format!("{CTX_ROOT}/");
    let mut names = Vec::new();
    for relative in engine.workspace().list()? {
        if !relative.starts_with(&prefix) {
            continue;
        }
        let rest = &relative[prefix.len()..];
        let Some((dialogue, _)) = rest.split_once('/') else {
            continue;
        };
        if validate_dialogue(dialogue).is_err() {
            continue;
        }
        if !names.iter().any(|n| n == dialogue) {
            names.push(dialogue.to_string());
        }
    }
    names.sort();
    Ok(names)
}

pub fn list_blocks(engine: &Engine, dialogue: &str) -> io::Result<Vec<Block>> {
    validate_dialogue(dialogue)?;
    let prefix = format!("{CTX_ROOT}/{dialogue}/");
    let mut blocks = Vec::new();
    for relative in engine.workspace().list()? {
        if !relative.starts_with(&prefix) {
            continue;
        }
        let name = relative.rsplit('/').next().unwrap_or("");
        let Some((seq_text, role_text)) = name.split_once('.') else {
            continue;
        };
        let Ok(seq) = seq_text.parse::<u64>() else {
            continue;
        };
        let Ok(role) = Role::parse(role_text) else {
            continue;
        };
        let body = engine.workspace().read(&relative)?;
        blocks.push(Block {
            dialogue: dialogue.to_string(),
            seq,
            role,
            body,
        });
    }
    blocks.sort_by_key(|block| block.seq);
    Ok(blocks)
}

pub fn next_seq(blocks: &[Block]) -> u64 {
    blocks.iter().map(|block| block.seq).max().unwrap_or(0) + 1
}

pub fn append_block(
    engine: &mut Engine,
    dialogue: &str,
    role: Role,
    body: &str,
) -> io::Result<Block> {
    validate_dialogue(dialogue)?;
    let blocks = list_blocks(engine, dialogue)?;
    let seq = next_seq(&blocks);
    let block = Block {
        dialogue: dialogue.to_string(),
        seq,
        role,
        body: body.to_string(),
    };
    engine.execute(StoredEvent::redirect(
        block.path(),
        body.as_bytes().to_vec(),
    ))?;
    Ok(block)
}

pub fn delete_block(engine: &mut Engine, block: &Block) -> io::Result<u64> {
    engine.execute(StoredEvent::rm(block.path()))
}

fn invalid(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::fs_workspace::FsWorkspace;
    use crate::instruction::KindSet;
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
            "reassay-msg-{}-{}-{}",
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
    fn green_append_and_list_ordered() {
        let (dir, state, mut engine) = temp_engine();
        append_block(&mut engine, "main", Role::User, "hi").unwrap();
        append_block(&mut engine, "main", Role::Assistant, "yo").unwrap();
        let blocks = list_blocks(&engine, "main").unwrap();
        assert_eq!(blocks.len(), 2);
        assert_eq!(blocks[0].role, Role::User);
        assert_eq!(blocks[1].body, "yo");
        assert_eq!(list_dialogues(&engine).unwrap(), vec!["main".to_string()]);
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }
}
