//! 注册件：Protected Zone（Full Contract）· External Zone（Event Only）。

use crate::capability::Capability;
use crate::kernel::bus::Endpoint;
use std::collections::BTreeMap;
use std::io;

/// 分区：受保护 vs 外部扩展。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Zone {
    Protected,
    External,
}

impl Zone {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Protected => "protected",
            Self::External => "external",
        }
    }
}

/// 协议义务。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ContractPolicy {
    /// instruction + event + denial + 可逆/恢复（FS / SQL）。
    Full,
    /// 仅强制 event（及必要 denial）；instruction log 按需。
    EventOnly,
}

impl ContractPolicy {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Full => "full",
            Self::EventOnly => "event_only",
        }
    }

    pub fn allows_instruction(self) -> bool {
        matches!(self, Self::Full)
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ModuleClass {
    /// Kernel 元层（不占 Zone 槽）。
    Meta,
    /// Protected Zone 服务
    ProtectedService,
    /// External Zone 服务
    ExternalService,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ModuleReg {
    pub id: String,
    pub class: ModuleClass,
    pub zone: Option<Zone>,
    pub contract: ContractPolicy,
    pub endpoint: Endpoint,
    pub caps: Vec<Capability>,
    pub notes: String,
}

#[derive(Debug, Clone, Default)]
pub struct MetaRegistry {
    modules: BTreeMap<String, ModuleReg>,
}

impl MetaRegistry {
    /// 预置图：
    /// ```text
    /// Kernel — Registry/Auth/HLC · Event/Reversibility · Validation/TimeTravel
    ///    ├── Protected: FS · SQL     (Full Contract)
    ///    └── External:  Emitter · Listener  (Event Only)
    /// ```
    pub fn bootstrap() -> Self {
        let mut r = Self::default();
        let _ = r.register(ModuleReg {
            id: "kernel".into(),
            class: ModuleClass::Meta,
            zone: None,
            contract: ContractPolicy::Full,
            endpoint: Endpoint::Kernel,
            caps: vec![],
            notes: "control+validation; log≠fs; registry/auth/hlc/event/reverse/timetravel".into(),
        });
        let _ = r.register_protected(
            "fs",
            Endpoint::Fs,
            vec![Capability::Fs, Capability::Rust],
            "entity primitive; graph SM + instruction substitution; data/fs",
        );
        let _ = r.register_protected(
            "sql",
            Endpoint::Sql,
            vec![Capability::Sql],
            "entity primitive; sql family+subset; data/sql; sqlite|pgsql",
        );
        let _ = r.register_external(
            "emitter",
            Endpoint::Emitter,
            vec![Capability::Model],
            "external emit → event required",
        );
        let _ = r.register_external(
            "listener",
            Endpoint::Listener,
            vec![],
            "external listen; event only contract",
        );
        for reg in crate::kernel::compilers::compiler_regs() {
            let _ = r.register(reg);
        }
        r
    }

    pub fn register_protected(
        &mut self,
        id: impl Into<String>,
        endpoint: Endpoint,
        caps: Vec<Capability>,
        notes: impl Into<String>,
    ) -> io::Result<()> {
        self.register(ModuleReg {
            id: id.into(),
            class: ModuleClass::ProtectedService,
            zone: Some(Zone::Protected),
            contract: ContractPolicy::Full,
            endpoint,
            caps,
            notes: notes.into(),
        })
    }

    pub fn register_external(
        &mut self,
        id: impl Into<String>,
        endpoint: Endpoint,
        caps: Vec<Capability>,
        notes: impl Into<String>,
    ) -> io::Result<()> {
        self.register(ModuleReg {
            id: id.into(),
            class: ModuleClass::ExternalService,
            zone: Some(Zone::External),
            contract: ContractPolicy::EventOnly,
            endpoint,
            caps,
            notes: notes.into(),
        })
    }

    pub fn register(&mut self, reg: ModuleReg) -> io::Result<()> {
        if reg.id.is_empty() {
            return Err(io::Error::new(io::ErrorKind::InvalidInput, "module id required"));
        }
        if let Some(Zone::Protected) = reg.zone {
            if reg.contract != ContractPolicy::Full {
                return Err(io::Error::new(
                    io::ErrorKind::InvalidInput,
                    "protected zone requires Full contract",
                ));
            }
        }
        if let Some(Zone::External) = reg.zone {
            if reg.contract != ContractPolicy::EventOnly {
                return Err(io::Error::new(
                    io::ErrorKind::InvalidInput,
                    "external zone requires EventOnly contract",
                ));
            }
        }
        if self.modules.contains_key(&reg.id) {
            return Err(io::Error::new(
                io::ErrorKind::AlreadyExists,
                format!("module {} already registered", reg.id),
            ));
        }
        self.modules.insert(reg.id.clone(), reg);
        Ok(())
    }

    pub fn get(&self, id: &str) -> Option<&ModuleReg> {
        self.modules.get(id)
    }

    pub fn protected(&self) -> impl Iterator<Item = &ModuleReg> {
        self.modules
            .values()
            .filter(|m| m.zone == Some(Zone::Protected))
    }

    pub fn external(&self) -> impl Iterator<Item = &ModuleReg> {
        self.modules
            .values()
            .filter(|m| m.zone == Some(Zone::External))
    }

    /// 兼容旧名：受保护服务。
    pub fn worlds(&self) -> impl Iterator<Item = &ModuleReg> {
        self.protected()
    }

    pub fn allows_instruction(&self, id: &str) -> bool {
        self.get(id)
            .map(|m| m.contract.allows_instruction())
            .unwrap_or(false)
    }

    pub fn list(&self) -> impl Iterator<Item = &ModuleReg> {
        self.modules.values()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_bootstrap_zones_and_contracts() {
        let r = MetaRegistry::bootstrap();
        let prot: Vec<_> = r.protected().map(|m| m.id.as_str()).collect();
        assert!(prot.contains(&"fs") && prot.contains(&"sql"));
        for id in [
            "compiler.rust",
            "compiler.go",
            "compiler.py",
            "compiler.ts",
        ] {
            assert!(prot.contains(&id), "missing {id}");
            assert!(r.allows_instruction(id));
        }
        let ext: Vec<_> = r.external().map(|m| m.id.as_str()).collect();
        assert_eq!(ext, vec!["emitter", "listener"]);
        assert!(!r.allows_instruction("emitter"));
    }

    #[test]
    fn red_protected_cannot_be_event_only() {
        let mut r = MetaRegistry::default();
        let err = r
            .register(ModuleReg {
                id: "bad".into(),
                class: ModuleClass::ProtectedService,
                zone: Some(Zone::Protected),
                contract: ContractPolicy::EventOnly,
                endpoint: Endpoint::Fs,
                caps: vec![],
                notes: "".into(),
            })
            .unwrap_err();
        assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
    }
}
