//! ReAssay 核心（ADR-0029 初稿映射）
//!
//! | 角色 | 模块 |
//! |---|---|
//! | **Kernel**（元注册·HLC·Bus·鉴权模板·可逆·timetravel；Log≠FS） | `kernel` + `engine`/`monitor`/`record`/`capability` |
//! | **Context compiler**（信息等价 message） | `context` / `message` / `complete` |
//! | **Command compiler**（实体允许形） | `machine` / `instruction` / `sql_subset` / `plan` |
//! | Entity 基元 FS | `fs_workspace` · 资产 `data/fs/` |
//! | Entity 基元 SQL | `sql_exec` / `sql_subset` · 资产 `data/sql/` · 边车 `reassay-sql` |
//! | 账户/工作区/session | `account`（Euler_6＝幂和猜想 k=6；经 MCP interface） |
//! | Model server | 边车 `crates/reassay-model`（非本 crate） |
//! | Agent 框架 | 预搭建 entity（compiler/model/mcp；全权可改）；两臂＝同一 `machine` 脚本面 |
//!
//! REUSE 契约旁侧：见 [`REUSE.md`](REUSE.md) 与各 `*.reuse/`（0015）。

pub mod abi;
pub mod account;
pub mod acl;
pub mod brief;
pub mod capability;
pub mod checkpoint;
pub mod command_route;
pub mod complete;
pub mod context;
pub mod engine;
pub mod external;
pub mod fs_workspace;
pub mod instruction;
pub mod kernel;
pub mod langrun;
pub mod machine;
pub mod mcp;
pub mod memory;
pub mod message;
pub mod monitor;
pub mod objects;
pub mod order;
pub mod permission;
pub mod plan;
pub mod project;
pub mod projection;
pub mod record;
pub mod references;
pub mod requirement;
pub mod search;
pub mod secret;
pub mod sedscript;
pub mod session_ops;
pub mod sha256;
pub mod shellwords;
pub mod spec;
pub mod sql_exec;
pub mod sql_subset;
pub mod surface;
pub mod tool_map;
pub mod trial;
pub mod user;
pub mod user_layout;
pub mod users;
