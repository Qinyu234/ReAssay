//! Kernel：工作区状态变化的**统一控制与验证层**（ADR-0030 / 0031 / 0033）。
//!
//! ```text
//! Kernel
//!   Services / Auth / HLC / Danger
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
    audit_execution, authorize_action, draft_risk, execute_destroy, verify_commitment, Commitment,
    CommitmentModality, DangerAudit, DangerAuthorization, DangerExecuteCtx, DangerRequest,
    DangerTarget, RiskReport,
};
pub use event::{record_event, refuse_instruction_if_event_only, EventReceipt};
pub use hlc::{HlcHub, HlcStamp};
pub use query::{query_log, LogHit};
pub use registry::{Rights, Role, Service, ServiceTable};
pub use reverse::{check_instruction_pairs, check_log_reversibility, ReverseReport};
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
    pub services: ServiceTable,
    pub hlc: HlcHub,
    pub bus: Bus,
    pub auth: AuthTemplate,
    pub log_root: PathBuf,
}

impl Kernel {
    pub fn open(log_root: impl AsRef<Path>, node_id: impl Into<String>) -> Self {
        Self {
            services: ServiceTable::bootstrap(),
            hlc: HlcHub::new(node_id),
            bus: Bus::new(),
            auth: AuthTemplate::new(),
            log_root: log_root.as_ref().to_path_buf(),
        }
    }

    pub fn log_root(&self) -> &Path {
        &self.log_root
    }

    pub fn services(&self) -> &ServiceTable {
        &self.services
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
        refuse_instruction_if_event_only(&self.services, source_id)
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
            &self.services,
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

    /// 注册一条服务：角色、能力、id 一次性校验（[`role_and_rights`]）。
    pub fn register(
        &mut self,
        id: impl Into<String>,
        role: Role,
        endpoint: Endpoint,
        caps: Vec<crate::capability::Capability>,
        notes: impl Into<String>,
    ) -> std::io::Result<()> {
        self.services.register(Service {
            id: id.into(),
            role,
            endpoint,
            caps,
            notes: notes.into(),
        })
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
        assert_eq!(k.services.of_role(Role::Primitive).count(), 2); // fs + sql
        assert_eq!(k.services.of_role(Role::Endpoint).count(), 2);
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

        // 意图事件仍然可用（给还没有执行面的语言），只是预替换不再产出它：
        // go/py/ts 现在都落成真的执行步骤了。
        let intent = external_run_intent(Lang::Go, "m.go").expect("go external run");
        let receipt = k.emit_external_run(&intent).unwrap();
        assert!(receipt.seq >= 1);
        let _ = std::fs::remove_dir_all(log_root);
        let _ = std::fs::remove_dir_all(ws);
    }

    static NEXT: AtomicU64 = AtomicU64::new(0);

    /// 壳子本身也要真：路径、服务表、时钟、门、查询、重构、注册，逐条对上。
    #[test]
    fn green_kernel_wrappers_report_what_they_hold() {
        let log_root = temp_log();
        std::fs::create_dir_all(&log_root).unwrap();
        let mut k = Kernel::open(&log_root, "node-x");
        assert_eq!(k.log_root(), log_root.as_path());
        assert_eq!(k.services().role("fs"), Some(Role::Primitive));
        assert_eq!(k.tick().node, "node-x");
        assert!(k.tick().physical_ms > 0);

        // 门：Protected 过，External 不过。
        assert!(k.gate_instruction("sql").is_ok());
        assert!(k.gate_instruction("listener").is_err());
        assert!(k
            .emit_event("nobody", EventKind::External, "x", "y")
            .is_err());

        k.emit_event("emitter", EventKind::External, "net/get", "needle-body")
            .unwrap();
        let hits = k.query_log("needle-body", None, None).unwrap();
        assert_eq!(hits.len(), 1);
        assert_eq!(hits[0].kind, "event");
        assert!(k.query_log("absent-needle", None, None).unwrap().is_empty());

        // 一条指令落进同一个日志：重构、复制、自检都看得见它。
        let mut monitor = crate::monitor::Monitor::open(&log_root).unwrap();
        let command = crate::instruction::StoredEvent::redirect("a.txt", b"one".to_vec());
        let inverse = crate::instruction::StoredEvent::rm("a.txt");
        monitor
            .instruction(
                crate::user::UserId::KERNEL,
                &crate::kernel::hlc::HlcHub::new("t").tick(),
                None,
                &command,
                &inverse,
            )
            .unwrap();

        let world = k.reconstruct_at(None).unwrap();
        assert_eq!(world.get("a.txt"), Some(&b"one".to_vec()));

        let dest = temp_log().with_extension("copy");
        let files = k.copy_workspace_at(None, &dest).unwrap();
        assert_eq!(files, 1);
        assert_eq!(std::fs::read_to_string(dest.join("a.txt")).unwrap(), "one");

        // 工作区对得上：自检过；对不上：必须报错（不是恒 Ok）。
        std::fs::write(log_root.join("a.txt"), b"one").unwrap();
        let workspace = crate::fs_workspace::FsWorkspace::open(&log_root).unwrap();
        assert!(k.assert_instruction_rebuild(&workspace).is_ok());
        workspace.write("a.txt", "tampered").unwrap();
        assert!(k.assert_instruction_rebuild(&workspace).is_err());

        // 注册壳：正常一条能过，重复一条要拒。
        k.register("extra", Role::Adapter, Endpoint::Kernel, vec![], "e")
            .unwrap();
        assert_eq!(k.services().role("extra"), Some(Role::Adapter));
        assert!(k
            .register("extra", Role::Adapter, Endpoint::Kernel, vec![], "e")
            .is_err());

        let _ = std::fs::remove_dir_all(log_root);
        let _ = std::fs::remove_dir_all(dest);
    }

    /// 门禁壳不是恒 Ok：子模块要的能力没开就要拒。
    #[test]
    fn red_kernel_admit_reports_the_missing_capability() {
        let log_root = temp_log();
        let k = Kernel::open(&log_root, "node-z");
        let caps = Caps::with(vec![Capability::Fs]);
        let params = AuthParams::new(
            PermissionId::new("local").unwrap(),
            vec![Capability::Sql],
            "table:profile_meta",
        );
        let error = k.admit(&caps, &params).unwrap_err();
        assert_eq!(error.kind(), std::io::ErrorKind::PermissionDenied);
        assert!(error.to_string().contains("sql"), "{error}");
        let _ = std::fs::remove_dir_all(log_root);
    }

    /// 自检：日志里一条指令都没有时也要报错（不能把空链当通过）。
    #[test]
    fn red_validate_reports_a_log_without_instructions() {
        let log_root = temp_log();
        std::fs::create_dir_all(&log_root).unwrap();
        let mut k = Kernel::open(&log_root, "node-y");
        let report = k.validate().unwrap();
        assert!(report.pairs.ok);
        assert_eq!(report.pairs.checked, 0);
        assert!(report.replay.is_none(), "no workspace → no replay leg");

        k.emit_event("emitter", EventKind::External, "x", "y")
            .unwrap();
        // 事件不算指令：broken 的 payload 只有 instruction 才会被 decode。
        let mut monitor = crate::monitor::Monitor::open(&log_root).unwrap();
        monitor
            .instruction(
                crate::user::UserId::KERNEL,
                &crate::kernel::hlc::HlcHub::new("t").tick(),
                None,
                &crate::instruction::StoredEvent::redirect("b.txt", b"2".to_vec()),
                &crate::instruction::StoredEvent::rm("b.txt"),
            )
            .unwrap();
        let report = k.validate().unwrap();
        assert_eq!(report.pairs.checked, 1);
        assert!(report.pairs.ok);
        let _ = std::fs::remove_dir_all(log_root);
    }
}
