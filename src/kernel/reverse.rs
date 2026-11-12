//! 可逆性检测：事件流上 instruction 的 forward/backward（inverse）。

use crate::fs_workspace::FsWorkspace;
use crate::instruction::{decode_pair, Command};
use crate::monitor::{replay_internal_state, Monitor, INSTRUCTION};
use crate::record::Record;
use std::io;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ReverseReport {
    pub checked: u64,
    pub ok: bool,
    pub first_bad_seq: Option<u64>,
    pub detail: String,
}

/// 对单条 instruction payload 检测 inverse∘forward 是否回到应用前状态（经 Monitor 全流 replay）。
pub fn check_log_reversibility(
    monitor: &Monitor,
    workspace: &FsWorkspace,
) -> io::Result<ReverseReport> {
    match replay_internal_state(monitor, workspace) {
        Ok(state) => Ok(ReverseReport {
            checked: state.instructions,
            ok: state.matched,
            first_bad_seq: None,
            detail: if state.matched {
                "replay matched workspace".into()
            } else {
                "replay world != workspace snapshot".into()
            },
        }),
        Err(e) => Ok(ReverseReport {
            checked: 0,
            ok: false,
            first_bad_seq: None,
            detail: e.to_string(),
        }),
    }
}

/// 仅扫描 log：每条 instruction 必须能 decode 出 forward+inverse 对。
pub fn check_instruction_pairs(records: &[Record]) -> ReverseReport {
    let mut checked = 0u64;
    for rec in records {
        if rec.kind != INSTRUCTION {
            continue;
        }
        checked += 1;
        if let Err(e) = decode_pair(&rec.payload) {
            return ReverseReport {
                checked,
                ok: false,
                first_bad_seq: Some(rec.seq),
                detail: format!("decode_pair failed: {e}"),
            };
        }
    }
    ReverseReport {
        checked,
        ok: true,
        first_bad_seq: None,
        detail: "all instruction pairs decodable".into(),
    }
}

/// 子模块可对单条 Command 对做快速自检（不触盘）。
pub fn pair_well_formed(forward: &Command, inverse: &Command) -> bool {
    // 最弱形：能区分 kind；强检测留给 replay。
    !forward.kind().is_empty() && !inverse.kind().is_empty()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::instruction::Command;

    #[test]
    fn green_pair_well_formed() {
        let f = Command::write("a.txt", b"x");
        let i = Command::delete("a.txt");
        assert!(pair_well_formed(&f, &i));
    }

    #[test]
    fn green_empty_records_ok() {
        let r = check_instruction_pairs(&[]);
        assert!(r.ok);
        assert_eq!(r.checked, 0);
    }
}
