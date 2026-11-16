use crate::engine::Engine;
use crate::instruction::StoredEvent;
use std::io;

/// 第一版能力开放表。
/// MCP＝拦截式 bash→可逆 FS；`Sql`＝ADR-0027 白名单子集（非任意 SQL）；未登记引擎/裸 api 仍拒。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Capability {
    Fs,
    /// 构建完 context 后：是否允许这次 outbound model 调用。
    Model,
    /// 受控 `rustc` / `./产物`（工作区内编译运行，非自由 shell）。
    Rust,
    /// 对预注册库（sqlite/pgsql）的 ADR-0027 白名单 SQL；与 FS 同级可挂，非强制。
    Sql,
    /// 受控脚本运行（`python FILE` / `node FILE`）：先静态扫描逃逸 API，再 spawn。
    Exec,
    /// 出站网络请求。**一次授予，不按次确认**：常规外部，默认准许。
    /// 每次调用落一条 `external` 事件（目标、摘要、长度），不记内容。
    Net,
    /// 项目机密权（过渡）：过程中可读／写密文明文；无此权则 kernel 替换。见 `secret`／`docs/secrets-kernel.md`。
    Confidential,
}

impl Capability {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Fs => "fs",
            Self::Model => "model",
            Self::Rust => "rust",
            Self::Sql => "sql",
            Self::Exec => "exec",
            Self::Net => "net",
            Self::Confidential => "confidential",
        }
    }

    pub fn parse(value: &str) -> io::Result<Self> {
        match value {
            "fs" => Ok(Self::Fs),
            "model" | "outbound" => Ok(Self::Model),
            "rust" | "rustc" => Ok(Self::Rust),
            "sql" => Ok(Self::Sql),
            "exec" => Ok(Self::Exec),
            "net" | "network" => Ok(Self::Net),
            "confidential" | "secret" => Ok(Self::Confidential),
            "git" => Err(invalid("git capability removed")),
            "pgsql" | "postgres" | "api" => Err(invalid(
                "raw pgsql/api are not SM capabilities; use reassay-sql backend + sql subset",
            )),
            _ => Err(invalid("unknown capability")),
        }
    }
}

/// 权限 id：走消息 / event，供后续解析指令执行。
/// 与厂商 API 请求体里的 `user_id` **无关**（不得互填）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PermissionId {
    pub value: String,
}

impl PermissionId {
    pub fn new(value: impl Into<String>) -> io::Result<Self> {
        let value = value.into();
        if value.is_empty() {
            return Err(invalid("permission_id required"));
        }
        Ok(Self { value })
    }

    pub fn wire(&self) -> String {
        format!("permission_id={}", self.value)
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Caps {
    open: Vec<Capability>,
    /// F09：path×操作判定用；默认 `root`＝全开，不收紧现网 CLI／测试。
    permission_id: PermissionId,
}

fn root_permission() -> PermissionId {
    PermissionId {
        value: "root".to_string(),
    }
}

impl Caps {
    pub fn default_open() -> Self {
        Self {
            open: vec![Capability::Fs, Capability::Exec],
            permission_id: root_permission(),
        }
    }

    pub fn complete_open() -> Self {
        Self {
            open: vec![
                Capability::Fs,
                Capability::Model,
                Capability::Rust,
                Capability::Sql,
                Capability::Exec,
                Capability::Net,
            ],
            permission_id: root_permission(),
        }
    }

    pub fn with(open: Vec<Capability>) -> Self {
        Self {
            open,
            permission_id: root_permission(),
        }
    }

    pub fn with_permission_id(mut self, permission_id: PermissionId) -> Self {
        self.permission_id = permission_id;
        self
    }

    pub fn permission_id(&self) -> &PermissionId {
        &self.permission_id
    }

    pub fn allows(&self, cap: Capability) -> bool {
        self.open.contains(&cap)
    }

    pub fn list(&self) -> &[Capability] {
        &self.open
    }
}

/// Context 建完后的门：是否允许本次 model 调用。
pub fn allow_model_call(caps: &Caps) -> io::Result<()> {
    if caps.allows(Capability::Model) {
        Ok(())
    } else {
        Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            "capability model not open: refuse outbound call after context build",
        ))
    }
}

/// 厂商 API 的 user_id 不得等于权限 id（两套编号）。
pub fn api_user_id_decoupled(
    permission_id: &PermissionId,
    api_user_id: Option<&str>,
) -> io::Result<()> {
    match api_user_id {
        Some(uid) if uid == permission_id.value => Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "api user_id must not equal permission_id",
        )),
        _ => Ok(()),
    }
}

pub fn fs_redirect(engine: &mut Engine, path: &str, content: &str) -> io::Result<u64> {
    engine.execute(StoredEvent::redirect(path, content.as_bytes().to_vec()))
}

pub fn fs_redirect_append(engine: &mut Engine, path: &str, content: &str) -> io::Result<u64> {
    engine.execute(StoredEvent::append_redirect(
        path,
        content.as_bytes().to_vec(),
    ))
}

pub fn fs_sed_subst(
    engine: &mut Engine,
    path: &str,
    from: u64,
    to: u64,
    content: &str,
) -> io::Result<u64> {
    engine.execute(StoredEvent::sed_subst(
        path,
        from,
        to,
        content.as_bytes().to_vec(),
    ))
}

pub fn fs_sed_insert(
    engine: &mut Engine,
    path: &str,
    after: u64,
    content: &str,
) -> io::Result<u64> {
    engine.execute(StoredEvent::sed_insert(
        path,
        after,
        content.as_bytes().to_vec(),
    ))
}

pub fn fs_rm(engine: &mut Engine, path: &str) -> io::Result<u64> {
    engine.execute(StoredEvent::rm(path))
}

pub fn fs_rm_undo(engine: &mut Engine, path: &str) -> io::Result<u64> {
    engine.execute(StoredEvent::rm_undo(path))
}

pub fn fs_cp(engine: &mut Engine, src: &str, dst: &str) -> io::Result<u64> {
    engine.execute(StoredEvent::cp(src, dst))
}

pub fn fs_mv(engine: &mut Engine, src: &str, dst: &str) -> io::Result<u64> {
    engine.execute(StoredEvent::mv(src, dst))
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

/// `ls [dir]`：只列该前缀之下（目录不是世界对象，故仅按路径前缀过滤）。
pub fn fs_list_under(engine: &Engine, dir: Option<&str>) -> io::Result<Vec<String>> {
    let all = engine.workspace().list()?;
    let Some(dir) = dir else {
        return Ok(all);
    };
    let prefix = format!("{}/", dir.trim_end_matches('/'));
    Ok(all
        .into_iter()
        .filter(|path| path.starts_with(&prefix))
        .collect())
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
        assert!(!caps.allows(Capability::Model));
        assert!(allow_model_call(&caps).is_err());
    }

    #[test]
    fn complete_open_allows_model_call() {
        assert!(allow_model_call(&Caps::complete_open()).is_ok());
    }

    #[test]
    fn net_is_opt_in_and_outbound_is_granted_once() {
        assert!(!Caps::default_open().allows(Capability::Net));
        assert!(Caps::complete_open().allows(Capability::Net));
        assert_eq!(Capability::parse("net").unwrap(), Capability::Net);
    }

    #[test]
    fn permission_id_in_message_not_api_user_id() {
        let perm = PermissionId::new("perm-7").unwrap();
        assert!(api_user_id_decoupled(&perm, None).is_ok());
        assert!(api_user_id_decoupled(&perm, Some("prov-u-9")).is_ok());
        assert!(api_user_id_decoupled(&perm, Some("perm-7")).is_err());
        assert_ne!(perm.value, crate::message::Role::User.as_str());
    }

    #[test]
    fn rejects_git_and_raw_api_caps_allows_subset_sql() {
        assert!(Capability::parse("git").is_err());
        assert_eq!(Capability::parse("sql").unwrap(), Capability::Sql);
        assert!(Capability::parse("api").is_err());
        assert!(Capability::parse("pgsql").is_err());
        assert!(Capability::parse("fs").is_ok());
        assert_eq!(Capability::parse("model").unwrap(), Capability::Model);
        assert_eq!(Capability::parse("exec").unwrap(), Capability::Exec);
    }
}
