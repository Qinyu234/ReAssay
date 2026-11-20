//! 权限表：**每个 `user_id` 一个受保护文件** `acl/<u64>`。
//!
//! 这是 F19 的第一刀（[`docs/features/F19-identity.md`](../../docs/features/F19-identity.md)）：
//!
//! - 分配权限＝**写这个文件**，所以是普通可逆 stored event：有逆元、可撤销、可重放。
//! - 权限表是 `fold(chain)` 的投影；判定从当前受保护内容读，不另存状态。
//! - `acl/` 是保留路径：只有 kernel 能写（非 kernel 写＝申请，直接拒——「不可申请」）。
//! - 文件内容：每行一个动作名（`write` / `remove` / `undo` / `exec`）；空文件＝零权限；
//!   文件不存在＝零权限。
//! - 旧 id 提权后归零＝把它的文件写成空（仍是一条可逆写），历史仍按旧权可重放。

use crate::fs_workspace::FsWorkspace;
use crate::user::{Action, UserId};
use std::io;

/// 权限表所在的保留目录。
pub const DIR: &str = "acl";

/// 这个 `user_id` 的权限文件路径。
pub fn path_of(user: &UserId) -> String {
    format!("{DIR}/{}", user.value())
}

/// 路径是否落在保留的权限表里（含目录本身）。
pub fn is_reserved(path: &str) -> bool {
    let path = path.trim_start_matches("./");
    path == DIR || path.starts_with("acl/") || path.starts_with("acl\\")
}

/// 解析文件内容：每行一个动作名，`#` 起注释，其余忽略。
pub fn parse_rights(body: &str) -> Vec<Action> {
    let mut out = Vec::new();
    for line in body.lines() {
        let word = line.split('#').next().unwrap_or("").trim();
        if let Some(action) = Action::parse(word) {
            if !out.contains(&action) {
                out.push(action);
            }
        }
    }
    out
}

/// 这个用户在当前受保护内容里有没有该动作。kernel 恒有；其余只看自己的文件。
pub fn allows(workspace: &FsWorkspace, user: &UserId, action: Action) -> io::Result<bool> {
    if user.is_kernel() {
        return Ok(true);
    }
    let path = path_of(user);
    if !workspace.exists_file(&path)? {
        return Ok(false);
    }
    let body = workspace.read(&path)?;
    Ok(parse_rights(&body).contains(&action))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_reserved_paths() {
        assert!(is_reserved("acl"));
        assert!(is_reserved("acl/7"));
        assert!(is_reserved("./acl/7"));
        assert!(!is_reserved("acls/7"));
        assert!(!is_reserved("a.txt"));
    }

    #[test]
    fn green_parse_rights_ignores_noise() {
        let rights = parse_rights("write\nexec # comment\n\n  write  \nunknown\n");
        assert_eq!(rights, vec![Action::Write, Action::Exec]);
        assert!(parse_rights("").is_empty());
    }
}
