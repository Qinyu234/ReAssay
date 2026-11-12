//! ReAssay 核心（ADR-0029 初稿映射）
//!
//! | 角色 | 模块 |
//! |---|---|
//! | **Kernel**（元注册·HLC·Bus·鉴权模板·可逆·timetravel；Log≠FS） | `kernel` + `engine`/`monitor`/`record`/`capability` |
//! | **Context compiler**（信息等价 message） | `context` / `message` / `complete` |
//! | **Command compiler**（实体允许形） | `machine` / `instruction` / `sql_subset` |
//! | 已注册世界 FS | `fs_workspace` · 资产 `data/fs/` |
//! | 已注册世界 SQL | `sql_exec` / `sql_subset` · 资产 `data/sql/` · 边车 `reassay-sql` |
//! | 账户/工作区/session | `account`（模拟 Euler_6 等） |
//! | Model server | 边车 `crates/reassay-model`（非本 crate） |
//! | Agent | **未定**（`agent` 仅 AB 夹具） |

pub mod account;
pub mod agent;
pub mod capability;
pub mod checkpoint;
pub mod complete;
pub mod context;
pub mod engine;
pub mod fs_workspace;
pub mod instruction;
pub mod kernel;
pub mod machine;
pub mod mcp;
pub mod message;
pub mod monitor;
pub mod record;
pub mod sql_exec;
pub mod sql_subset;
pub mod trial;
pub mod user_layout;
