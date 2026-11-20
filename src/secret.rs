//! Kernel 密文门（过渡 BUILD）：过程读替换；持 `Capability::Confidential`（或 root）见明文。
//! 替换物形状为过渡串，最终 wire 见 open-questions S2。权威：`docs/secrets-kernel.md`。

use crate::acl::{self, PathOp};
use crate::capability::{Capability, Caps};
use crate::engine::Engine;
use std::io;

/// 过渡替换物：`«secret:相对路径»`（S2 未裁前的可证伪占位）。
pub fn redact_token(path: &str) -> String {
    format!("«secret:{path}»")
}

/// 是否可用明文（有权使用者；root 过渡逃生仍开，S5 未裁）。
pub fn may_use_plaintext(caps: &Caps) -> bool {
    caps.allows(Capability::Confidential) || acl::is_root(caps.permission_id())
}

/// 过程面读：密文路径无明文权 → 替换物；否则原文。非密文＝普通 `fs_read`。
pub fn read_process(engine: &Engine, caps: &Caps, path: &str) -> io::Result<String> {
    if !acl::is_secret_path(path) {
        return crate::capability::fs_read(engine, path);
    }
    if may_use_plaintext(caps) {
        return crate::capability::fs_read(engine, path);
    }
    if !engine.workspace().exists_file(path)? {
        return crate::capability::fs_read(engine, path); // NotFound
    }
    // 不把明文读进过程面；存在性仍可能经 glob 泄露（过渡）。
    Ok(redact_token(path))
}

/// 密文写：需明文权；否则 PermissionDenied。
pub fn allow_secret_write(caps: &Caps, path: &str) -> io::Result<()> {
    if !acl::is_secret_path(path) {
        return acl::allow_path_op(caps.permission_id(), path, PathOp::Write);
    }
    if may_use_plaintext(caps) {
        return Ok(());
    }
    Err(io::Error::new(
        io::ErrorKind::PermissionDenied,
        format!("confidential required to write secret path {path}"),
    ))
}

/// grep／扫描：无明文权则跳过密文路径（不把明文打进命中）。
pub fn include_path_in_scan(caps: &Caps, path: &str) -> bool {
    !acl::is_secret_path(path) || may_use_plaintext(caps)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::capability::{self, Caps, PermissionId};
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> io::Result<(PathBuf, Engine)> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-secret-{}-{nanos}-{seq}",
            std::process::id()
        ));
        let _ = std::fs::remove_dir_all(&dir);
        std::fs::create_dir_all(&dir)?;
        Ok((
            dir.clone(),
            Engine::open_as(&dir, crate::user::UserId::local())?,
        ))
    }

    fn cleanup(engine: &Engine, dir: &std::path::Path) {
        let state = engine.state_dir().to_path_buf();
        let _ = std::fs::remove_dir_all(dir);
        let _ = std::fs::remove_dir_all(state);
    }

    #[test]
    fn green_redact_without_confidential_reveal_with() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        capability::fs_redirect(&mut engine, ".env", "TOKEN=leak\n")?;
        let plain = Caps::default_open(); // root → 过渡可见明文
        assert_eq!(read_process(&engine, &plain, ".env")?, "TOKEN=leak\n");

        let agent = Caps::with(vec![Capability::Fs, Capability::Exec])
            .with_permission_id(PermissionId::new("agent")?);
        let redacted = read_process(&engine, &agent, ".env")?;
        assert_eq!(redacted, redact_token(".env"));
        assert!(!redacted.contains("TOKEN"));

        let conf = Caps::with(vec![Capability::Fs, Capability::Confidential])
            .with_permission_id(PermissionId::new("alice")?);
        assert_eq!(read_process(&engine, &conf, ".env")?, "TOKEN=leak\n");
        cleanup(&engine, &dir);
        Ok(())
    }
}
