//! 用户空间扁平投影（ADR-0027）：`user/profile/` + `user/projects/<id>/`。
//! 账户主路径见 `account.rs`：`user/accounts/<id>/{profile,projects}/`。
//! 运行期数据；默认 gitignore。

use std::fs;
use std::io;
use std::path::{Path, PathBuf};

pub const USER_DIR: &str = "user";
pub const PROFILE_DIR: &str = "profile";
pub const PROJECTS_DIR: &str = "projects";
pub const LOG_SQLITE: &str = "log.sqlite";
pub const PROFILE_EXPORT: &str = "persona.json";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct UserRoot {
    root: PathBuf,
}

impl UserRoot {
    pub fn open(root: impl AsRef<Path>) -> io::Result<Self> {
        let root = root.as_ref().to_path_buf();
        fs::create_dir_all(root.join(PROFILE_DIR))?;
        fs::create_dir_all(root.join(PROJECTS_DIR))?;
        Ok(Self { root })
    }

    /// `…/user`；若传入仓库根则拼 `user/`。
    pub fn from_repo(repo: impl AsRef<Path>) -> io::Result<Self> {
        Self::open(repo.as_ref().join(USER_DIR))
    }

    pub fn root(&self) -> &Path {
        &self.root
    }

    pub fn profile_dir(&self) -> PathBuf {
        self.root.join(PROFILE_DIR)
    }

    pub fn projects_dir(&self) -> PathBuf {
        self.root.join(PROJECTS_DIR)
    }

    pub fn project_dir(&self, project_id: &str) -> io::Result<PathBuf> {
        validate_project_id(project_id)?;
        Ok(self.projects_dir().join(project_id))
    }

    pub fn ensure_project(&self, project_id: &str) -> io::Result<PathBuf> {
        let dir = self.project_dir(project_id)?;
        fs::create_dir_all(&dir)?;
        Ok(dir)
    }

    pub fn log_sqlite_path(&self) -> PathBuf {
        self.root.join(LOG_SQLITE)
    }

    pub fn persona_export_path(&self) -> PathBuf {
        self.profile_dir().join(PROFILE_EXPORT)
    }
}

/// profile 导出文件的最小 JSON 形（字符串拼装，核心零 serde）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PersonaExport {
    pub version: u32,
    pub summary: String,
    pub traits_json: String,
    pub meta_json: String,
}

impl PersonaExport {
    pub fn to_json(&self) -> String {
        format!(
            "{{\n  \"version\": {},\n  \"summary\": \"{}\",\n  \"traits\": {},\n  \"meta\": {}\n}}\n",
            self.version,
            escape_json_str(&self.summary),
            if self.traits_json.trim().is_empty() {
                "[]"
            } else {
                self.traits_json.trim()
            },
            if self.meta_json.trim().is_empty() {
                "{}"
            } else {
                self.meta_json.trim()
            },
        )
    }

    pub fn write(&self, path: impl AsRef<Path>) -> io::Result<()> {
        if let Some(parent) = path.as_ref().parent() {
            fs::create_dir_all(parent)?;
        }
        fs::write(path, self.to_json())
    }
}

fn validate_project_id(id: &str) -> io::Result<()> {
    if id.is_empty() || id.len() > 64 {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "project id length 1..=64",
        ));
    }
    if id.contains("..") || id.contains('/') || id.contains('\\') || id.contains(':') {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "project id must be a single path segment",
        ));
    }
    if !id
        .chars()
        .all(|c| c.is_ascii_alphanumeric() || c == '_' || c == '-' || c == '.')
    {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "project id charset: A-Za-z0-9_-. ",
        ));
    }
    Ok(())
}

fn escape_json_str(s: &str) -> String {
    let mut out = String::with_capacity(s.len());
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if c.is_control() => out.push_str(&format!("\\u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    #[test]
    fn green_user_tree() {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let root = std::env::temp_dir().join(format!("reassay-user-{nanos}-{seq}"));
        let user = UserRoot::open(&root).unwrap();
        let proj = user.ensure_project("ReAssay").unwrap();
        assert!(proj.ends_with("ReAssay"));
        assert!(user.log_sqlite_path().ends_with(LOG_SQLITE));
        let _ = fs::remove_dir_all(&root);
    }

    #[test]
    fn red_bad_project_id() {
        assert!(validate_project_id("../x").is_err());
        assert!(validate_project_id("a/b").is_err());
    }

    static NEXT: AtomicU64 = AtomicU64::new(0);
}
