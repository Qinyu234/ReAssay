//! Kernel：工作区状态变化的**统一控制与验证层**（ADR-0030 / 0031 / 0033）。
//!
//! ```text
//! Kernel
//!   Registry / Auth / HLC / Danger‡
//!   Event / Reversibility
//!   Validation / Time Travel
//!            |
//!     +------+------+
//!     |             |
//! Protected      External
//!  FS·SQL†       Emitter·Listener
//!  compilers*    Event Only
//!  Full
//! ```
//! † entity 基元；Agent 框架＝其上预搭建 entity（全权可改）。  
//! ‡ 危险销毁五步授权（ADR-0034）；审计不含残骸。  
//! \* rust/go/py/ts：`pre_substitute` → FS/SQL 指令（见 `compilers`）。

pub mod auth;
pub mod bus;
pub mod compilers;
pub mod danger;
pub mod event;
pub mod hlc;
pub mod query;
pub mod registry;
pub mod reverse;
pub mod timetravel;
pub mod validation;

pub use auth::{AuthParams, AuthTemplate};
pub use bus::{Bus, Endpoint, Envelope};
pub use compilers::{
    emit_external_run_payload, external_run_intent, pre_substitute, ExternalRunIntent, Lang,
    PreSubstitute,
};
pub use danger::{
    audit_execution, draft_risk, execute_destroy, verify_commitment, Commitment,
    CommitmentModality, DangerAudit, DangerAuthorization, DangerExecuteCtx, DangerRequest,
    DangerTarget, RiskReport,
};
pub use event::{record_event, refuse_instruction_if_event_only, EventReceipt};
pub use hlc::{HlcHub, HlcStamp};
pub use query::{query_log, LogHit};
pub use registry::{ContractPolicy, MetaRegistry, ModuleClass, ModuleReg, Zone};
pub use reverse::{
    check_instruction_pairs, check_log_reversibility, pair_well_formed, ReverseReport,
};
pub use timetravel::{
    assert_instruction_rebuild, assert_restore_fails_after_tamper, copy_workspace_at,
    reconstruct_at, tamper_instruction, TamperSide,
};
pub use validation::{validate_engine, validate_log, ValidationReport};

use crate::capability::Caps;
use crate::monitor::EventKind;
use std::path::{Path, PathBuf};

/// Kernel 运行时：元层服务；受保护世界 Engine 由调用方持有（Log≠FS）。
pub struct Kernel {
    pub registry: MetaRegistry,
    pub hlc: HlcHub,
    pub bus: Bus,
    pub auth: AuthTemplate,
    pub log_root: PathBuf,
}

impl Kernel {
    pub fn open(log_root: impl AsRef<Path>, node_id: impl Into<String>) -> Self {
        Self {
            registry: MetaRegistry::bootstrap(),
            hlc: HlcHub::new(node_id),
            bus: Bus::new(),
            auth: AuthTemplate::new(),
            log_root: log_root.as_ref().to_path_buf(),
        }
    }

    pub fn log_root(&self) -> &Path {
        &self.log_root
    }

    pub fn registry(&self) -> &MetaRegistry {
        &self.registry
    }

    pub fn admit(&self, caps: &Caps, params: &AuthParams) -> std::io::Result<()> {
        self.auth.admit(caps, params)
    }

    /// 危险销毁：步骤 2 风险清单（ADR-0034）；不含待毁正文。
    pub fn danger_risk(&self, request: &DangerRequest) -> RiskReport {
        let _ = self;
        draft_risk(request)
    }

    /// 危险销毁：步骤 4 验证承诺绑定。
    pub fn danger_verify(
        &mut self,
        request: &DangerRequest,
        risk: &RiskReport,
        commitment: &Commitment,
    ) -> std::io::Result<DangerAuthorization> {
        let mut auth = verify_commitment(request, risk, commitment, None)?;
        auth.hlc = Some(self.hlc.tick());
        Ok(auth)
    }

    /// 危险销毁：步骤 5 审计留痕（无残骸）；记 outbound event。
    pub fn danger_audit_emit(
        &mut self,
        auth: &DangerAuthorization,
        ok: bool,
        note: &str,
    ) -> std::io::Result<(DangerAudit, EventReceipt)> {
        let audit = audit_execution(auth, ok, note, None);
        let receipt = self.emit_event(
            "kernel",
            EventKind::Outbound,
            "danger/audit",
            &audit.wire_payload(),
        )?;
        Ok((audit, receipt))
    }

    /// 危险销毁：步骤 5 执行 + 审计（ADR-0034）。审计不含残骸。
    pub fn danger_execute(
        &mut self,
        auth: &DangerAuthorization,
        ctx: &DangerExecuteCtx<'_>,
    ) -> std::io::Result<(DangerAudit, EventReceipt)> {
        // HistoryRange 默认用 Kernel log_root（若调用方未填）
        let log_owned = self.log_root.clone();
        let ctx = DangerExecuteCtx {
            workspace_root: ctx.workspace_root,
            object_path: ctx.object_path,
            log_root: ctx.log_root.or(Some(log_owned.as_path())),
        };
        match execute_destroy(auth, &ctx) {
            Ok(()) => self.danger_audit_emit(auth, true, "destroyed"),
            Err(e) => {
                let _ = self.danger_audit_emit(auth, false, "execute_failed");
                Err(e)
            }
        }
    }

    /// go/py/ts 外部 run：只记账，不 exec 宿主（0033）。
    pub fn emit_external_run(
        &mut self,
        intent: &ExternalRunIntent,
    ) -> std::io::Result<EventReceipt> {
        self.emit_event(
            "emitter",
            EventKind::External,
            "compiler/external_run",
            &emit_external_run_payload(intent),
        )
    }

    pub fn tick(&mut self) -> HlcStamp {
        self.hlc.tick()
    }

    /// Protected 才允许 instruction；External 拒。
    pub fn gate_instruction(&self, source_id: &str) -> std::io::Result<()> {
        refuse_instruction_if_event_only(&self.registry, source_id)
    }

    /// 任意已注册源打 event（External 契约下的必经动作）。
    pub fn emit_event(
        &mut self,
        source_id: &str,
        kind: EventKind,
        contract: &str,
        payload: &str,
    ) -> std::io::Result<EventReceipt> {
        record_event(
            &self.log_root,
            &mut self.hlc,
            &self.registry,
            source_id,
            kind,
            contract,
            payload,
        )
    }

    pub fn validate(&self) -> std::io::Result<ValidationReport> {
        validate_log(&self.log_root, None)
    }

    /// 扫 Kernel log：哪条 seq/kind 的 payload 含关键词（A/B 轻量历史问询）。
    pub fn query_log(
        &self,
        needle: &str,
        from_seq: Option<u64>,
        to_seq: Option<u64>,
    ) -> std::io::Result<Vec<LogHit>> {
        query_log(&self.log_root, needle, from_seq, to_seq)
    }

    /// 指令级重构（forward 流）；可选截断到 seq。
    pub fn reconstruct_at(
        &self,
        through_seq: Option<u64>,
    ) -> std::io::Result<std::collections::BTreeMap<String, Vec<u8>>> {
        reconstruct_at(&self.log_root, through_seq)
    }

    /// 拉取某时间点并复制出工作区。
    pub fn copy_workspace_at(
        &self,
        through_seq: Option<u64>,
        dest: impl AsRef<Path>,
    ) -> std::io::Result<u64> {
        copy_workspace_at(&self.log_root, through_seq, dest)
    }

    pub fn assert_instruction_rebuild(
        &self,
        workspace: &crate::fs_workspace::FsWorkspace,
    ) -> std::io::Result<()> {
        assert_instruction_rebuild(&self.log_root, workspace)
    }

    pub fn register_protected(
        &mut self,
        id: impl Into<String>,
        endpoint: Endpoint,
        caps: Vec<crate::capability::Capability>,
        notes: impl Into<String>,
    ) -> std::io::Result<()> {
        self.registry.register_protected(id, endpoint, caps, notes)
    }

    pub fn register_external(
        &mut self,
        id: impl Into<String>,
        endpoint: Endpoint,
        caps: Vec<crate::capability::Capability>,
        notes: impl Into<String>,
    ) -> std::io::Result<()> {
        self.registry.register_external(id, endpoint, caps, notes)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::capability::{Capability, PermissionId};
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    fn temp_log() -> PathBuf {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        std::env::temp_dir().join(format!("reassay-klog-{nanos}-{seq}"))
    }

    #[test]
    fn green_kernel_zones_emit_and_gate() {
        let log_root = temp_log();
        let mut k = Kernel::open(&log_root, "test-node");
        assert!(k.registry.protected().count() >= 6); // fs+sql+4 compilers
        assert_eq!(k.registry.external().count(), 2);
        assert!(k.gate_instruction("fs").is_ok());
        assert!(k.gate_instruction("emitter").is_err());
        let r = k
            .emit_event("emitter", EventKind::External, "ext/ping", "ok")
            .unwrap();
        assert!(r.seq >= 1);
        let v = k.validate().unwrap();
        assert!(v.pairs.ok);
        let caps = Caps::with(vec![Capability::Fs]);
        assert!(k
            .admit(
                &caps,
                &AuthParams::new(
                    PermissionId::new("local").unwrap(),
                    vec![Capability::Fs],
                    "/"
                )
            )
            .is_ok());
        let _ = std::fs::remove_dir_all(log_root);
    }

    #[test]
    fn green_danger_execute_and_external_run() {
        let log_root = temp_log();
        let ws = temp_log();
        std::fs::create_dir_all(&ws).unwrap();
        std::fs::write(ws.join("gone.txt"), b"x").unwrap();
        let mut k = Kernel::open(&log_root, "test-node");
        let req = DangerRequest {
            target: DangerTarget::Workspace { id: "demo".into() },
            requester: PermissionId::new("local").unwrap(),
            reason: "test".into(),
        };
        let risk = k.danger_risk(&req);
        let commitment = Commitment {
            modality: CommitmentModality::Typing,
            utterance_digest: "digest".into(),
            bound_target_wire: risk.target_wire.clone(),
            bound_summary_hash: risk.summary_hash.clone(),
            expires_unix: u64::MAX / 2,
        };
        let auth = k.danger_verify(&req, &risk, &commitment).unwrap();
        let (audit, _) = k
            .danger_execute(
                &auth,
                &DangerExecuteCtx {
                    workspace_root: Some(&ws),
                    object_path: None,
                    log_root: None,
                },
            )
            .unwrap();
        assert!(audit.ok);
        assert!(!ws.join("gone.txt").exists());

        let p = pre_substitute(Lang::Go, "m.go", "package main", true, &[]).unwrap();
        let intent = p.external_run.expect("go external run");
        let receipt = k.emit_external_run(&intent).unwrap();
        assert!(receipt.seq >= 1);
        let _ = std::fs::remove_dir_all(log_root);
        let _ = std::fs::remove_dir_all(ws);
    }

    static NEXT: AtomicU64 = AtomicU64::new(0);
}
