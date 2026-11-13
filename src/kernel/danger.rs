//! 危险操作授权（ADR-0034）：销毁 Workspace / 历史范围 / 数据对象的五步门。
//! 审计留痕**不得**包含被销毁内容。

use crate::capability::PermissionId;
use crate::kernel::hlc::HlcStamp;
use std::fs;
use std::io;
use std::path::Path;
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
            vec![
                format!("workspace subtree {id}"),
                "workspace state log".into(),
            ],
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

/// 步骤 5 执行上下文：宿主提供路径；审计仍不含残骸字节。
#[derive(Debug, Clone)]
pub struct DangerExecuteCtx<'a> {
    /// Workspace 根目录（`DangerTarget::Workspace`）。
    pub workspace_root: Option<&'a Path>,
    /// 数据对象文件路径（`DangerTarget::DataObject`，kind=fs 时）。
    pub object_path: Option<&'a Path>,
    /// Kernel / Monitor log 根（`HistoryRange`：截断 events.jsonl）。
    pub log_root: Option<&'a Path>,
}

/// 实际销毁（须已 `verify_commitment`）。不把被毁内容写入审计。
pub fn execute_destroy(auth: &DangerAuthorization, ctx: &DangerExecuteCtx<'_>) -> io::Result<()> {
    match &auth.request.target {
        DangerTarget::Workspace { .. } => {
            let root = ctx.workspace_root.ok_or_else(|| {
                io::Error::new(io::ErrorKind::InvalidInput, "workspace_root required")
            })?;
            wipe_dir_contents(root)?;
            Ok(())
        }
        DangerTarget::DataObject { kind, .. } => {
            if kind != "fs" {
                return Err(io::Error::new(
                    io::ErrorKind::Unsupported,
                    "only fs data objects are wipeable here",
                ));
            }
            let path = ctx.object_path.ok_or_else(|| {
                io::Error::new(io::ErrorKind::InvalidInput, "object_path required")
            })?;
            if path.exists() {
                if path.is_dir() {
                    fs::remove_dir_all(path)?;
                } else {
                    fs::remove_file(path)?;
                }
            }
            Ok(())
        }
        DangerTarget::HistoryRange { from_seq, to_seq } => {
            let log_root = ctx
                .log_root
                .ok_or_else(|| io::Error::new(io::ErrorKind::InvalidInput, "log_root required"))?;
            seal_history_range(log_root, *from_seq, *to_seq)
        }
    }
}

fn wipe_dir_contents(root: &Path) -> io::Result<()> {
    if !root.exists() {
        return Ok(());
    }
    if !root.is_dir() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "workspace_root must be a directory",
        ));
    }
    for entry in fs::read_dir(root)? {
        let entry = entry?;
        let path = entry.path();
        let meta = entry.file_type()?;
        if meta.is_dir() {
            fs::remove_dir_all(&path)?;
        } else {
            fs::remove_file(&path)?;
        }
    }
    Ok(())
}

/// 保留 `seq < from_seq` 的行；`from_seq..=to_seq` 销毁；其后行亦丢弃（范围后不可再续链）。
fn seal_history_range(log_root: &Path, from_seq: u64, to_seq: u64) -> io::Result<()> {
    if from_seq == 0 || to_seq < from_seq {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "invalid history range",
        ));
    }
    let path = log_root.join("events.jsonl");
    if !path.exists() {
        return Ok(());
    }
    let raw = fs::read_to_string(&path)?;
    let mut kept = String::new();
    for line in raw.lines() {
        if line.trim().is_empty() {
            continue;
        }
        let seq = line
            .split('\t')
            .next()
            .and_then(|s| s.parse::<u64>().ok())
            .ok_or_else(|| io::Error::new(io::ErrorKind::InvalidData, "bad log seq"))?;
        if seq < from_seq {
            kept.push_str(line);
            kept.push('\n');
        } else if seq <= to_seq {
            // destroyed — omit (no payload leakage into audit)
            continue;
        } else {
            // after sealed range: drop to avoid dangling prevHash links
            continue;
        }
    }
    fs::write(&path, kept)?;
    Ok(())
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

    #[test]
    fn green_execute_wipes_workspace_without_payload_in_audit() {
        let dir = std::env::temp_dir().join(format!(
            "reassay-danger-wipe-{}-{}",
            std::process::id(),
            now_unix()
        ));
        fs::create_dir_all(&dir).unwrap();
        fs::write(dir.join("secret.txt"), b"TOPSECRET").unwrap();
        let req = sample_request();
        let risk = draft_risk(&req);
        let commitment = Commitment {
            modality: CommitmentModality::Typing,
            utterance_digest: digest_hex(&["I authorize destroy", &risk.target_wire]),
            bound_target_wire: risk.target_wire.clone(),
            bound_summary_hash: risk.summary_hash.clone(),
            expires_unix: now_unix() + 600,
        };
        let auth = verify_commitment(&req, &risk, &commitment, None).unwrap();
        execute_destroy(
            &auth,
            &DangerExecuteCtx {
                workspace_root: Some(&dir),
                object_path: None,
                log_root: None,
            },
        )
        .unwrap();
        assert!(!dir.join("secret.txt").exists());
        let audit = audit_execution(&auth, true, "destroyed", None);
        assert!(!audit.wire_payload().contains("TOPSECRET"));
        let _ = fs::remove_dir_all(dir);
    }
}
