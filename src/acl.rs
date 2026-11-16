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
/// **密文路径**（`.env` 等）non-root 读／写都拒；监测点与历史保护仅 root。
pub fn path_op_allowed(permission_id: &PermissionId, path: &str, op: PathOp) -> bool {
    if is_root(permission_id) {
        return true;
    }
    if path.is_empty() || path.contains("..") {
        return false;
    }
    if is_secret_path(path) && matches!(op, PathOp::Read | PathOp::Write) {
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

/// 密文／凭证类路径名（**过渡粗门**）。
/// 目标形态＝kernel 管理机密对象＋过程替换＋末端／有权披露（见 `docs/secrets-kernel.md`）；
/// 本函数只按路径名挡 non-root 误读误写，不是完整机密权。
/// 含 `.env`／`.env.*`、常见 credentials／私钥后缀。
pub fn is_secret_path(path: &str) -> bool {
    let name = path
        .rsplit(['/', '\\'])
        .next()
        .unwrap_or(path)
        .to_ascii_lowercase();
    if name == ".env" || name.starts_with(".env.") || name == ".envrc" {
        return true;
    }
    matches!(
        name.as_str(),
        "credentials.json"
            | "secrets.json"
            | ".secrets"
            | "id_rsa"
            | "id_ed25519"
            | "id_ecdsa"
            | ".netrc"
            | ".npmrc"
    ) || name.ends_with(".pem")
        || name.ends_with(".p12")
        || name.ends_with(".pfx")
        || name.ends_with(".key")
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

    #[test]
    fn red_non_root_secret_read_and_write_denied() {
        let user = pid("agent");
        assert!(is_secret_path(".env"));
        assert!(is_secret_path("cfg/.env.local"));
        assert!(is_secret_path("credentials.json"));
        assert!(!path_op_allowed(&user, ".env", PathOp::Read));
        assert!(!path_op_allowed(&user, ".env", PathOp::Write));
        assert!(!path_op_allowed(&user, "app/.env.production", PathOp::Read));
        // root 机脚本仍可（运维逃生）；agent_tools 另有硬门。
        assert!(path_op_allowed(&pid("root"), ".env", PathOp::Read));
        assert!(path_op_allowed(&pid("root"), ".env", PathOp::Write));
    }
}
