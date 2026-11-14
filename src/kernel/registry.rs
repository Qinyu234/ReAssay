//! 服务注册：**角色决定权利**。
//!
//! 注册的不是行为，是一条声明。所以这张表能做的事只有一件：**校验**。
//! 以前每个字段都能随便填（zone、class、contract 三套枚举各说各的），
//! 现在只留一个 [`Role`]，其余权利从角色推导，填不出角色允许的东西就拒。

use crate::capability::Capability;
use crate::kernel::bus::Endpoint;
use std::collections::BTreeMap;
use std::io;

/// 第一轮**预先构建**的外部工具。
///
/// 它们为什么不在 FS 面里：它们的文件本身也是 FS+SQL 的形式，于是有个元构建的循环
/// ——要写 FS 得先有工具，而工具又要靠写 FS 才建得出来。所以这一轮**不进世界**，
/// 作为已登记的适配器先在场；等这一轮跑起来，才有条件谈把工具自己建出来。
///
/// 一张表：model server 与 human server 共用，没有谁多一份、也没有谁少一份。
/// 每条都是 [`Role::Adapter`]——只产指令，不写世界。
pub const TOOLS: &[&str] = &[
    "cargo", "curl", "git", "go", "jar", "java", "javac", "node", "npm", "pip", "pip3", "py",
    "python", "python3", "rustc", "start", "uv",
];

/// 能被注册的角色。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Role {
    /// 内核自身：不占服务槽，不能注册第二个。
    Kernel,
    /// **原语**：能写世界。必须交出成对写入，且可重放。
    Primitive,
    /// **适配器**：把外部动作换成原语的操作。**无写权**。
    Adapter,
    /// **端点**：只能发事件。
    Endpoint,
}

/// 角色推出来的权利。注册时按角色填死，不允许自由搭配。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Rights {
    /// 能否把字节写进世界。
    pub write_world: bool,
    /// 能否产出指令（适配器产指令但不执行，故与原语分开）。
    pub emit_instruction: bool,
    /// 能否发事件。
    pub emit_event: bool,
}

impl Role {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Kernel => "kernel",
            Self::Primitive => "primitive",
            Self::Adapter => "adapter",
            Self::Endpoint => "endpoint",
        }
    }

    pub fn rights(self) -> Rights {
        match self {
            Self::Kernel => Rights {
                write_world: false,
                emit_instruction: false,
                emit_event: true,
            },
            Self::Primitive => Rights {
                write_world: true,
                emit_instruction: true,
                emit_event: true,
            },
            Self::Adapter => Rights {
                write_world: false,
                emit_instruction: true,
                emit_event: true,
            },
            Self::Endpoint => Rights {
                write_world: false,
                emit_instruction: false,
                emit_event: true,
            },
        }
    }

    /// 该角色允许持有的能力。越界即拒——这是「不许随便填 caps」的那条线。
    pub fn allows_capability(self, capability: Capability) -> bool {
        match self {
            Self::Kernel => false,
            Self::Primitive => matches!(
                capability,
                Capability::Fs | Capability::Sql | Capability::Rust | Capability::Net
            ),
            Self::Adapter => matches!(
                capability,
                Capability::Fs | Capability::Sql | Capability::Rust | Capability::Net
            ),
            Self::Endpoint => matches!(capability, Capability::Model),
        }
    }
}

/// 一条注册：谁 + 什么角色 + 哪些能力 + 走哪个端点。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Service {
    pub id: String,
    pub role: Role,
    pub endpoint: Endpoint,
    pub caps: Vec<Capability>,
    pub notes: String,
}

#[derive(Debug, Clone, Default)]
pub struct ServiceTable {
    services: BTreeMap<String, Service>,
}

impl ServiceTable {
    pub fn bootstrap() -> Self {
        let mut table = Self::default();
        table
            .register(Service {
                id: "kernel".into(),
                role: Role::Kernel,
                endpoint: Endpoint::Kernel,
                caps: vec![],
                notes: "control+validation; log≠fs; registry/auth/hlc/event/reverse/timetravel"
                    .into(),
            })
            .expect("bootstrap entries must be valid");
        table
            .register(Service {
                id: "fs".into(),
                role: Role::Primitive,
                endpoint: Endpoint::Fs,
                caps: vec![Capability::Fs, Capability::Rust],
                notes: "entity primitive; graph SM + instruction substitution; data/fs".into(),
            })
            .expect("bootstrap entries must be valid");
        table
            .register(Service {
                id: "sql".into(),
                role: Role::Primitive,
                endpoint: Endpoint::Sql,
                caps: vec![Capability::Sql],
                notes: "entity primitive; sql family+subset; data/sql; sqlite|pgsql".into(),
            })
            .expect("bootstrap entries must be valid");
        table
            .register(Service {
                id: "emitter".into(),
                role: Role::Endpoint,
                endpoint: Endpoint::Emitter,
                caps: vec![Capability::Model],
                notes: "external emit → event required".into(),
            })
            .expect("bootstrap entries must be valid");
        table
            .register(Service {
                id: "listener".into(),
                role: Role::Endpoint,
                endpoint: Endpoint::Listener,
                caps: vec![],
                notes: "external listen; event only".into(),
            })
            .expect("bootstrap entries must be valid");
        for service in crate::kernel::compilers::compiler_services() {
            table
                .register(service)
                .expect("bootstrap entries must be valid");
        }
        for name in TOOLS {
            let caps = match *name {
                "rustc" => vec![Capability::Fs, Capability::Rust],
                "curl" | "start" | "git" | "npm" | "pip" | "pip3" | "uv" | "cargo" | "go" => {
                    vec![Capability::Fs, Capability::Net]
                }
                _ => vec![Capability::Fs],
            };
            table
                .register(Service {
                    id: format!("tool.{name}"),
                    role: Role::Adapter,
                    endpoint: Endpoint::Emitter,
                    caps,
                    notes: "pre-built round 1; files are FS+SQL, so the meta-build comes later"
                        .into(),
                })
                .expect("bootstrap entries must be valid");
        }
        table
    }

    /// 注册的唯一入口。角色、能力、id 三者在这里一次性校验。
    pub fn register(&mut self, service: Service) -> io::Result<()> {
        if service.id.is_empty() {
            return Err(invalid("service id required"));
        }
        if self.services.contains_key(&service.id) {
            return Err(io::Error::new(
                io::ErrorKind::AlreadyExists,
                format!("service {} already registered", service.id),
            ));
        }
        if service.role == Role::Kernel && !self.services.is_empty() {
            return Err(invalid("kernel is registered exactly once"));
        }
        for capability in &service.caps {
            if !service.role.allows_capability(*capability) {
                return Err(invalid(&format!(
                    "role {} may not hold capability {}",
                    service.role.as_str(),
                    capability.as_str()
                )));
            }
        }
        self.services.insert(service.id.clone(), service);
        Ok(())
    }

    pub fn get(&self, id: &str) -> Option<&Service> {
        self.services.get(id)
    }

    pub fn role(&self, id: &str) -> Option<Role> {
        self.get(id).map(|service| service.role)
    }

    pub fn of_role(&self, role: Role) -> impl Iterator<Item = &Service> {
        self.services.values().filter(move |s| s.role == role)
    }

    /// 只有角色权利允许产出指令的服务，才准写 `instruction` 记录。
    pub fn allows_instruction(&self, id: &str) -> bool {
        self.role(id)
            .map(|role| role.rights().emit_instruction)
            .unwrap_or(false)
    }

    pub fn list(&self) -> impl Iterator<Item = &Service> {
        self.services.values()
    }
}

fn invalid(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_bootstrap_roles_and_rights() {
        let table = ServiceTable::bootstrap();
        assert_eq!(table.role("fs"), Some(Role::Primitive));
        assert_eq!(table.role("sql"), Some(Role::Primitive));
        for id in ["compiler.rust", "compiler.go", "compiler.py", "compiler.ts"] {
            assert_eq!(table.role(id), Some(Role::Adapter), "missing {id}");
        }
        assert_eq!(table.of_role(Role::Endpoint).count(), 2);
        assert!(table.allows_instruction("fs"));
        assert!(table.allows_instruction("compiler.rust"));
        assert!(!table.allows_instruction("emitter"));
        assert!(!table.allows_instruction("listener"));
        // 外部工具进的是同一张表：都是适配器，谁也不比谁多一份权利。
        for name in TOOLS {
            let id = format!("tool.{name}");
            assert_eq!(table.role(&id), Some(Role::Adapter), "missing {id}");
            assert!(table.allows_instruction(&id), "{id} must emit instructions");
            assert!(
                !table.get(&id).unwrap().role.rights().write_world,
                "{id} must not write the world"
            );
        }
    }

    #[test]
    fn red_role_cannot_hold_a_capability_it_has_no_right_to() {
        let mut table = ServiceTable::default();
        let err = table
            .register(Service {
                id: "sneaky".into(),
                role: Role::Endpoint,
                endpoint: Endpoint::Listener,
                caps: vec![Capability::Fs],
                notes: String::new(),
            })
            .unwrap_err();
        assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
        assert!(err.to_string().contains("may not hold capability"));
    }

    #[test]
    fn red_duplicate_and_second_kernel_are_rejected() {
        let mut table = ServiceTable::bootstrap();
        let duplicate = table
            .register(Service {
                id: "fs".into(),
                role: Role::Primitive,
                endpoint: Endpoint::Fs,
                caps: vec![Capability::Fs],
                notes: String::new(),
            })
            .unwrap_err();
        assert_eq!(duplicate.kind(), io::ErrorKind::AlreadyExists);

        let second = table
            .register(Service {
                id: "kernel2".into(),
                role: Role::Kernel,
                endpoint: Endpoint::Kernel,
                caps: vec![],
                notes: String::new(),
            })
            .unwrap_err();
        assert_eq!(second.kind(), io::ErrorKind::InvalidInput);
    }

    /// 角色名字与权利矩阵：这张表是「不许随便填」的那条线本身。
    #[test]
    fn green_role_names_and_rights_matrix() {
        assert_eq!(Role::Kernel.as_str(), "kernel");
        assert_eq!(Role::Primitive.as_str(), "primitive");
        assert_eq!(Role::Adapter.as_str(), "adapter");
        assert_eq!(Role::Endpoint.as_str(), "endpoint");

        let kernel = Role::Kernel.rights();
        assert!(!kernel.write_world && !kernel.emit_instruction && kernel.emit_event);
        let primitive = Role::Primitive.rights();
        assert!(primitive.write_world && primitive.emit_instruction && primitive.emit_event);
        let adapter = Role::Adapter.rights();
        assert!(!adapter.write_world && adapter.emit_instruction && adapter.emit_event);
        let endpoint = Role::Endpoint.rights();
        assert!(!endpoint.write_world && !endpoint.emit_instruction && endpoint.emit_event);
    }

    #[test]
    fn green_capability_matrix_follows_the_role() {
        assert!(!Role::Kernel.allows_capability(Capability::Fs));
        assert!(!Role::Kernel.allows_capability(Capability::Model));
        for capability in [
            Capability::Fs,
            Capability::Sql,
            Capability::Rust,
            Capability::Net,
        ] {
            assert!(
                Role::Primitive.allows_capability(capability),
                "{capability:?}"
            );
            assert!(
                Role::Adapter.allows_capability(capability),
                "{capability:?}"
            );
        }
        assert!(!Role::Primitive.allows_capability(Capability::Exec));
        assert!(!Role::Adapter.allows_capability(Capability::Model));
        assert!(Role::Endpoint.allows_capability(Capability::Model));
        assert!(!Role::Endpoint.allows_capability(Capability::Fs));
    }

    /// 注册口：空 id、重复、第二个 kernel、越权能力，四种都要拒。
    #[test]
    fn red_register_validates_id_role_and_caps() {
        let mut table = ServiceTable::default();
        let empty = table
            .register(Service {
                id: String::new(),
                role: Role::Primitive,
                endpoint: Endpoint::Fs,
                caps: vec![],
                notes: String::new(),
            })
            .unwrap_err();
        assert_eq!(empty.kind(), io::ErrorKind::InvalidInput);
        assert!(empty.to_string().contains("service id"), "{empty}");

        // 空表里的第一条 kernel 合法（而且只准这一条）。
        table
            .register(Service {
                id: "kernel".into(),
                role: Role::Kernel,
                endpoint: Endpoint::Kernel,
                caps: vec![],
                notes: String::new(),
            })
            .expect("first kernel registers");
        let second = table
            .register(Service {
                id: "kernel-again".into(),
                role: Role::Kernel,
                endpoint: Endpoint::Kernel,
                caps: vec![],
                notes: String::new(),
            })
            .unwrap_err();
        assert_eq!(second.kind(), io::ErrorKind::InvalidInput);

        // 原语可以持 Fs：角色允许的能力必须真的放行。
        table
            .register(Service {
                id: "fs".into(),
                role: Role::Primitive,
                endpoint: Endpoint::Fs,
                caps: vec![Capability::Fs, Capability::Rust],
                notes: String::new(),
            })
            .expect("primitive may hold fs");
        let duplicate = table
            .register(Service {
                id: "fs".into(),
                role: Role::Primitive,
                endpoint: Endpoint::Fs,
                caps: vec![],
                notes: String::new(),
            })
            .unwrap_err();
        assert_eq!(duplicate.kind(), io::ErrorKind::AlreadyExists);
        assert!(duplicate.to_string().contains("already registered"));
    }

    /// 查表：查到就是那条，查不到就是 None（不编一个默认值出来）。
    #[test]
    fn green_lookup_and_iteration() {
        let table = ServiceTable::bootstrap();
        let fs = table.get("fs").expect("fs is registered");
        assert_eq!(fs.id, "fs");
        assert_eq!(fs.endpoint, Endpoint::Fs);
        assert!(fs.notes.contains("entity primitive"));
        assert!(table.get("nobody").is_none());
        assert!(table.role("nobody").is_none());
        assert!(!table.allows_instruction("nobody"));

        assert_eq!(table.of_role(Role::Primitive).count(), 2);
        assert_eq!(table.of_role(Role::Kernel).count(), 1);
        assert!(table.list().count() > 20, "bootstrap fills the table");
    }

    /// `bootstrap` 的工具能力按工具分：rustc 要 Rust，网络类要 Net，其余只 Fs。
    #[test]
    fn green_tool_caps_follow_the_tool() {
        let table = ServiceTable::bootstrap();
        let caps = |id: &str| table.get(id).unwrap().caps.clone();
        assert_eq!(caps("tool.rustc"), vec![Capability::Fs, Capability::Rust]);
        for id in ["tool.git", "tool.cargo", "tool.curl", "tool.npm", "tool.go"] {
            assert_eq!(caps(id), vec![Capability::Fs, Capability::Net], "{id}");
        }
        assert_eq!(caps("tool.node"), vec![Capability::Fs]);
        assert_eq!(caps("tool.javac"), vec![Capability::Fs]);
        assert_eq!(table.role("tool.rustc"), Some(Role::Adapter));
    }
}
