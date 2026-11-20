//! FRET 流程的门：句式 → 歧义 → 语义导出 → 监视器 → 一致性 → 可追踪。
//!
//! 这里没有一条断言是「读着像」：每一条都能因为改了一端而不改另一端变红。
use reassay::capability::Caps;
use reassay::engine::Engine;
use reassay::instruction::StoredEvent;
use reassay::requirement::{self, Method, Tier, Timing, Verdict};
use reassay::user::UserId;
use std::collections::BTreeSet;
use std::path::PathBuf;

fn root() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR"))
}

fn read(rel: &str) -> String {
    let path = root().join(rel);
    std::fs::read_to_string(&path).unwrap_or_else(|error| panic!("{}: {error}", path.display()))
}

fn set() -> &'static requirement::Set {
    requirement::load().unwrap_or_else(|error| panic!("需求表解析失败：{error}"))
}

fn feature_page(feature: &str) -> Option<PathBuf> {
    for entry in std::fs::read_dir(root().join("docs/features")).ok()? {
        let path = entry.ok()?.path();
        let name = path.file_name()?.to_string_lossy().to_string();
        if name.starts_with(feature) && name.ends_with(".md") && name != "README.md" {
            return Some(path);
        }
    }
    None
}

/// 阶段 1＋2：每句都能拆成四段，且九列互相不自相矛盾（解析期校验）。
#[test]
fn every_requirement_parses_into_the_fret_fields() {
    let set = set();
    let mut problems: Vec<String> = Vec::new();
    for requirement in &set.requirements {
        if !requirement.sentence.starts_with(requirement.scope.label()) {
            problems.push(format!(
                "{}（第 {} 行）范围列与句式不符",
                requirement.id, requirement.line
            ));
        }
        let expected = format!("the {} shall", requirement.component.label());
        if !requirement.sentence.contains(&expected) {
            problems.push(format!(
                "{}（第 {} 行）组件词不是 {expected:?}",
                requirement.id, requirement.line
            ));
        }
        if requirement.condition.trim().is_empty() || requirement.behavior.trim().is_empty() {
            problems.push(format!(
                "{}（第 {} 行）条件或行为为空",
                requirement.id, requirement.line
            ));
        }
    }
    assert!(
        problems.is_empty(),
        "需求句式不对：\n{}",
        problems.join("\n")
    );

    let diagnostics = requirement::lint(set);
    assert!(
        diagnostics.is_empty(),
        "需求有歧义/矛盾（{} 条）：\n{}",
        diagnostics.len(),
        diagnostics
            .iter()
            .map(|diagnostic| diagnostic.to_string())
            .collect::<Vec<_>>()
            .join("\n")
    );
}

/// 阶段 3：语义是导出物。改了句式不重新导出，这里就红。
#[test]
fn semantics_are_derived_and_the_file_matches() {
    let generated = requirement::render_semantics(set());
    let committed = read("docs/requirements/semantics.md");
    assert_eq!(
        generated.trim_end(),
        committed.trim_end(),
        "semantics.md 与导出结果不一致：跑 `cargo run --quiet -- req semantics > docs/requirements/semantics.md`"
    );
    for requirement in &set().requirements {
        let head = format!(
            "## {} · {} · {}\n",
            requirement.id,
            requirement.timing.label(),
            requirement.method.label()
        );
        assert!(
            generated.contains(&head),
            "{} 的语义块头不对：{head}",
            requirement.id
        );
    }
    assert!(generated.contains("`G ("), "没有时序形状");
}

/// 阶段 5：`监视` 与监视器一对一，且监视器读的词真的在句子里。
#[test]
fn every_monitored_requirement_has_exactly_one_monitor() {
    let set = set();
    let mut problems: Vec<String> = Vec::new();
    let monitors = requirement::monitors();
    let ids: BTreeSet<&str> = monitors.iter().map(|monitor| monitor.id).collect();
    assert_eq!(ids.len(), monitors.len(), "监视器 ID 重复");

    for monitor in monitors {
        let Some(requirement) = set.get(monitor.id) else {
            problems.push(format!("{} 有监视器但没有这条需求", monitor.id));
            continue;
        };
        if requirement.method != Method::Monitor {
            problems.push(format!("{} 的 V&V 不是监视却挂了监视器", monitor.id));
        }
        let lowered = requirement.sentence.to_lowercase();
        for term in monitor.observes {
            if !lowered.contains(term) {
                problems.push(format!(
                    "{} 的监视器声称观察 {term:?}，句子里没有这个词",
                    monitor.id
                ));
            }
        }
    }
    for requirement in &set.requirements {
        if requirement.method == Method::Monitor && !ids.contains(requirement.id.as_str()) {
            problems.push(format!("{} 写了监视但没有监视器", requirement.id));
        }
    }
    // P 行全部是 `测试`：P 表说的是仓库自己的形状，会话证据里看不见它。
    // 这条断言把「P 行不许写监视」变成会红的检查，而不是一句约定。
    for requirement in &set.project {
        if requirement.method != Method::Test {
            problems.push(format!(
                "{} 是 P 行，V&V 只能是测试（监视器只跑 R 表）",
                requirement.id
            ));
        }
    }
    assert!(
        problems.is_empty(),
        "监视器与需求对不上：\n{}",
        problems.join("\n")
    );
}

/// 一次真实的开发会话：写、改、跑工具（产生 read）、撤销（产生正逆对）、
/// 被拒（产生 denial）、发号（写 acl/，带 t0 授权窗口）。九个监视器全部要非空跑。
#[test]
fn monitors_pass_on_one_development_session() {
    let (dir, state) = temp_dirs();
    let mut engine = Engine::open_as(&dir, UserId::local()).expect("open world");
    engine
        .execute(StoredEvent::redirect("notes.md", b"a\nb\nc\n"))
        .expect("write notes");
    engine
        .execute(StoredEvent::redirect("app.py", b"print(1)\n"))
        .expect("write app");
    let edit = engine
        .execute(StoredEvent::sed_subst("notes.md", 2, 2, b"B\n"))
        .expect("edit line 2");
    let report = reassay::mcp::run_script(&mut engine, &Caps::default_open(), "cat app.py\n")
        .expect("run tool");
    assert!(report.ok, "tool run failed: {report:?}");
    engine.undo(edit).expect("undo the edit");
    assert!(
        engine.execute(StoredEvent::rm("absent.txt")).is_err(),
        "deleting an absent file must be refused"
    );
    let id = engine
        .grant(&[reassay::user::Action::Write])
        .expect("grant a user");
    assert!(id >= 1);

    // 入账：需求进链，再把这次判定记进链（台账自检 R20 自己不进记录）。
    let readings = requirement::check(&requirement::collect(&engine).expect("collect evidence"));
    requirement::record_requirements(&mut engine, set()).expect("record requirements");
    requirement::record_check(&mut engine, set(), &readings).expect("record check");

    let evidence = requirement::collect(&engine).expect("collect evidence");
    let readings = requirement::check(&evidence);
    assert_eq!(
        readings.len(),
        requirement::monitors().len(),
        "每个监视器都要有一条判读"
    );
    let skipped: Vec<String> = readings
        .iter()
        .filter(|reading| matches!(reading.verdict, Verdict::Skip(_)))
        .map(|reading| format!("{}: {}", reading.id, reading.verdict.text()))
        .collect();
    let failed: Vec<String> = readings
        .iter()
        .filter_map(|reading| match &reading.verdict {
            Verdict::Fail(text) => Some(format!("{}: {text}", reading.id)),
            _ => None,
        })
        .collect();
    assert!(failed.is_empty(), "监视器报错：\n{}", failed.join("\n"));
    assert!(
        skipped.is_empty(),
        "这些需求没被这次会话触发（空跑不算过）：\n{}",
        skipped.join("\n")
    );

    // 台账：链上现在能回答「记过、是这一版、过了」。
    let status = requirement::status(&engine, set()).expect("status");
    assert_eq!(status.recorded_at.is_some(), true, "需求没有入链");
    assert!(!status.stale, "刚记的 digest 就过期了");
    assert!(status.passing, "链上没有一条全过的检查：{status:?}");
    assert!(status.failed.is_empty(), "{:?}", status.failed);

    // 会话本身还得是自洽的：世界与重放一致。
    assert!(engine.verify().expect("verify").matched);
    std::fs::remove_dir_all(&dir).ok();
    std::fs::remove_dir_all(&state).ok();
}

/// 阶段 6：需求之间不能互相矛盾（同条件同行为反向）。
#[test]
fn requirement_set_has_no_contradiction() {
    let set = set();
    let found: Vec<_> = requirement::contradictions(&set.requirements)
        .into_iter()
        .chain(requirement::contradictions(&set.project))
        .collect();
    assert!(
        found.is_empty(),
        "需求集合自相矛盾：\n{}",
        found
            .iter()
            .map(|diagnostic| diagnostic.to_string())
            .collect::<Vec<_>>()
            .join("\n")
    );
}

/// 阶段 4：可追踪。Feature 页、代码符号、见证测试三列都要真实存在。
#[test]
fn every_requirement_points_at_existing_feature_code_and_test() {
    let mut problems = Vec::new();
    let mut seen = BTreeSet::new();
    for requirement in &set().requirements {
        let at = |what: &str| format!("{}（第 {} 行）{what}", requirement.id, requirement.line);

        if feature_page(&requirement.feature).is_none() {
            problems.push(at(&format!("feature 页不存在：{}", requirement.feature)));
        }
        if !seen.insert(requirement.feature.clone()) {
            problems.push(at(&format!(
                "feature {} 被多条需求引用",
                requirement.feature
            )));
        }

        let (file, symbol) = match requirement.code.split_once("::") {
            Some((file, symbol)) => (file, Some(symbol)),
            None => (requirement.code.as_str(), None),
        };
        match std::fs::read_to_string(root().join(file)) {
            Err(_) => problems.push(at(&format!("代码落点不存在：{file}"))),
            Ok(body) => {
                if let Some(symbol) = symbol {
                    if !body.contains(symbol) {
                        problems.push(at(&format!("{file} 里没有 {symbol}")));
                    }
                }
            }
        }

        match std::fs::read_to_string(root().join(&requirement.witness)) {
            Err(_) => problems.push(at(&format!("见证测试不存在：{}", requirement.witness))),
            Ok(body) => {
                if !body.contains("#[test]") {
                    problems.push(at(&format!("{} 里没有 #[test]", requirement.witness)));
                }
            }
        }
    }
    assert!(
        problems.is_empty(),
        "需求与代码/测试对不上：\n{}",
        problems.join("\n")
    );
}

#[test]
fn every_feature_page_is_claimed_by_a_requirement() {
    let claimed: BTreeSet<String> = set()
        .requirements
        .iter()
        .map(|requirement| requirement.feature.clone())
        .collect();
    let mut orphans = Vec::new();
    for entry in std::fs::read_dir(root().join("docs/features")).expect("features dir") {
        let name = entry
            .expect("entry")
            .file_name()
            .to_string_lossy()
            .to_string();
        if !name.starts_with('F') || !name.ends_with(".md") {
            continue;
        }
        let id = name.split('-').next().unwrap_or("").to_string();
        if !claimed.contains(&id) {
            orphans.push(name);
        }
    }
    assert!(
        orphans.is_empty(),
        "这些 feature 页没有需求引用：{orphans:?}"
    );
}

#[test]
fn requirement_ids_are_unique_and_contiguous() {
    let set = set();
    for (table, prefix) in [(&set.requirements, "R"), (&set.project, "P")] {
        assert!(!table.is_empty(), "{prefix} 表是空的");
        let ids: Vec<&str> = table
            .iter()
            .map(|requirement| requirement.id.as_str())
            .collect();
        let unique: BTreeSet<&str> = ids.iter().copied().collect();
        assert_eq!(unique.len(), ids.len(), "{prefix} 表 ID 重复：{ids:?}");
        for (index, id) in ids.iter().enumerate() {
            let want = format!("{prefix}{:02}", index + 1);
            assert_eq!(*id, want, "{prefix} 表 ID 必须连续：期望 {want}，实际 {id}");
        }
    }
}

/// P 表：与 R 表同一套句式与列校验，只是 tier 固定为 P、ID 前缀为 P。
#[test]
fn project_requirements_parse_and_stay_contiguous() {
    let project = &set().project;
    assert!(project.len() >= 15, "P 表少于 15 行：{}", project.len());

    let ids: Vec<&str> = project
        .iter()
        .map(|requirement| requirement.id.as_str())
        .collect();
    let unique: BTreeSet<&str> = ids.iter().copied().collect();
    assert_eq!(unique.len(), ids.len(), "P 需求 ID 重复：{ids:?}");

    let mut problems = Vec::new();
    for (index, requirement) in project.iter().enumerate() {
        let want = format!("P{:02}", index + 1);
        if requirement.id != want {
            problems.push(format!("ID 必须连续：期望 {want}，实际 {}", requirement.id));
        }
        if requirement.tier != Tier::Project {
            problems.push(format!(
                "{} 的 tier 是 {:?}，应为 project",
                requirement.id, requirement.tier
            ));
        }
        if !requirement.sentence.starts_with(requirement.scope.label()) {
            problems.push(format!("{} 的句首范围词与范围列不符", requirement.id));
        }
        let expected = format!("the {} shall", requirement.component.label());
        if !requirement.sentence.contains(&expected) {
            problems.push(format!("{} 的组件词不是 {expected:?}", requirement.id));
        }
    }
    assert!(
        problems.is_empty(),
        "P 表解析不自洽：\n{}",
        problems.join("\n")
    );
}

/// 台账：只记对象级的判定（自检不进自己的记录），digest 变了就过期。
#[test]
fn the_ledger_records_object_level_verdicts_and_detects_staleness() {
    let (dir, state) = temp_dirs();
    let mut engine = Engine::open_as(&dir, UserId::local()).expect("open world");
    let readings = requirement::check(&requirement::collect(&engine).expect("evidence"));

    requirement::record_requirements(&mut engine, set()).expect("record");
    requirement::record_check(&mut engine, set(), &readings).expect("check");

    let status = requirement::status(&engine, set()).expect("status");
    assert!(status.recorded_at.is_some(), "需求没入链");
    assert!(!status.stale);
    assert!(status.checked_at.is_some(), "检查没入链");
    assert!(!status.passing, "空世界上不该报通过");
    assert!(status.passed >= 1, "至少投影折叠那条应当过：{status:?}");
    assert!(
        !status
            .skipped
            .iter()
            .any(|id| id == requirement::META_MONITOR),
        "台账自检不该进自己的记录：{:?}",
        status.skipped
    );
    assert_eq!(
        status.skipped.len(),
        8,
        "空世界上八条未触发：{:?}",
        status.skipped
    );

    // 换一份改过的需求表：旧记录立刻过期。
    let mut altered = set().clone();
    altered.requirements.pop();
    let stale = requirement::status(&engine, &altered).expect("status");
    assert!(stale.stale, "改了需求表却没报过期");

    std::fs::remove_dir_all(&dir).ok();
    std::fs::remove_dir_all(&state).ok();
}

/// 命令面也走一遍：`req lint` 通过、`req check` 能对真实世界跑、`req semantics` 与文件一致。
#[test]
fn the_fret_cli_commands_run() {
    let binary = env!("CARGO_BIN_EXE_reassay");

    let lint = std::process::Command::new(binary)
        .args(["req", "lint"])
        .output()
        .expect("run req lint");
    assert!(
        lint.status.success(),
        "req lint failed: {}",
        String::from_utf8_lossy(&lint.stderr)
    );

    let semantics = std::process::Command::new(binary)
        .args(["req", "semantics"])
        .output()
        .expect("run req semantics");
    assert_eq!(
        String::from_utf8_lossy(&semantics.stdout).trim_end(),
        read("docs/requirements/semantics.md").trim_end(),
        "CLI 导出的语义与文件不一致"
    );

    let (dir, state) = temp_dirs();
    let init = std::process::Command::new(binary)
        .args(["init", dir.to_str().unwrap()])
        .output()
        .expect("run init");
    assert!(
        init.status.success(),
        "init failed: {}",
        String::from_utf8_lossy(&init.stderr)
    );
    let check = std::process::Command::new(binary)
        .args(["req", "check", dir.to_str().unwrap()])
        .output()
        .expect("run req check");
    assert!(
        check.status.success(),
        "req check failed: {}",
        String::from_utf8_lossy(&check.stderr)
    );
    let text = String::from_utf8_lossy(&check.stdout);
    assert!(text.contains("monitored="), "req check 没有汇总：{text}");
    assert!(
        text.lines().any(|line| line.starts_with("R01\t")),
        "req check 没有逐条判读：{text}"
    );

    // 台账面：记需求 → 记检查 → 查状态。空世界上没触发的不算过，所以 status 要红。
    let record = std::process::Command::new(binary)
        .args(["req", "record", dir.to_str().unwrap()])
        .output()
        .expect("run req record");
    assert!(
        record.status.success(),
        "req record failed: {}",
        String::from_utf8_lossy(&record.stderr)
    );
    assert!(
        String::from_utf8_lossy(&record.stdout).contains("digest="),
        "req record 没报 digest"
    );

    let recorded_check = std::process::Command::new(binary)
        .args(["req", "check", dir.to_str().unwrap(), "--record"])
        .output()
        .expect("run req check --record");
    assert!(
        recorded_check.status.success(),
        "req check --record failed: {}",
        String::from_utf8_lossy(&recorded_check.stderr)
    );
    assert!(
        String::from_utf8_lossy(&recorded_check.stdout).contains("R20\tpass"),
        "记了需求和检查之后，台账自检应当过：{}",
        String::from_utf8_lossy(&recorded_check.stdout)
    );

    let status = std::process::Command::new(binary)
        .args(["req", "status", dir.to_str().unwrap()])
        .output()
        .expect("run req status");
    let status_text = String::from_utf8_lossy(&status.stdout);
    assert!(status_text.contains("stale=false"), "{status_text}");
    assert!(
        status_text.contains("passing=false"),
        "空世界上大部分监视器是 skip，不该报通过：{status_text}"
    );
    assert!(!status.status.success(), "未覆盖的需求不该报成功");

    // 单句形式化：写进表之前先问形状。
    let formalize = std::process::Command::new(binary)
        .args([
            "req",
            "formalize",
            "When a record is appended, the kernel shall keep the chain append-only.",
        ])
        .output()
        .expect("run req formalize");
    assert!(
        formalize.status.success(),
        "req formalize failed: {}",
        String::from_utf8_lossy(&formalize.stderr)
    );
    let formal_text = String::from_utf8_lossy(&formalize.stdout);
    assert!(formal_text.contains("不变式\tG ("), "{formal_text}");
    assert!(formal_text.contains("响应\tG ("), "{formal_text}");

    std::fs::remove_dir_all(&dir).ok();
    std::fs::remove_dir_all(&state).ok();
}

fn temp_dirs() -> (PathBuf, PathBuf) {
    use std::sync::atomic::{AtomicU64, Ordering};
    static NEXT: AtomicU64 = AtomicU64::new(0);
    let nanos = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap()
        .as_nanos();
    let seq = NEXT.fetch_add(1, Ordering::Relaxed);
    let dir = std::env::temp_dir().join(format!(
        "reassay-fret-{}-{}-{}",
        std::process::id(),
        nanos,
        seq
    ));
    let state = dir.with_file_name(format!(
        "{}-state",
        dir.file_name().unwrap().to_string_lossy()
    ));
    std::fs::create_dir_all(&dir).unwrap();
    (dir, state)
}

/// `Timing` 在测试里要被读到，避免「只有标签函数被用」的假覆盖。
#[test]
fn timings_are_the_two_declared_ones() {
    let timings: BTreeSet<Timing> = set()
        .requirements
        .iter()
        .map(|requirement| requirement.timing)
        .collect();
    assert_eq!(
        timings,
        BTreeSet::from([Timing::Invariant, Timing::Response]),
        "两种时序都要有例子，否则语义导出只覆盖一半"
    );
}
