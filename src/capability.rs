use crate::engine::Engine;
use crate::instruction::Command;
use std::io;

/// 第一版能力开放表：仅 `fs`（可逆，经 Engine）。
/// MCP 以 bash 句法交互、拦截自实现；sql/api 不进本 SM，走 External Adapter（ADR-0022）。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Capability {
    Fs,
}

impl Capability {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Fs => "fs",
        }
    }

    pub fn parse(value: &str) -> io::Result<Self> {
        match value {
            "fs" => Ok(Self::Fs),
            "git" => Err(invalid("git capability removed")),
            "sql" | "pgsql" | "postgres" | "api" => Err(invalid(
                "sql/api are not SM capabilities; use External Adapter dialects later",
            )),
            _ => Err(invalid("unknown capability")),
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Caps {
    open: Vec<Capability>,
}

impl Caps {
    pub fn default_open() -> Self {
        Self {
            open: vec![Capability::Fs],
        }
    }

    pub fn with(open: Vec<Capability>) -> Self {
        Self { open }
    }

    pub fn allows(&self, cap: Capability) -> bool {
        self.open.contains(&cap)
    }

    pub fn list(&self) -> &[Capability] {
        &self.open
    }
}

pub fn fs_write(engine: &mut Engine, path: &str, content: &str) -> io::Result<u64> {
    engine.execute(Command::write(path, content.as_bytes().to_vec()))
}

pub fn fs_append(engine: &mut Engine, path: &str, content: &str) -> io::Result<u64> {
    engine.execute(Command::append(path, content.as_bytes().to_vec()))
}

pub fn fs_edit(
    engine: &mut Engine,
    path: &str,
    from: u64,
    to: u64,
    content: &str,
) -> io::Result<u64> {
    engine.execute(Command::edit(path, from, to, content.as_bytes().to_vec()))
}

pub fn fs_insert(
    engine: &mut Engine,
    path: &str,
    after: u64,
    content: &str,
) -> io::Result<u64> {
    engine.execute(Command::insert(path, after, content.as_bytes().to_vec()))
}

pub fn fs_delete(engine: &mut Engine, path: &str) -> io::Result<u64> {
    engine.execute(Command::delete(path))
}

pub fn fs_restore(engine: &mut Engine, path: &str) -> io::Result<u64> {
    engine.execute(Command::restore_path(path))
}

pub fn fs_copy(engine: &mut Engine, src: &str, dst: &str) -> io::Result<u64> {
    engine.execute(Command::copy_path(src, dst))
}

pub fn fs_move(engine: &mut Engine, src: &str, dst: &str) -> io::Result<u64> {
    engine.execute(Command::move_path(src, dst))
}

pub fn fs_read(engine: &Engine, path: &str) -> io::Result<String> {
    engine.workspace().read(path)
}

pub fn fs_exists(engine: &Engine, path: &str) -> io::Result<bool> {
    engine.workspace().exists_file(path)
}

pub fn fs_list(engine: &Engine) -> io::Result<Vec<String>> {
    engine.workspace().list()
}

fn invalid(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn default_only_opens_fs() {
        let caps = Caps::default_open();
        assert!(caps.allows(Capability::Fs));
    }

    #[test]
    fn rejects_git_and_fake_sql_api_caps() {
        assert!(Capability::parse("git").is_err());
        assert!(Capability::parse("sql").is_err());
        assert!(Capability::parse("api").is_err());
        assert!(Capability::parse("fs").is_ok());
    }
}
