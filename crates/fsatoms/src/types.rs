/// Node metadata.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct StatInfo {
    pub kind: &'static str,
    pub size: u64,
    pub exec: bool,
    pub mtime_ms: u64,
}

/// One directory entry.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Entry {
    pub name: String,
    pub kind: &'static str,
    pub size: u64,
}

/// One text match.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct TextMatch {
    pub path: String,
    pub line: u32,
    pub text: String,
}

/// A byte window read from one file.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct TextWindow {
    pub start_line: u32,
    pub bytes: Vec<u8>,
}

/// One hunk of a line diff.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Hunk {
    pub old_start: u32,
    pub old_len: u32,
    pub new_start: u32,
    pub new_len: u32,
    pub removed: Vec<String>,
    pub added: Vec<String>,
}
