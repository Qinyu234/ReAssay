//! F09：path × 操作预设表（BUILD）。
//! `permission_id=root` → 全部放行。磁盘越权交给 OS／工作区边界（用户：信任 OS 内核拦截）。

use crate::capability::PermissionId;
use std::io;

/// 路径上允许的操作面（读写执行之外加监测点、历史保护）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum PathOp {
    Read,
    Write,
    Exec,
    Monitor,
    HistoryProtect,
}

impl PathOp {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Read => "read",
            Self::Write => "write",
            Self::Exec => "exec",
            Self::Monitor => "monitor",
            Self::HistoryProtect => "history",
        }
    }
}

/// 非 root 的默认预设：普通路径可读可写；点文件／隐藏前缀默认拒写；
/// 监测点与历史保护仅 root（或显式抬权后另开刀）。
pub fn path_op_allowed(permission_id: &PermissionId, path: &str, op: PathOp) -> bool {
    if is_root(permission_id) {
        return true;
    }
    if path.is_empty() || path.contains("..") {
        return false;
    }
    match op {
        PathOp::Read => true,
        PathOp::Write => !is_protected_name(path),
        PathOp::Exec => looks_like_bin(path),
        PathOp::Monitor | PathOp::HistoryProtect => false,
    }
}

pub fn allow_path_op(permission_id: &PermissionId, path: &str, op: PathOp) -> io::Result<()> {
    if path_op_allowed(permission_id, path, op) {
        Ok(())
    } else {
        Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            format!(
                "path op {} denied on {path} for permission_id={}",
                op.as_str(),
                permission_id.value
            ),
        ))
    }
}

pub fn is_root(permission_id: &PermissionId) -> bool {
    permission_id.value == "root"
}

fn is_protected_name(path: &str) -> bool {
    path.split(['/', '\\']).any(|seg| seg.starts_with('.'))
}

fn looks_like_bin(path: &str) -> bool {
    let name = path.rsplit(['/', '\\']).next().unwrap_or(path);
    !name.contains('.') || name.ends_with(".exe")
}

#[cfg(test)]
mod tests {
    use super::*;

    fn pid(value: &str) -> PermissionId {
        PermissionId::new(value).unwrap()
    }

    #[test]
    fn green_root_allows_every_path_op() {
        let root = pid("root");
        for op in [
            PathOp::Read,
            PathOp::Write,
            PathOp::Exec,
            PathOp::Monitor,
            PathOp::HistoryProtect,
        ] {
            assert!(path_op_allowed(&root, ".git/config", op));
            assert!(path_op_allowed(&root, "bin/tool", op));
        }
    }

    #[test]
    fn green_non_root_preset_blocks_monitor_and_dot_write() {
        let user = pid("alice");
        assert!(path_op_allowed(&user, "a.txt", PathOp::Read));
        assert!(path_op_allowed(&user, "a.txt", PathOp::Write));
        assert!(!path_op_allowed(&user, ".secret", PathOp::Write));
        assert!(!path_op_allowed(&user, "a.txt", PathOp::Monitor));
        assert!(!path_op_allowed(&user, "a.txt", PathOp::HistoryProtect));
        assert!(path_op_allowed(&user, "hello", PathOp::Exec));
        assert!(!path_op_allowed(&user, "hello.rs", PathOp::Exec));
    }
}
