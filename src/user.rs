//! 权限主体只有一个：`user_id`（`u64`）。任何执行先过 [`authorize`]。
//!
//! **现在直通**：权限表（`acl/<user_id>`）还没建台账时，`kernel` 身份放行全部；
//! 分配器落地前的过渡期里，interface 就以 `kernel`（`0`）身份运行。表一旦存在，
//! 非 kernel 身份只拿到文件里写明的动作。
//!
//! **`user_id` 由 interface 逐条指令传入**：CLI 的 `--user`、桌面每个 command 的
//! `user_id` 参数、MCP 请求里的字段。内核不从环境变量或全局状态取用户；引擎没拿到
//! 用户就拒绝执行（`Engine::authorize` 报 `user_id required`）。
//!
//! 视图不带权限：`docs/contract.md` §1「权限随用户不随视图」。

use std::io;

/// 唯一的权限主体。
///
/// 编号是 `u64`：`0` 保留给 kernel（root，不可申请），其余由 kernel 统一发放。
/// 现在的过渡实现允许 interface 暂用 `0`，因为分配器还没落地。
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct UserId {
    value: u64,
}

impl UserId {
    /// kernel 的身份：root，不可申请。
    pub const KERNEL: u64 = 0;

    pub fn new(value: u64) -> Self {
        Self { value }
    }

    /// 解析十进制；空串、非数字、溢出都拒。
    pub fn parse(text: &str) -> io::Result<Self> {
        let text = text.trim();
        if text.is_empty() {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                "user_id must not be empty",
            ));
        }
        let value = text.parse::<u64>().map_err(|_| {
            io::Error::new(
                io::ErrorKind::InvalidInput,
                format!("user_id must be a u64, got {text:?}"),
            )
        })?;
        Ok(Self { value })
    }

    /// kernel 自己。
    pub fn kernel() -> Self {
        Self {
            value: Self::KERNEL,
        }
    }

    /// 过渡期默认身份（＝kernel）。分配器落地后 interface 各自拿号，本函数会删。
    pub fn local() -> Self {
        Self::kernel()
    }

    pub fn value(&self) -> u64 {
        self.value
    }

    pub fn is_kernel(&self) -> bool {
        self.value == Self::KERNEL
    }

    /// 走消息 / 事件时的写法。
    pub fn wire(&self) -> String {
        format!("user_id={}", self.value)
    }
}

impl Default for UserId {
    fn default() -> Self {
        Self::local()
    }
}

/// 被执行检查的动作。粒度按「执行」，不按视图。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Action {
    Write,
    Remove,
    Undo,
    Exec,
}

impl Action {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Write => "write",
            Self::Remove => "remove",
            Self::Undo => "undo",
            Self::Exec => "exec",
        }
    }

    /// 权限表里的字面名反解。词表只有四个词，认不出就是 `None`，不猜。
    pub fn parse(word: &str) -> Option<Self> {
        match word {
            "write" => Some(Self::Write),
            "remove" => Some(Self::Remove),
            "undo" => Some(Self::Undo),
            "exec" => Some(Self::Exec),
            _ => None,
        }
    }
}

/// 权限点：kernel 恒放行；其余看 `acl/<user_id>` 里有没有这个动作。
///
/// 返回 `io::Result` 而不是 `bool`：拒绝要能带因由进 `denial`，调用点
/// （`Engine::execute` / `undo`、`mcp::run_script`）已经按「拒即失败」写。
pub fn authorize(user: &UserId, action: Action) -> io::Result<()> {
    if user.is_kernel() {
        return Ok(());
    }
    Err(io::Error::new(
        io::ErrorKind::PermissionDenied,
        format!(
            "user {} has no {} right: register acl/{} first",
            user.value(),
            action.as_str(),
            user.value()
        ),
    ))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_default_is_kernel() {
        let user = UserId::default();
        assert!(user.is_kernel());
        assert_eq!(user.wire(), "user_id=0");
    }

    #[test]
    fn red_non_numeric_user_id_rejected() {
        let err = UserId::parse("alice").expect_err("user id must be u64");
        assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
        assert!(UserId::parse("  ").is_err());
        assert!(UserId::parse("-1").is_err());
    }

    #[test]
    fn green_parse_decimal() {
        assert_eq!(UserId::parse(" 42 ").unwrap().value(), 42);
        assert!(UserId::parse("0").unwrap().is_kernel());
    }

    /// 分配器落地前：kernel 放行，其余一律拒（不给默认权限）。
    #[test]
    fn red_non_kernel_has_no_default_rights() {
        let user = UserId::new(7);
        for action in [Action::Write, Action::Remove, Action::Undo, Action::Exec] {
            let err = authorize(&user, action).expect_err("no rights by default");
            assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);
        }
        assert!(authorize(&UserId::kernel(), Action::Exec).is_ok());
    }
}
