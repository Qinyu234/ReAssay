//! F24–F27 的验收：设计规格 → 来源判定 → 落地门 → 干净验收。
//!
//! 判据对齐 [`docs/features/F24-design-spec.md`](../docs/features/F24-design-spec.md) 等四份文档：
//! 句子过同一套 FRETish 文法、判定可改、门一次报全、`verify/1` 不夹带脚本。

use reassay::brief::{self, ChainState, Criterion, VerifyInput, VERIFY_CONTRACT};
use reassay::capability::Caps;
use reassay::engine::Engine;
use reassay::monitor::{parse_event, EventKind};
use reassay::spec::{self, Source};
use reassay::user::UserId;
use std::fs;
use std::io;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{SystemTime, UNIX_EPOCH};

static NEXT: AtomicU64 = AtomicU64::new(0);

fn temp_dir() -> PathBuf {
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap()
        .as_nanos();
    let seq = NEXT.fetch_add(1, Ordering::Relaxed);
    let dir = std::env::temp_dir().join(format!(
        "reassay-brief-{}-{}-{}",
        std::process::id(),
        nanos,
        seq
    ));
    fs::create_dir_all(&dir).unwrap();
    dir
}

/// `Engine::open_as` 把状态目录放在工作区的兄弟位置（`<name>.reassay`）。
fn state_dir(root: &Path) -> PathBuf {
    root.with_file_name(format!(
        "{}.reassay",
        root.file_name().unwrap().to_string_lossy()
    ))
}

fn open(root: &Path, user: u64) -> Engine {
    Engine::open_as(root, UserId::new(user)).unwrap()
}

fn cleanup(root: &Path) -> io::Result<()> {
    fs::remove_dir_all(root)?;
    let state = state_dir(root);
    if state.exists() {
        fs::remove_dir_all(state)?;
    }
    Ok(())
}

fn instruction_count(engine: &Engine) -> io::Result<usize> {
    Ok(engine
        .records()?
        .iter()
        .filter(|record| record.kind == "instruction")
        .count())
}

fn verify_records(engine: &Engine) -> io::Result<Vec<reassay::record::Record>> {
    Ok(engine
        .records()?
        .into_iter()
        .filter(|record| {
            matches!(
                parse_event(&record.payload),
                Ok((EventKind::Decision, contract, _)) if contract == VERIFY_CONTRACT
            )
        })
        .collect())
}

const FIRST: &str = "When a file is written, the kernel shall log a record.";
const SECOND: &str = "While a build runs, the project shall not reuse remote source.";
const THIRD: &str = "Where a dependency exists, the interface shall refer to it.";

#[test]
fn green_valid_sentence_lands_as_s01_and_rejects_vague_malformed_duplicate() -> io::Result<()> {
    let dir = temp_dir();
    let mut engine = open(&dir, 3);
    let actor = UserId::new(3);

    let spec = spec::add(&mut engine, &actor, FIRST)?;
    assert_eq!(spec.id, "S01");
    let stored = spec::specs(&engine)?;
    assert_eq!(stored.len(), 1);
    assert_eq!(stored[0].id, "S01");
    assert_eq!(stored[0].sentence, FIRST);

    let before = engine.records()?.len();

    // 含糊情态：文法上有一个 shall，但句子同时说 may——仍是没写成需求。
    let vague = "When a file is written, the kernel shall log a record and may skip it.";
    let err = spec::add(&mut engine, &actor, vague).unwrap_err();
    assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
    assert!(err.to_string().contains("may"), "{err}");

    // 文法反例：没有句号。
    let err = spec::add(
        &mut engine,
        &actor,
        "When a file is written, the kernel shall log a record",
    )
    .unwrap_err();
    assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
    assert!(err.to_string().contains("句号"), "{err}");

    // 重复（大小写不同也算同一句）：不是更保险，是两条互相打架的「需求」。
    let duplicate = "When a file is written, the kernel shall log a RECORD.";
    let err = spec::add(&mut engine, &actor, duplicate).unwrap_err();
    assert_eq!(err.kind(), io::ErrorKind::AlreadyExists);
    assert!(err.to_string().contains("duplicate"), "{err}");

    // 三次被拒都没写记录。
    assert_eq!(engine.records()?.len(), before);
    assert_eq!(spec::specs(&engine)?.len(), 1);

    // kernel 没有设计声音：被拒且不留记录。
    let err = spec::add(
        &mut engine,
        &UserId::kernel(),
        "While a check runs, the project shall write the log.",
    )
    .unwrap_err();
    assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);
    assert!(err.to_string().contains("design voice"), "{err}");
    assert_eq!(engine.records()?.len(), before);

    cleanup(&dir)
}

#[test]
fn green_design_gate_then_landing_gate_names_every_offender() -> io::Result<()> {
    let dir = temp_dir();
    let mut engine = open(&dir, 3);
    let actor = UserId::new(3);

    let first = spec::add(&mut engine, &actor, FIRST)?;
    let second = spec::add(&mut engine, &actor, SECOND)?;
    let third = spec::add(&mut engine, &actor, THIRD)?;
    assert_eq!(
        (first.id.as_str(), second.id.as_str(), third.id.as_str()),
        ("S01", "S02", "S03")
    );

    spec::decide(
        &mut engine,
        &actor,
        "S01",
        Source::Build,
        "write it in this repo",
    )?;
    spec::decide(
        &mut engine,
        &actor,
        "S02",
        Source::Refer,
        "mirror its shape",
    )?;
    spec::decide(
        &mut engine,
        &actor,
        "S03",
        Source::Reuse,
        "take the crate as is",
    )?;

    // 设计门：三条都答过，REFER 是合法答案。
    spec::design_gate(&engine)?;

    // 落地门：REFER 还没收敛，只报 S02。
    let err = spec::landing_gate(&engine).unwrap_err();
    assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
    assert!(err.to_string().starts_with("landing_gate:"), "{err}");
    assert!(err.to_string().contains("S02"), "{err}");
    assert!(!err.to_string().contains("S01"), "{err}");

    // 改判：后一条 source/1 覆盖前一条，旧记录仍可重放。
    spec::decide(
        &mut engine,
        &actor,
        "S02",
        Source::Build,
        "converged at landing",
    )?;
    spec::landing_gate(&engine)?;
    assert_eq!(
        spec::sources(&engine)?.get("S02"),
        Some(&Source::Build),
        "latest decision wins"
    );

    cleanup(&dir)?;

    // 漏一条判定：门要一次报出缺的 ID，并指出是哪道门。
    let missing_dir = temp_dir();
    let mut missing = open(&missing_dir, 3);
    let actor = UserId::new(3);
    spec::add(&mut missing, &actor, FIRST)?;
    spec::add(&mut missing, &actor, SECOND)?;
    spec::add(&mut missing, &actor, THIRD)?;
    spec::decide(&mut missing, &actor, "S01", Source::Build, "ours")?;
    spec::decide(&mut missing, &actor, "S03", Source::Reuse, "theirs")?;

    let err = spec::design_gate(&missing).unwrap_err();
    assert!(err.to_string().starts_with("design_gate:"), "{err}");
    assert!(err.to_string().contains("S02"), "{err}");
    assert!(!err.to_string().contains("S01"), "{err}");

    let err = spec::landing_gate(&missing).unwrap_err();
    assert!(err.to_string().starts_with("landing_gate:"), "{err}");
    assert!(err.to_string().contains("S02"), "{err}");

    // 没有需求就没有设计：空集合也红。
    let empty_dir = temp_dir();
    let empty = open(&empty_dir, 3);
    assert!(spec::design_gate(&empty)
        .unwrap_err()
        .to_string()
        .contains("no design"));
    assert!(spec::landing_gate(&empty)
        .unwrap_err()
        .to_string()
        .contains("no design"));

    cleanup(&empty_dir)?;
    cleanup(&missing_dir)
}

#[test]
fn red_unknown_source_value_is_refused() {
    assert_eq!(Source::parse("BUILD"), Some(Source::Build));
    assert_eq!(Source::parse("REFER"), Some(Source::Refer));
    assert_eq!(Source::parse("REUSE"), Some(Source::Reuse));
    assert_eq!(Source::parse("  REUSE  "), Some(Source::Reuse));
    assert_eq!(Source::parse("BUY"), None);
    assert_eq!(Source::parse("build"), None);
}

#[test]
fn green_run_writes_one_clean_verify_record() -> io::Result<()> {
    let dir = temp_dir();
    {
        let mut designer = open(&dir, 3);
        let actor = UserId::new(3);
        spec::add(&mut designer, &actor, FIRST)?;
        spec::decide(&mut designer, &actor, "S01", Source::Build, "write it here")?;
    }

    let mut engine = open(&dir, UserId::KERNEL);
    let before = engine.records()?.len();
    let report = brief::run(
        &mut engine,
        &Caps::default_open(),
        &UserId::kernel(),
        "echo hi > note.txt\n",
    )?;

    assert!(report.verified, "{:?}", report.failures);
    assert!(
        report.exec_seq > before as u64,
        "execution must advance the chain"
    );
    assert_eq!(engine.workspace().read("note.txt")?, "hi\n");

    let verify = verify_records(&engine)?;
    assert_eq!(verify.len(), 1, "one run leaves one verify/1 record");
    assert_eq!(verify[0].seq, report.verify_seq);

    // 干净：脚本原文（以及执行日志）不得出现在验收记录的任何一角。
    assert!(
        !verify[0].payload.contains("echo hi"),
        "verify payload leaked the script: {}",
        verify[0].payload
    );
    let (_, contract, body) = parse_event(&verify[0].payload).unwrap();
    assert_eq!(contract, VERIFY_CONTRACT);
    assert!(body.ends_with("pass\tS01"), "{body}");

    cleanup(&dir)
}

#[test]
fn red_denial_during_execution_fails_the_verifier() -> io::Result<()> {
    let dir = temp_dir();
    {
        let mut designer = open(&dir, 3);
        let actor = UserId::new(3);
        spec::add(&mut designer, &actor, FIRST)?;
        spec::decide(&mut designer, &actor, "S01", Source::Build, "write it here")?;
    }

    let mut engine = open(&dir, UserId::KERNEL);
    // `rm` 一个不存在的文件：入口拒，链上多一条 denial。验收臂看不见脚本，
    // 但 denial 是链上的事实，所以它必须据此判 fail。
    let report = brief::run(
        &mut engine,
        &Caps::default_open(),
        &UserId::kernel(),
        "rm absent.txt\necho hi > note.txt\n",
    )?;

    assert!(
        !report.verified,
        "a denial must fail the verifier: {:?}",
        report.failures
    );
    assert!(
        report.failures.iter().any(|line| line.contains("denial")),
        "{:?}",
        report.failures
    );
    cleanup(&dir)
}

#[test]
fn red_run_with_refused_landing_gate_executes_nothing() -> io::Result<()> {
    let dir = temp_dir();
    {
        let mut designer = open(&dir, 3);
        let actor = UserId::new(3);
        spec::add(&mut designer, &actor, FIRST)?;
        spec::decide(
            &mut designer,
            &actor,
            "S01",
            Source::Refer,
            "not converged yet",
        )?;
    }

    let mut engine = open(&dir, UserId::KERNEL);
    let before_instructions = instruction_count(&engine)?;
    let before_records = engine.records()?.len();

    let err = brief::run(
        &mut engine,
        &Caps::default_open(),
        &UserId::kernel(),
        "echo hi > note.txt\n",
    )
    .unwrap_err();
    assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
    assert!(err.to_string().contains("S01"), "{err}");

    // 执行臂没启动：不多一条指令，也不多任何记录，世界上没有 note.txt。
    assert_eq!(instruction_count(&engine)?, before_instructions);
    assert_eq!(engine.records()?.len(), before_records);
    assert!(!engine.workspace().exists_file("note.txt")?);
    assert!(verify_records(&engine)?.is_empty());

    cleanup(&dir)
}

#[test]
fn red_judge_fails_on_broken_world_and_on_nothing_executed() {
    let criterion = Criterion {
        id: "S01".into(),
        sentence: FIRST.into(),
        source: Source::Build,
    };
    let before = ChainState {
        seq: 1,
        hash: "0".repeat(64),
        intact: true,
        denials: 0,
    };

    let broken_after = ChainState {
        seq: 2,
        hash: "a".repeat(64),
        intact: false,
        denials: 0,
    };
    let input = VerifyInput {
        criteria: vec![criterion.clone()],
        before: before.clone(),
        after: broken_after,
    };
    let (verified, failures) = brief::judge(&input);
    assert!(!verified);
    assert!(
        failures
            .iter()
            .any(|failure| failure == "world does not replay"),
        "{failures:?}"
    );

    let same_seq_after = ChainState {
        seq: before.seq,
        hash: before.hash.clone(),
        intact: true,
        denials: 0,
    };
    let input = VerifyInput {
        criteria: vec![criterion],
        before,
        after: same_seq_after,
    };
    let (verified, failures) = brief::judge(&input);
    assert!(!verified);
    assert!(
        failures.iter().any(|failure| failure == "nothing executed"),
        "{failures:?}"
    );
}
