//! Event 面：External Zone 必经；Protected 亦可记账。

use crate::kernel::hlc::{HlcHub, HlcStamp};
use crate::kernel::registry::{ContractPolicy, MetaRegistry};
use crate::monitor::{EventKind, Monitor};
use std::io;
use std::path::Path;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct EventReceipt {
    pub seq: u64,
    pub hlc: HlcStamp,
    pub source_id: String,
}

/// 外部（Event Only）或受保护服务向 Kernel Log 写入 event。
pub fn record_event(
    log_root: &Path,
    hlc: &mut HlcHub,
    registry: &MetaRegistry,
    source_id: &str,
    kind: EventKind,
    contract: &str,
    payload: &str,
) -> io::Result<EventReceipt> {
    let reg = registry.get(source_id).ok_or_else(|| {
        io::Error::new(
            io::ErrorKind::NotFound,
            format!("unregistered source {source_id}"),
        )
    })?;
    // Event Only 与 Full 均可打 event；未注册拒。
    let _ = reg.contract;
    let stamp = hlc.tick();
    let mut monitor = Monitor::open(log_root)?;
    let body = format!("{}\t{}", stamp.wire(), payload);
    let seq = monitor.event(kind, contract, &body)?;
    Ok(EventReceipt {
        seq,
        hlc: stamp,
        source_id: source_id.to_string(),
    })
}

/// External 源禁止走 instruction 门（契约强制）。
pub fn refuse_instruction_if_event_only(
    registry: &MetaRegistry,
    source_id: &str,
) -> io::Result<()> {
    let reg = registry.get(source_id).ok_or_else(|| {
        io::Error::new(
            io::ErrorKind::NotFound,
            format!("unregistered source {source_id}"),
        )
    })?;
    if reg.contract == ContractPolicy::EventOnly {
        return Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            format!("{source_id} is EventOnly; instruction denied"),
        ));
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::kernel::registry::MetaRegistry;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    #[test]
    fn green_emitter_records_event() {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let root = std::env::temp_dir().join(format!("reassay-evt-{nanos}-{seq}"));
        let reg = MetaRegistry::bootstrap();
        let mut hlc = crate::kernel::hlc::HlcHub::new("t");
        let receipt = record_event(
            &root,
            &mut hlc,
            &reg,
            "emitter",
            EventKind::Outbound,
            "model/complete",
            "bytes=1",
        )
        .unwrap();
        assert!(receipt.seq >= 1);
        assert!(refuse_instruction_if_event_only(&reg, "emitter").is_err());
        assert!(refuse_instruction_if_event_only(&reg, "fs").is_ok());
        let _ = std::fs::remove_dir_all(root);
    }

    static NEXT: AtomicU64 = AtomicU64::new(0);
}
