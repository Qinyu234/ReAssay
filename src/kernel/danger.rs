//! 危险操作授权（ADR-0034）：销毁 Workspace / 历史范围 / 数据对象的五步门。
//! 审计留痕**不得**包含被销毁内容。

use crate::capability::PermissionId;
use crate::kernel::hlc::HlcStamp;
use std::io;
use std::time::{SystemTime, UNIX_EPOCH};

/// 销毁目标。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum DangerTarget {
    Workspace { id: String },
    HistoryRange { from_seq: u64, to_seq: u64 },
    DataObject { kind: String, key: String },
}

impl DangerTarget {
    pub fn wire(&self) -> String {
        match self {
            Self::Workspace { id } => format!("workspace:{id}"),
            Self::HistoryRange { from_seq, to_seq } => {
                format!("history:{from_seq}..{to_seq}")
            }
            Self::DataObject { kind, key } => format!("object:{kind}:{key}"),
        }
    }
}

/// 步骤 1：提出请求。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DangerRequest {
    pub target: DangerTarget,
    pub requester: PermissionId,
    pub reason: String,
}

/// 步骤 2：风险展示（不含待毁正文）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RiskReport {
    pub target_wire: String,
    pub impact_scope: Vec<String>,
    pub unrecoverable: Vec<String>,
    pub related_workspaces: Vec<String>,
    pub dependencies: Vec<String>,
    /// 风险清单稳定摘要（审计用；非内容本身）。
    pub summary_hash: String,
}

/// 承诺模态。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CommitmentModality {
    Voice,
    Handwriting,
    Typing,
}

impl CommitmentModality {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Voice => "voice",
            Self::Handwriting => "handwriting",
            Self::Typing => "typing",
        }
    }
}

/// 步骤 3：主动承诺（宿主采集后交给 Kernel）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Commitment {
    pub modality: CommitmentModality,
    /// 用户明确授权语句的指纹/摘要——**不是**销毁对象正文。
    pub utterance_digest: String,
    pub bound_target_wire: String,
    pub bound_summary_hash: String,
    /// Unix 秒；过期拒。
    pub expires_unix: u64,
}

/// 步骤 4 通过后的绑定授权。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DangerAuthorization {
    pub request: DangerRequest,
    pub risk: RiskReport,
    pub commitment: Commitment,
    pub verified_at_unix: u64,
    pub hlc: Option<HlcStamp>,
}

/// 步骤 5：执行审计（无被销毁内容）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DangerAudit {
    pub target_wire: String,
    pub summary_hash: String,
    pub modality: String,
    pub requester: String,
    pub verified_at_unix: u64,
    pub executed_at_unix: u64,
    pub ok: bool,
    pub note: String,
}

impl DangerAudit {
    /// 审计 payload：明确不含残骸字段。
    pub fn wire_payload(&self) -> String {
        format!(
            "danger_audit\ttarget={}\thash={}\tmodality={}\trequester={}\tverified={}\texecuted={}\tok={}\tnote={}",
            escape(&self.target_wire),
            escape(&self.summary_hash),
            escape(&self.modality),
            escape(&self.requester),
            self.verified_at_unix,
            self.executed_at_unix,
            self.ok,
            escape(&self.note)
        )
    }
}

fn escape(s: &str) -> String {
    s.replace('\\', "\\\\")
        .replace('\t', "\\t")
        .replace('\n', "\\n")
}

fn now_unix() -> u64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_secs())
        .unwrap_or(0)
}

fn digest_hex(parts: &[&str]) -> String {
    // 稳定短摘要：FNV-1a 64 → hex（无额外依赖）。
    let mut hash: u64 = 0xcbf29ce484222325;
    for p in parts {
        for b in p.as_bytes() {
            hash ^= u64::from(*b);
            hash = hash.wrapping_mul(0x100000001b3);
        }
        hash ^= 0xff;
        hash = hash.wrapping_mul(0x100000001b3);
    }
    format!("{hash:016x}")
}

/// 由请求草拟风险清单（调用方可再充实关联/依赖）。
pub fn draft_risk(request: &DangerRequest) -> RiskReport {
    let target_wire = request.target.wire();
    let (impact, unrecoverable, related, deps) = match &request.target {
        DangerTarget::Workspace { id } => (
            vec![format!("workspace subtree {id}"), "workspace state log".into()],
            vec![
                "workspace file bytes".into(),
                "workspace instruction history".into(),
            ],
            vec![id.clone()],
            vec!["sessions under workspace".into()],
        ),
        DangerTarget::HistoryRange { from_seq, to_seq } => (
            vec![format!("log seq {from_seq}..{to_seq}")],
            vec!["instruction/event rows in range".into()],
            Vec::new(),
            vec!["rebuild/timetravel across range".into()],
        ),
        DangerTarget::DataObject { kind, key } => (
            vec![format!("{kind} object {key}")],
            vec![format!("{kind} payload at {key}")],
            Vec::new(),
            Vec::new(),
        ),
    };
    let summary_hash = digest_hex(&[
        &target_wire,
        &impact.join(";"),
        &unrecoverable.join(";"),
        &related.join(";"),
        &deps.join(";"),
        &request.reason,
    ]);
    RiskReport {
        target_wire,
        impact_scope: impact,
        unrecoverable,
        related_workspaces: related,
        dependencies: deps,
        summary_hash,
    }
}

/// 步骤 4：验证承诺与请求/风险绑定。
pub fn verify_commitment(
    request: &DangerRequest,
    risk: &RiskReport,
    commitment: &Commitment,
    now: Option<u64>,
) -> io::Result<DangerAuthorization> {
    let now = now.unwrap_or_else(now_unix);
    if commitment.utterance_digest.is_empty() {
        return Err(denied("commitment utterance_digest required"));
    }
    if commitment.bound_target_wire != risk.target_wire
        || commitment.bound_target_wire != request.target.wire()
    {
        return Err(denied("commitment target mismatch"));
    }
    if commitment.bound_summary_hash != risk.summary_hash {
        return Err(denied("commitment risk summary mismatch"));
    }
    if now > commitment.expires_unix {
        return Err(denied("commitment expired"));
    }
    if request.requester.value.is_empty() {
        return Err(denied("requester permission_id required"));
    }
    Ok(DangerAuthorization {
        request: request.clone(),
        risk: risk.clone(),
        commitment: commitment.clone(),
        verified_at_unix: now,
        hlc: None,
    })
}

/// 步骤 5：在已验证授权下生成执行审计（不含残骸）。
pub fn audit_execution(
    auth: &DangerAuthorization,
    ok: bool,
    note: impl Into<String>,
    now: Option<u64>,
) -> DangerAudit {
    let now = now.unwrap_or_else(now_unix);
    DangerAudit {
        target_wire: auth.risk.target_wire.clone(),
        summary_hash: auth.risk.summary_hash.clone(),
        modality: auth.commitment.modality.as_str().to_string(),
        requester: auth.request.requester.wire(),
        verified_at_unix: auth.verified_at_unix,
        executed_at_unix: now,
        ok,
        note: note.into(),
    }
}

fn denied(msg: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::PermissionDenied, msg)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sample_request() -> DangerRequest {
        DangerRequest {
            target: DangerTarget::Workspace {
                id: "Euler_6".into(),
            },
            requester: PermissionId::new("local").unwrap(),
            reason: "purge demo".into(),
        }
    }

    #[test]
    fn green_five_step_typing_commit() {
        let req = sample_request();
        let risk = draft_risk(&req);
        assert!(!risk.unrecoverable.is_empty());
        assert!(!risk.summary_hash.is_empty());

        let commitment = Commitment {
            modality: CommitmentModality::Typing,
            utterance_digest: digest_hex(&["I authorize destroy", &risk.target_wire]),
            bound_target_wire: risk.target_wire.clone(),
            bound_summary_hash: risk.summary_hash.clone(),
            expires_unix: now_unix() + 600,
        };
        let auth = verify_commitment(&req, &risk, &commitment, None).unwrap();
        let audit = audit_execution(&auth, true, "destroyed", None);
        let payload = audit.wire_payload();
        assert!(payload.contains("danger_audit"));
        assert!(payload.contains("workspace:Euler_6"));
        // 审计不得夹带「待毁正文」字段名约定
        assert!(!payload.contains("payload="));
        assert!(!payload.contains("body="));
        assert!(!payload.contains("bytes="));
    }

    #[test]
    fn red_expired_or_mismatched_commitment() {
        let req = sample_request();
        let risk = draft_risk(&req);
        let mut bad = Commitment {
            modality: CommitmentModality::Voice,
            utterance_digest: "x".into(),
            bound_target_wire: risk.target_wire.clone(),
            bound_summary_hash: risk.summary_hash.clone(),
            expires_unix: 1,
        };
        assert!(verify_commitment(&req, &risk, &bad, Some(100)).is_err());
        bad.expires_unix = 10_000;
        bad.bound_summary_hash = "nope".into();
        assert!(verify_commitment(&req, &risk, &bad, Some(100)).is_err());
    }
}
