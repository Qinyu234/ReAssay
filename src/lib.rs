//! 模块落点 ADR-0026：FS=`fs_workspace` · Log=`monitor`/`record` · Snapshot=`checkpoint`/`trial`
//! Reconstruct=`engine` · Adapter=边车 · Caps=`capability` · Boundary=`engine`+denial
//! 夹具=`agent`；MCP 拦截 bash=`machine`/`mcp`

pub mod agent;
pub mod capability;
pub mod checkpoint;
pub mod complete;
pub mod context;
pub mod engine;
pub mod fs_workspace;
pub mod instruction;
pub mod machine;
pub mod mcp;
pub mod message;
pub mod monitor;
pub mod record;
pub mod trial;
