//! 危险操作授权（ADR-0034）：销毁 Workspace / 历史范围 / 数据对象的五步门。
//! 审计留痕**不得**包含被销毁内容。

use crate::capability::PermissionId;
use crate::kernel::hlc::HlcStamp;
use std::fs;
use std::io;
use std::path::Path;
use std::time::{SystemTime, UNIX_EPOCH};

/// 危险授权目标。
///
/// 前三种是**对象**（能指到一个东西）；`Action` 是**动作**（指不到东西，
/// 比如 `vacuum`、`git push`）——这类没有路径可绑，只能绑动词 + 实参。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum DangerTarget {
    Workspace {
        id: String,
    },
    HistoryRange {
        from_seq: u64,
        to_seq: u64,
    },
    DataObject {
        kind: String,
        key: String,
    },
    /// 动作目标：审计里只留实参摘要，不留实参原文。
    Action {
        verb: String,
        args: Vec<String>,
    },
}

impl DangerTarget {
    pub fn wire(&self) -> String {
        match self {
            Self::Workspace { id } => format!("workspace:{id}"),
            Self::HistoryRange { from_seq, to_seq } => {
                format!("history:{from_seq}..{to_seq}")
            }
            Self::DataObject { kind, key } => format!("object:{kind}:{key}"),
            // 实参走摘要：审计不得夹带原文（可能含路径、引用名、令牌）。
            Self::Action { verb, args } => {
                let refs: Vec<&str> = args.iter().map(String::as_str).collect();
                format!("action:{verb}#{}", digest_hex(&refs))
            }
        }
    }

    /// 人看的形态（含实参原文）——只用于风险清单展示，不落盘。
    pub fn display(&self) -> String {
        match self {
            Self::Action { verb, args } if args.is_empty() => format!("action {verb}"),
            Self::Action { verb, args } => format!("action {verb} {}", args.join(" ")),
            other => other.wire(),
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
        DangerTarget::Action { .. } => (
            vec![request.target.display()],
            vec!["no inverse: the action cannot be undone after it runs".into()],
            Vec::new(),
            vec!["files reachable from the action's arguments".into()],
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
        // 动作没有通用执行体：授权通过后由动作自己的持有者执行，
        // 执行前用 `authorize_action` 自查这张授权是否正好覆盖它。
        DangerTarget::Action { .. } => Err(io::Error::new(
            io::ErrorKind::Unsupported,
            "action targets have no generic executor: call authorize_action, then let the action run",
        )),
    }
}

/// 动作执行前自查：这张授权是否**正好**覆盖这次动作。
///
/// 动词与实参全等比较，不做前缀/通配。对象类目标一律不匹配。
pub fn authorize_action(auth: &DangerAuthorization, verb: &str, args: &[String]) -> io::Result<()> {
    match &auth.request.target {
        DangerTarget::Action {
            verb: bound_verb,
            args: bound_args,
        } if bound_verb == verb && bound_args.as_slice() == args => Ok(()),
        DangerTarget::Action { .. } => Err(denied("authorization does not cover this action")),
        _ => Err(denied("authorization target is not an action")),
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
        // 范围内销毁、范围之后丢弃：两者都不写回（范围后的 prevHash 会断，
        // 不能续链），所以只有「prefix」这一条活分支。
        if seq < from_seq {
            kept.push_str(line);
            kept.push('\n');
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

    fn action_auth(verb: &str, args: &[&str]) -> DangerAuthorization {
        let request = DangerRequest {
            target: DangerTarget::Action {
                verb: verb.to_string(),
                args: args.iter().map(|a| a.to_string()).collect(),
            },
            requester: PermissionId::new("local").unwrap(),
            reason: "gc demo".into(),
        };
        let risk = draft_risk(&request);
        let commitment = Commitment {
            modality: CommitmentModality::Typing,
            utterance_digest: digest_hex(&["I authorize action", &risk.target_wire]),
            bound_target_wire: risk.target_wire.clone(),
            bound_summary_hash: risk.summary_hash.clone(),
            expires_unix: now_unix() + 600,
        };
        verify_commitment(&request, &risk, &commitment, None).unwrap()
    }

    #[test]
    fn green_action_target_binds_verb_and_args() {
        let auth = action_auth("vacuum", &["data/sql"]);
        assert!(authorize_action(&auth, "vacuum", &["data/sql".to_string()]).is_ok());
        // 人看得到实参，落盘看不到
        assert!(auth.request.target.display().contains("data/sql"));
        assert!(!auth.request.target.wire().contains("data/sql"));
        assert!(auth.risk.unrecoverable[0].contains("no inverse"));
    }

    #[test]
    fn red_action_authorization_is_exact() {
        let auth = action_auth("vacuum", &["data/sql"]);
        assert!(authorize_action(&auth, "vacuum", &[]).is_err());
        assert!(authorize_action(&auth, "git", &["vacuum".to_string()]).is_err());
        assert!(authorize_action(
            &auth,
            "vacuum",
            &["data/sql".to_string(), "extra".to_string()]
        )
        .is_err());
        // 顺序也绑：换序即另一次动作
        assert!(
            authorize_action(&auth, "vacuum", &["sql".to_string(), "data".to_string()]).is_err()
        );
    }

    #[test]
    fn red_object_target_never_authorizes_an_action() {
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
        assert!(authorize_action(&auth, "vacuum", &[]).is_err());
    }

    #[test]
    fn red_action_target_has_no_generic_executor() {
        let auth = action_auth("vacuum", &[]);
        let err = execute_destroy(
            &auth,
            &DangerExecuteCtx {
                workspace_root: None,
                object_path: None,
                log_root: None,
            },
        )
        .unwrap_err();
        assert_eq!(err.kind(), io::ErrorKind::Unsupported);
        assert!(err.to_string().contains("authorize_action"));
    }

    /// 任意目标的授权：五步里的前四步只认「承诺绑定的是这份风险清单」。
    fn auth_for(target: DangerTarget) -> DangerAuthorization {
        let request = DangerRequest {
            target,
            requester: PermissionId::new("local").unwrap(),
            reason: "test".into(),
        };
        let risk = draft_risk(&request);
        let commitment = Commitment {
            modality: CommitmentModality::Typing,
            utterance_digest: digest_hex(&["I authorize destroy", &risk.target_wire]),
            bound_target_wire: risk.target_wire.clone(),
            bound_summary_hash: risk.summary_hash.clone(),
            expires_unix: now_unix() + 600,
        };
        verify_commitment(&request, &risk, &commitment, None).unwrap()
    }

    fn temp_root(label: &str) -> std::path::PathBuf {
        let dir = std::env::temp_dir().join(format!(
            "reassay-danger-{label}-{}-{}",
            std::process::id(),
            now_unix()
        ));
        let _ = fs::remove_dir_all(&dir);
        fs::create_dir_all(&dir).unwrap();
        dir
    }

    /// 数据对象：只有 `fs` 类能在这里毁；文件与目录都清掉，缺路径就报缺。
    #[test]
    fn green_execute_removes_a_data_object() {
        let dir = temp_root("object");
        let file = dir.join("obj.bin");
        fs::write(&file, b"payload").unwrap();
        fn ctx<'a>(object: Option<&'a std::path::Path>) -> DangerExecuteCtx<'a> {
            DangerExecuteCtx {
                workspace_root: None,
                object_path: object,
                log_root: None,
            }
        }

        let auth = auth_for(DangerTarget::DataObject {
            kind: "fs".into(),
            key: "k".into(),
        });
        execute_destroy(&auth, &ctx(Some(file.as_path()))).unwrap();
        assert!(!file.exists());

        // 目录也是 fs 对象：整棵清掉。
        let sub = dir.join("sub");
        fs::create_dir_all(sub.join("deep")).unwrap();
        fs::write(sub.join("deep/x"), b"x").unwrap();
        execute_destroy(&auth, &ctx(Some(sub.as_path()))).unwrap();
        assert!(!sub.exists());

        // 不存在的对象不算错（已经是目标状态）。
        execute_destroy(&auth, &ctx(Some(dir.join("gone").as_path()))).unwrap();
        // 没给路径是调用方的错。
        let err = execute_destroy(&auth, &ctx(None)).unwrap_err();
        assert_eq!(err.kind(), io::ErrorKind::InvalidInput);

        // 非 fs 类：这里的执行体不认。
        let sql = auth_for(DangerTarget::DataObject {
            kind: "sql".into(),
            key: "k".into(),
        });
        let err = execute_destroy(&sql, &ctx(Some(file.as_path()))).unwrap_err();
        assert_eq!(err.kind(), io::ErrorKind::Unsupported);
        let _ = fs::remove_dir_all(dir);
    }

    /// 历史范围：只留 `seq < from_seq`；范围内与其后都丢（后面会断链）。
    /// 非法区间、坏行、缺日志各有各的答案。
    #[test]
    fn green_seal_history_range_keeps_only_the_prefix() {
        let dir = temp_root("history");
        let log = dir.join("events.jsonl");
        fs::write(
            &log,
            b"1\tinstruction\ta\n2\tevent\tb\n3\tevent\tc\n4\tevent\td\n",
        )
        .unwrap();
        fs::write(dir.join("keep.txt"), b"x").unwrap();

        let auth = auth_for(DangerTarget::HistoryRange {
            from_seq: 2,
            to_seq: 3,
        });
        execute_destroy(
            &auth,
            &DangerExecuteCtx {
                workspace_root: None,
                object_path: None,
                log_root: Some(&dir),
            },
        )
        .unwrap();
        assert_eq!(
            fs::read_to_string(&log).unwrap(),
            "1\tinstruction\ta\n",
            "only the prefix before from_seq survives"
        );
        // 别的文件不动：只封这一段历史。
        assert!(dir.join("keep.txt").exists());

        // 反向区间与 0 都是非法区间。
        for (from_seq, to_seq) in [(0u64, 1u64), (3, 2)] {
            let auth = auth_for(DangerTarget::HistoryRange { from_seq, to_seq });
            let err = execute_destroy(
                &auth,
                &DangerExecuteCtx {
                    workspace_root: None,
                    object_path: None,
                    log_root: Some(&dir),
                },
            )
            .unwrap_err();
            assert_eq!(
                err.kind(),
                io::ErrorKind::InvalidInput,
                "{from_seq}..{to_seq}"
            );
        }

        // 没有 events.jsonl：无事可做，不是错误。
        let empty = temp_root("history-empty");
        let auth = auth_for(DangerTarget::HistoryRange {
            from_seq: 1,
            to_seq: 1,
        });
        execute_destroy(
            &auth,
            &DangerExecuteCtx {
                workspace_root: None,
                object_path: None,
                log_root: Some(&empty),
            },
        )
        .unwrap();

        // 坏行（第一列不是 seq）：拒绝，不能猜着裁。
        fs::write(&log, b"nope\tinstruction\ta\n").unwrap();
        let err = execute_destroy(
            &auth,
            &DangerExecuteCtx {
                workspace_root: None,
                object_path: None,
                log_root: Some(&dir),
            },
        )
        .unwrap_err();
        assert_eq!(err.kind(), io::ErrorKind::InvalidData);

        // 没给 log_root 也是调用方的错。
        let err = execute_destroy(
            &auth,
            &DangerExecuteCtx {
                workspace_root: None,
                object_path: None,
                log_root: None,
            },
        )
        .unwrap_err();
        assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
        let _ = fs::remove_dir_all(dir);
        let _ = fs::remove_dir_all(empty);
    }

    /// 工作区目标的两条边界：没给根、根不是目录。
    #[test]
    fn red_workspace_destroy_needs_a_directory() {
        let auth = auth_for(DangerTarget::Workspace { id: "w".into() });
        let err = execute_destroy(
            &auth,
            &DangerExecuteCtx {
                workspace_root: None,
                object_path: None,
                log_root: None,
            },
        )
        .unwrap_err();
        assert_eq!(err.kind(), io::ErrorKind::InvalidInput);

        let dir = temp_root("workspace-file");
        let file = dir.join("not-a-dir");
        fs::write(&file, b"x").unwrap();
        let err = execute_destroy(
            &auth,
            &DangerExecuteCtx {
                workspace_root: Some(&file),
                object_path: None,
                log_root: None,
            },
        )
        .unwrap_err();
        assert_eq!(err.kind(), io::ErrorKind::InvalidInput);

        // 根不存在＝已经是目标状态。
        execute_destroy(
            &auth,
            &DangerExecuteCtx {
                workspace_root: Some(&dir.join("absent")),
                object_path: None,
                log_root: None,
            },
        )
        .unwrap();
        let _ = fs::remove_dir_all(dir);
    }

    /// wire 是落盘的形态（实参走摘要），display 是人看的形态（带原文）。
    #[test]
    fn green_target_wire_and_display_are_two_shapes() {
        let workspace = DangerTarget::Workspace { id: "w".into() };
        assert_eq!(workspace.wire(), "workspace:w");
        assert_eq!(workspace.display(), "workspace:w");

        let history = DangerTarget::HistoryRange {
            from_seq: 2,
            to_seq: 9,
        };
        assert_eq!(history.wire(), "history:2..9");

        let object = DangerTarget::DataObject {
            kind: "fs".into(),
            key: "k".into(),
        };
        assert_eq!(object.wire(), "object:fs:k");

        let action = DangerTarget::Action {
            verb: "vacuum".into(),
            args: vec!["data/sql".into(), "x".into()],
        };
        let wire = action.wire();
        assert!(wire.starts_with("action:vacuum#"), "{wire}");
        assert_eq!(wire.len(), "action:vacuum#".len() + 16, "16 hex chars");
        assert!(!wire.contains("data/sql"), "args must not leak: {wire}");
        assert_eq!(action.display(), "action vacuum data/sql x");

        let bare = DangerTarget::Action {
            verb: "vacuum".into(),
            args: vec![],
        };
        assert_eq!(bare.display(), "action vacuum");
        assert_eq!(bare.wire(), format!("action:vacuum#{}", digest_hex(&[])));
    }

    #[test]
    fn green_modality_names_are_wire_words() {
        assert_eq!(CommitmentModality::Voice.as_str(), "voice");
        assert_eq!(CommitmentModality::Handwriting.as_str(), "handwriting");
        assert_eq!(CommitmentModality::Typing.as_str(), "typing");
    }

    /// 摘要函数是证据的一部分：值变了，库里所有旧审计都对不上。
    #[test]
    fn green_digest_is_fnv_1a_with_the_separator_byte() {
        assert_eq!(digest_hex(&["x"]), "08f1c907b58eba68");
        assert_eq!(digest_hex(&[]), "cbf29ce484222325");
        assert_ne!(digest_hex(&["a", "b"]), digest_hex(&["ab"]));
    }

    /// 审计 payload 字段顺序固定，且只带转义后的文本。
    #[test]
    fn green_audit_payload_has_fixed_fields_and_no_residue() {
        let auth = auth_for(DangerTarget::Workspace { id: "w".into() });
        let audit = audit_execution(&auth, true, "a\tb\nc", Some(1_700_000_000));
        assert_eq!(audit.target_wire, "workspace:w");
        assert_eq!(audit.verified_at_unix, auth.verified_at_unix);
        assert_eq!(audit.executed_at_unix, 1_700_000_000);
        assert!(audit.ok);
        assert_eq!(
            audit.wire_payload(),
            format!(
                "danger_audit\ttarget=workspace:w\thash={}\tmodality=typing\trequester=permission_id=local\tverified={}\texecuted=1700000000\tok=true\tnote=a\\tb\\nc",
                auth.risk.summary_hash, auth.verified_at_unix
            )
        );
    }

    /// 五道拒绝各说各话，且「刚好到期」不算过期。
    #[test]
    fn red_each_commitment_refusal_has_its_reason() {
        let req = sample_request();
        let risk = draft_risk(&req);
        let good = Commitment {
            modality: CommitmentModality::Typing,
            utterance_digest: "d".into(),
            bound_target_wire: risk.target_wire.clone(),
            bound_summary_hash: risk.summary_hash.clone(),
            expires_unix: 1_000,
        };
        let reason = |c: &Commitment, r: &RiskReport, now: u64| {
            verify_commitment(&req, r, c, Some(now))
                .unwrap_err()
                .to_string()
        };

        let mut empty = good.clone();
        empty.utterance_digest.clear();
        assert!(reason(&empty, &risk, 1).contains("utterance_digest"));

        let mut wrong_target = good.clone();
        wrong_target.bound_target_wire = "workspace:other".into();
        assert!(reason(&wrong_target, &risk, 1).contains("target mismatch"));

        let mut wrong_summary = good.clone();
        wrong_summary.bound_summary_hash = "nope".into();
        assert!(reason(&wrong_summary, &risk, 1).contains("risk summary mismatch"));

        assert_eq!(reason(&good, &risk, 1_001), "commitment expired");
        // 到期那一刻仍有效（`>` 不是 `>=`）。
        assert!(verify_commitment(&req, &risk, &good, Some(1_000)).is_ok());

        let empty_requester = DangerRequest {
            requester: PermissionId {
                value: String::new(),
            },
            ..req.clone()
        };
        let error = verify_commitment(&empty_requester, &risk, &good, Some(1))
            .unwrap_err()
            .to_string();
        assert!(error.contains("requester"), "{error}");
    }

    /// 风险清单四类目标各有内容；同一个目标换个理由就是另一份清单。
    #[test]
    fn green_risk_report_covers_every_target() {
        let targets = [
            DangerTarget::Workspace { id: "w".into() },
            DangerTarget::HistoryRange {
                from_seq: 2,
                to_seq: 3,
            },
            DangerTarget::DataObject {
                kind: "fs".into(),
                key: "k".into(),
            },
            DangerTarget::Action {
                verb: "vacuum".into(),
                args: vec!["data/sql".into()],
            },
        ];
        let mut hashes = Vec::new();
        for target in targets {
            let request = DangerRequest {
                target: target.clone(),
                requester: PermissionId::new("local").unwrap(),
                reason: "why".into(),
            };
            let risk = draft_risk(&request);
            assert_eq!(risk.target_wire, target.wire());
            assert!(!risk.impact_scope.is_empty(), "{target:?}");
            assert!(!risk.unrecoverable.is_empty(), "{target:?}");
            assert_eq!(risk.summary_hash.len(), 16, "{target:?}");
            hashes.push(risk.summary_hash);
        }
        let mut unique = hashes.clone();
        unique.sort();
        unique.dedup();
        assert_eq!(unique.len(), hashes.len(), "each target has its own hash");

        let action = draft_risk(&DangerRequest {
            target: DangerTarget::Action {
                verb: "vacuum".into(),
                args: vec!["data/sql".into()],
            },
            requester: PermissionId::new("local").unwrap(),
            reason: "why".into(),
        });
        assert!(action.impact_scope[0].contains("data/sql"), "display shape");
        assert!(action.dependencies[0].contains("reachable"));

        let history = draft_risk(&DangerRequest {
            target: DangerTarget::HistoryRange {
                from_seq: 2,
                to_seq: 3,
            },
            requester: PermissionId::new("local").unwrap(),
            reason: "why".into(),
        });
        assert!(history.impact_scope[0].contains("2..3"));

        // 同目标、不同理由：摘要必须不同（理由也进清单）。
        let base = DangerRequest {
            target: DangerTarget::Workspace { id: "w".into() },
            requester: PermissionId::new("local").unwrap(),
            reason: "one".into(),
        };
        let other = DangerRequest {
            reason: "two".into(),
            ..base.clone()
        };
        assert_ne!(
            draft_risk(&base).summary_hash,
            draft_risk(&other).summary_hash
        );
    }

    /// 不传 `now` 时取墙钟：两个时间戳都必须是真实的秒级时间。
    #[test]
    fn green_now_defaults_to_the_wall_clock() {
        let req = sample_request();
        let risk = draft_risk(&req);
        let commitment = Commitment {
            modality: CommitmentModality::Handwriting,
            utterance_digest: "d".into(),
            bound_target_wire: risk.target_wire.clone(),
            bound_summary_hash: risk.summary_hash.clone(),
            expires_unix: u64::MAX,
        };
        let auth = verify_commitment(&req, &risk, &commitment, None).unwrap();
        assert!(
            auth.verified_at_unix > 1_600_000_000,
            "{}",
            auth.verified_at_unix
        );
        assert!(auth.hlc.is_none());
        let audit = audit_execution(&auth, false, "skipped", None);
        assert!(audit.executed_at_unix > 1_600_000_000);
        assert!(!audit.ok);
    }

    /// 风险清单与请求指向不同目标时，只绑住其中一边也必须拒。
    /// （正常流程里 risk.target_wire == request.target.wire()，所以这条要手搓。）
    #[test]
    fn red_commitment_binds_both_the_risk_and_the_request() {
        let request = sample_request();
        let good = draft_risk(&request);
        let commitment = Commitment {
            modality: CommitmentModality::Typing,
            utterance_digest: "d".into(),
            bound_target_wire: request.target.wire(),
            bound_summary_hash: good.summary_hash.clone(),
            expires_unix: 1_000,
        };
        // 承诺绑的是请求的目标，但这份风险清单说的是别的目标。
        let mismatched = RiskReport {
            target_wire: "workspace:other".into(),
            ..good
        };
        let error = verify_commitment(&request, &mismatched, &commitment, Some(1)).unwrap_err();
        assert_eq!(error.kind(), io::ErrorKind::PermissionDenied);
        assert!(error.to_string().contains("target mismatch"), "{error}");
    }

    /// 授权只覆盖「这一次」动作：错的动作要说是「不覆盖」，不是「不是动作」。
    #[test]
    fn red_action_mismatch_says_it_does_not_cover() {
        let auth = action_auth("vacuum", &["data/sql"]);
        let error = authorize_action(&auth, "vacuum", &[]).unwrap_err();
        assert!(error.to_string().contains("does not cover"), "{error}");
        // 非动作目标则是另一句话。
        let other = auth_for(DangerTarget::Workspace { id: "w".into() });
        let error = authorize_action(&other, "vacuum", &[]).unwrap_err();
        assert!(error.to_string().contains("not an action"), "{error}");
    }
}
