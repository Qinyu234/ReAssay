//! 鉴权**模板**：Kernel 定形；参数由子模块（FS/SQL…）提供后再实例化。
//! REUSE 旁侧：[`auth.reuse/`](auth.reuse/)（authorityChain / 注入式 resolver）。

use crate::capability::{Capability, Caps, PermissionId};
use std::io;

/// 子模块填入的鉴权参数。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct AuthParams {
    pub permission_id: PermissionId,
    /// 本模块要求开放的能力（与 Caps 求交）。
    pub require: Vec<Capability>,
    /// 可选：实体作用域（表名、路径前缀等），由子模块解释。
    pub scope: String,
}

impl AuthParams {
    pub fn new(
        permission_id: PermissionId,
        require: Vec<Capability>,
        scope: impl Into<String>,
    ) -> Self {
        Self {
            permission_id,
            require,
            scope: scope.into(),
        }
    }
}

/// Kernel 持有的模板：检查「子模块参数 ⊆ 当前开放 Caps」。
#[derive(Debug, Clone, Default)]
pub struct AuthTemplate {
    /// 额外全局要求（元层）；默认可空。
    pub global_require: Vec<Capability>,
}

impl AuthTemplate {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn with_global(mut self, caps: Vec<Capability>) -> Self {
        self.global_require = caps;
        self
    }

    /// 用子模块参数实例化门控；失败＝拒入（应由调用方记 denial）。
    pub fn admit(&self, open: &Caps, params: &AuthParams) -> io::Result<()> {
        for cap in self.global_require.iter().chain(params.require.iter()) {
            if !open.allows(*cap) {
                return Err(io::Error::new(
                    io::ErrorKind::PermissionDenied,
                    format!("auth template: capability {} not open", cap.as_str()),
                ));
            }
        }
        if params.permission_id.value.is_empty() {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                "auth template: permission_id required from submodule",
            ));
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_admit_when_caps_open() {
        let tmpl = AuthTemplate::new();
        let caps = Caps::with(vec![Capability::Fs, Capability::Sql]);
        let params = AuthParams::new(
            PermissionId::new("local").unwrap(),
            vec![Capability::Fs],
            "path:ctx/",
        );
        assert!(tmpl.admit(&caps, &params).is_ok());
    }

    #[test]
    fn red_admit_missing_cap() {
        let tmpl = AuthTemplate::new();
        let caps = Caps::with(vec![Capability::Fs]);
        let params = AuthParams::new(
            PermissionId::new("local").unwrap(),
            vec![Capability::Sql],
            "table:profile_meta",
        );
        assert!(tmpl.admit(&caps, &params).is_err());
    }
}
