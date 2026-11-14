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
        let f = Command::redirect("a.txt", b"x");
        let i = Command::rm("a.txt");
        assert!(pair_well_formed(&f, &i));
    }

    #[test]
    fn green_empty_records_ok() {
        let r = check_instruction_pairs(&[]);
        assert!(r.ok);
        assert_eq!(r.checked, 0);
    }

    fn record(seq: u64, kind: &str, payload: &str) -> Record {
        Record {
            seq,
            prev_hash: "0".repeat(64),
            hash: "1".repeat(64),
            kind: kind.to_string(),
            payload: payload.to_string(),
        }
    }

    /// 只数 instruction：event/denial 不算「成对的指令」。
    #[test]
    fn green_pairs_skip_records_that_are_not_instructions() {
        let forward = Command::redirect("a.txt", b"x");
        let inverse = Command::rm("a.txt");
        let payload = crate::instruction::encode_pair(&forward, &inverse);
        let records = vec![
            record(1, "event", "model/reply"),
            record(2, crate::monitor::INSTRUCTION, &payload),
            record(3, "denial", "rm\tno such file"),
        ];
        let report = check_instruction_pairs(&records);
        assert_eq!(report.checked, 1);
        assert!(report.ok);
        assert_eq!(report.first_bad_seq, None);
        assert_eq!(report.detail, "all instruction pairs decodable");
    }

    /// 解不开的那条要指名道姓：seq 与原因都进报告。
    #[test]
    fn red_undecodable_pair_names_the_seq() {
        let records = vec![record(1, crate::monitor::INSTRUCTION, "not-a-pair")];
        let report = check_instruction_pairs(&records);
        assert_eq!(report.checked, 1);
        assert!(!report.ok);
        assert_eq!(report.first_bad_seq, Some(1));
        assert!(report.detail.contains("decode_pair"), "{}", report.detail);
    }

    /// 整链检测：世界对得上就是 ok，对不上要说出差在哪。
    #[test]
    fn green_and_red_reversibility_against_the_workspace() {
        let dir = std::env::temp_dir().join(format!(
            "reassay-rev-{}-{}",
            std::process::id(),
            std::time::SystemTime::now()
                .duration_since(std::time::UNIX_EPOCH)
                .unwrap()
                .as_nanos()
        ));
        std::fs::create_dir_all(&dir).unwrap();
        let mut engine = crate::engine::Engine::open(&dir).unwrap();
        engine
            .execute(Command::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        let report =
            check_log_reversibility(engine.monitor(), engine.workspace()).expect("replay runs");
        assert_eq!(report.checked, 1);
        assert!(report.ok);
        assert_eq!(report.first_bad_seq, None);
        assert!(report.detail.contains("matched"), "{}", report.detail);

        engine.workspace().write("a.txt", "tampered").unwrap();
        let report = check_log_reversibility(engine.monitor(), engine.workspace()).unwrap();
        assert!(!report.ok);
        assert!(report.detail.contains("!="), "{}", report.detail);

        let _ = std::fs::remove_dir_all(&dir);
        if let Ok(state) = crate::engine::state_root(&dir) {
            let _ = std::fs::remove_dir_all(state);
        }
    }

    /// 解不开的 payload 走错误分支：报告里 checked=0 且 ok=false。
    #[test]
    fn red_reversibility_reports_a_broken_log() {
        let dir = std::env::temp_dir().join(format!(
            "reassay-rev-bad-{}-{}",
            std::process::id(),
            std::time::SystemTime::now()
                .duration_since(std::time::UNIX_EPOCH)
                .unwrap()
                .as_nanos()
        ));
        std::fs::create_dir_all(&dir).unwrap();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let mut monitor = Monitor::open(dir.join("log")).unwrap();
        monitor
            .instruction(&Command::redirect("a.txt", b"x"), &Command::rm("a.txt"))
            .unwrap();
        // 把 payload 换成解不开的东西：直接改文件（链哈希会坏，但这里只看 decode）。
        let log = dir.join("log").join("events.jsonl");
        let text = std::fs::read_to_string(&log).unwrap();
        let broken = text
            .lines()
            .map(|line| {
                let mut fields: Vec<&str> = line.split('\t').collect();
                if fields.len() == 5 {
                    fields[4] = "zzz";
                    fields.join("\t")
                } else {
                    line.to_string()
                }
            })
            .collect::<Vec<_>>()
            .join("\n");
        std::fs::write(&log, format!("{broken}\n")).unwrap();
        let report = check_log_reversibility(&monitor, &workspace).unwrap();
        assert_eq!(report.checked, 0);
        assert!(!report.ok);
        assert!(!report.detail.is_empty());
        let _ = std::fs::remove_dir_all(&dir);
    }
}
