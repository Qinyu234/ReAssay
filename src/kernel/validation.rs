//! Validation：可逆性 + 工作区一致性（Time Travel 前置检查）。

pub use crate::kernel::reverse::{
    check_instruction_pairs, check_log_reversibility, pair_well_formed, ReverseReport,
};
pub use crate::kernel::timetravel;

use crate::engine::Engine;
use crate::fs_workspace::FsWorkspace;
use crate::monitor::Monitor;
use std::io;
use std::path::Path;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ValidationReport {
    pub pairs: ReverseReport,
    pub replay: Option<ReverseReport>,
}

/// 对 Kernel Log 做契约验证；可选对照 FS workspace。
pub fn validate_log(
    log_root: &Path,
    workspace: Option<&FsWorkspace>,
) -> io::Result<ValidationReport> {
    let monitor = Monitor::open(log_root)?;
    let records = monitor.records()?;
    let pairs = check_instruction_pairs(&records);
    let replay = match workspace {
        Some(ws) => Some(check_log_reversibility(&monitor, ws)?),
        None => None,
    };
    Ok(ValidationReport { pairs, replay })
}

pub fn validate_engine(engine: &Engine) -> io::Result<ValidationReport> {
    validate_log(engine.state_dir(), Some(engine.workspace()))
}
