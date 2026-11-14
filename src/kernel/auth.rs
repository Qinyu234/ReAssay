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

    /// 元层要求与子模块要求求并：全局那条也不能被绕过。
    #[test]
    fn red_global_requirement_is_not_optional() {
        let tmpl = AuthTemplate::new().with_global(vec![Capability::Net]);
        assert_eq!(tmpl.global_require, vec![Capability::Net]);
        let caps = Caps::with(vec![Capability::Fs]);
        let params = AuthParams::new(PermissionId::new("local").unwrap(), vec![], "scope");
        let error = tmpl.admit(&caps, &params).unwrap_err();
        assert_eq!(error.kind(), io::ErrorKind::PermissionDenied);
        assert!(error.to_string().contains("net"), "{error}");

        let opened = AuthTemplate::new().with_global(vec![Capability::Net]);
        let caps = Caps::with(vec![Capability::Fs, Capability::Net]);
        assert!(opened.admit(&caps, &params).is_ok());
    }

    /// 子模块不给 permission_id 就不许过（空串也算没给）。
    /// 这里直接构造空码：`PermissionId::new` 自己就会拒，门控这层是第二道。
    #[test]
    fn red_empty_permission_id_is_rejected() {
        let tmpl = AuthTemplate::new();
        let caps = Caps::with(vec![Capability::Fs]);
        let params = AuthParams::new(
            PermissionId {
                value: String::new(),
            },
            vec![],
            "scope",
        );
        let error = tmpl.admit(&caps, &params).unwrap_err();
        assert_eq!(error.kind(), io::ErrorKind::InvalidInput);
        assert!(error.to_string().contains("permission_id"), "{error}");
    }
}
