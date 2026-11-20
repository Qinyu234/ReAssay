//! 文档与代码的同一性：把「同一件事写两遍」变成会失败的测试。
//!
//! 这类测试不做别的，只回答一个问题：**文档里承诺的，代码还认吗？**
//! 手工审计会过期，测试不会。
//!
//! 方向是不对称的，这里说清楚免得误会：
//! - 文档写了 → 代码必须兑现（下面每条都在查这个）。
//! - 代码多了一个没文档的东西 → 只有 `commands.json` 那条查得到；外部工具的子命令
//!   表是从文档读的，代码凭空多收一个子命令它看不见。那类靠 review 和变异测试。

use reassay::external;
use reassay::machine;
use std::collections::{BTreeMap, BTreeSet};
use std::path::{Path, PathBuf};

fn root() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR"))
}

fn read(relative: &str) -> String {
    let path = root().join(relative);
    std::fs::read_to_string(&path).unwrap_or_else(|error| panic!("read {relative}: {error}"))
}

fn markdown_files() -> Vec<PathBuf> {
    let mut out = Vec::new();
    collect(&root().join("docs"), &mut out);
    for name in ["README.md", "ROADMAP.md"] {
        let path = root().join(name);
        if path.exists() {
            out.push(path);
        }
    }
    out.sort();
    out
}

fn collect(dir: &Path, out: &mut Vec<PathBuf>) {
    let Ok(entries) = std::fs::read_dir(dir) else {
        return;
    };
    for entry in entries.flatten() {
        let path = entry.path();
        if path.is_dir() {
            collect(&path, out);
        } else if path.extension().map(|ext| ext == "md").unwrap_or(false) {
            out.push(path);
        }
    }
}

// ------------------------------------------------------------ 链接

#[test]
fn docs_links_resolve() {
    let mut broken = Vec::new();
    for file in markdown_files() {
        let text = std::fs::read_to_string(&file).unwrap();
        let dir = file.parent().unwrap();
        for target in links(&text) {
            if target.starts_with("http://") || target.starts_with("https://") {
                continue;
            }
            if target.starts_with('#') {
                continue;
            }
            let clean = target.split('#').next().unwrap_or(&target);
            if clean.is_empty() {
                continue;
            }
            if !dir.join(clean).exists() {
                broken.push(format!(
                    "{}: {target}",
                    file.strip_prefix(root()).unwrap().display()
                ));
            }
        }
    }
    assert!(broken.is_empty(), "broken links:\n{}", broken.join("\n"));
}

/// `[text](target)` 里的 target；跳过代码块内的内容（里面有 `[a](b)` 是示例）。
fn links(text: &str) -> Vec<String> {
    let mut out = Vec::new();
    let mut in_fence = false;
    for line in text.lines() {
        if line.trim_start().starts_with("```") {
            in_fence = !in_fence;
            continue;
        }
        if in_fence {
            continue;
        }
        let mut rest = line;
        while let Some(start) = rest.find("](") {
            let after = &rest[start + 2..];
            let Some(end) = after.find(')') else { break };
            let target = after[..end].trim();
            if !target.is_empty() && !target.contains(' ') {
                out.push(target.to_string());
            }
            rest = &after[end..];
        }
    }
    out
}

// ------------------------------------------------------------ 活跃层大小

/// 活跃层＝仓库根 `README.md` / `ROADMAP.md` + `docs/` 一层的 md。
///
/// 规则：活跃文档 ≤4096 字节。超限说明它已经装不下"index"的职责了——
/// 信号被稀释（读者要先翻完半篇才发现入口在哪），此时应把正文下沉到
/// `docs/detail/`，一层只留导航与核心判断。
#[test]
fn active_docs_stay_under_four_kilobytes() {
    const LIMIT: u64 = 4096;
    let mut active = vec![root().join("README.md"), root().join("ROADMAP.md")];
    for entry in std::fs::read_dir(root().join("docs")).unwrap().flatten() {
        let path = entry.path();
        if path.is_file() && path.extension().map(|ext| ext == "md").unwrap_or(false) {
            active.push(path);
        }
    }
    let mut over = Vec::new();
    for path in active {
        if !path.exists() {
            continue;
        }
        let size = std::fs::metadata(&path).unwrap().len();
        if size > LIMIT {
            over.push(format!(
                "{}: {size}B",
                path.strip_prefix(root()).unwrap().display()
            ));
        }
    }
    assert!(
        over.is_empty(),
        "active docs over {LIMIT} bytes (demote content to docs/detail/):\n{}",
        over.join("\n")
    );
}

// ------------------------------------------------------------ feature wiki

/// feature wiki 是一张**可校验的图**：一页一条，索引页是这张图的视图。
///
/// 校验的是「图没烂」而不是文字：ID 唯一、每条依赖都能落到页面、无环、
/// 索引不漏页且依赖与页面一致、层数＝最长依赖路径、每页有判据小节。
/// 拆成 wiki 的动机见 `docs/detail/features.md`：19 条挤一张表，判据被压成一格。
#[test]
fn feature_wiki_is_a_checked_graph() {
    let dir = root().join("docs").join("features");
    let mut pages: BTreeMap<String, (String, Vec<String>)> = BTreeMap::new();
    for entry in std::fs::read_dir(&dir).unwrap().flatten() {
        let path = entry.path();
        let name = path.file_name().unwrap().to_string_lossy().into_owned();
        if !name.ends_with(".md") || name == "README.md" {
            continue;
        }
        let text = std::fs::read_to_string(&path).unwrap();
        let id = text
            .lines()
            .next()
            .and_then(|line| line.strip_prefix("# "))
            .and_then(|line| line.split_whitespace().next())
            .unwrap_or("")
            .to_string();
        assert!(
            id.len() == 3 && id.starts_with('F') && id[1..].chars().all(|ch| ch.is_ascii_digit()),
            "{name}: 第一行必须是 `# F<两位数字> 标题`，实际 {id:?}"
        );
        assert!(name.starts_with(&id), "{name}: 文件名要以 {id} 开头");
        let deps =
            feature_deps(&text).unwrap_or_else(|| panic!("{name}: 需要一张 `| 依赖 | 相关 |` 表"));
        assert!(
            text.contains("## 能力") && text.contains("## 可证伪验收"),
            "{name}: 每页都要有「能力」与「可证伪验收」"
        );
        assert!(
            pages.insert(id.clone(), (name.clone(), deps)).is_none(),
            "{name}: ID {id} 重复"
        );
    }
    assert!(!pages.is_empty(), "docs/features/ 下没有 feature 页");

    for (id, (name, deps)) in &pages {
        for dep in deps {
            assert!(pages.contains_key(dep), "{name}: 依赖 {dep} 没有对应页面");
            assert_ne!(dep, id, "{name}: 依赖自己");
        }
    }

    // 无环 + 层数＝最长依赖路径。
    let mut level: BTreeMap<String, u64> = BTreeMap::new();
    for id in pages.keys() {
        feature_level(id, &pages, &mut level, &mut Vec::new());
    }

    let readme = std::fs::read_to_string(dir.join("README.md")).unwrap();
    let mut indexed: BTreeMap<String, (Vec<String>, String)> = BTreeMap::new();
    for line in readme.lines() {
        let cells = table_cells(line);
        if cells.len() != 4 || !cells[0].starts_with('F') {
            continue;
        }
        let id = cells[0].clone();
        let deps = parse_deps(&cells[2]);
        let file = cells[3]
            .find("](")
            .and_then(|at| {
                cells[3][at + 2..]
                    .find(')')
                    .map(|end| cells[3][at + 2..][..end].to_string())
            })
            .unwrap_or_default();
        assert!(
            indexed.insert(id.clone(), (deps, file)).is_none(),
            "索引里 {id} 出现了两次"
        );
    }
    let missing: Vec<&String> = pages
        .keys()
        .filter(|id| !indexed.contains_key(*id))
        .collect();
    assert!(missing.is_empty(), "索引漏页：{missing:?}");
    let extra: Vec<&String> = indexed
        .keys()
        .filter(|id| !pages.contains_key(*id))
        .collect();
    assert!(extra.is_empty(), "索引里的页不存在：{extra:?}");
    for (id, (deps, file)) in &indexed {
        let (name, page_deps) = &pages[id];
        assert_eq!(file, name, "索引里 {id} 指向 {file}，实际页是 {name}");
        assert_eq!(
            sorted(deps),
            sorted(page_deps),
            "索引与页面 {name} 的依赖不一致"
        );
    }

    let mut drawn: BTreeMap<String, u64> = BTreeMap::new();
    for line in readme.lines() {
        let Some(rest) = line.trim().strip_prefix("层 ") else {
            continue;
        };
        let mut words = rest.split_whitespace();
        let Some(number) = words.next().and_then(|word| word.parse::<u64>().ok()) else {
            continue;
        };
        for word in words {
            if word.starts_with('F') && word[1..].chars().all(|ch| ch.is_ascii_digit()) {
                assert!(
                    drawn.insert(word.to_string(), number).is_none(),
                    "图里 {word} 出现了两次"
                );
            }
        }
    }
    assert_eq!(
        drawn.len(),
        pages.len(),
        "图里画了 {} 个节点，页面有 {} 个",
        drawn.len(),
        pages.len()
    );
    for (id, want) in &level {
        assert_eq!(
            drawn.get(id),
            Some(want),
            "{id} 的层数应是 {want}（最长依赖路径）"
        );
    }
}

/// 页面头部 `| 依赖 | 相关 |` 表的第一格：`—`＝无依赖，否则 `F01、F02`。
fn feature_deps(text: &str) -> Option<Vec<String>> {
    let mut lines = text.lines();
    while let Some(line) = lines.next() {
        if line.trim_start().starts_with("| 依赖 |") {
            lines.next(); // |---|---|
            let row = lines.next().unwrap_or_default();
            let cell = row.split('|').nth(1).unwrap_or_default().trim();
            return Some(parse_deps(cell));
        }
    }
    None
}

fn parse_deps(cell: &str) -> Vec<String> {
    let cell = cell.trim();
    if cell.is_empty() || cell == "—" {
        return Vec::new();
    }
    cell.split('、').map(|dep| dep.trim().to_string()).collect()
}

fn sorted(deps: &[String]) -> Vec<String> {
    let mut out = deps.to_vec();
    out.sort();
    out
}

/// 层数＝最长依赖路径；顺带当环检测（路上撞见自己就是环）。
fn feature_level(
    id: &str,
    pages: &BTreeMap<String, (String, Vec<String>)>,
    level: &mut BTreeMap<String, u64>,
    path: &mut Vec<String>,
) -> u64 {
    if let Some(done) = level.get(id) {
        return *done;
    }
    assert!(
        !path.iter().any(|seen| seen == id),
        "依赖成环：{path:?} → {id}"
    );
    path.push(id.to_string());
    let mut deepest = 0;
    if let Some((_, deps)) = pages.get(id) {
        for dep in deps {
            deepest = deepest.max(feature_level(dep, pages, level, path) + 1);
        }
    }
    path.pop();
    level.insert(id.to_string(), deepest);
    deepest
}

/// 表格行 → 单元格；不是表格行返回空。
fn table_cells(line: &str) -> Vec<String> {
    let line = line.trim();
    if !line.starts_with('|') {
        return Vec::new();
    }
    line.trim_matches('|')
        .split('|')
        .map(|cell| cell.trim().to_string())
        .collect()
}

// ------------------------------------------------------------ ADR

#[test]
fn adr_references_exist() {
    let adr_dir = root().join("docs").join("adr");
    let mut existing = BTreeSet::new();
    for entry in std::fs::read_dir(&adr_dir).unwrap().flatten() {
        let name = entry.file_name().to_string_lossy().to_string();
        if name.chars().take(4).all(|ch| ch.is_ascii_digit()) && name.ends_with(".md") {
            existing.insert(name[..4].to_string());
        }
    }
    assert!(existing.contains("0001"), "ADR directory looks empty");

    let mut missing = Vec::new();
    for file in markdown_files() {
        let text = std::fs::read_to_string(&file).unwrap();
        for number in adr_numbers(&text) {
            if !existing.contains(&number) && !removed(&number) {
                missing.push(format!(
                    "{}: ADR-{number}",
                    file.strip_prefix(root()).unwrap().display()
                ));
            }
        }
    }
    // 源码里的注释也引 ADR；引错了同样是文档腐烂。
    for path in rust_files() {
        let text = std::fs::read_to_string(&path).unwrap();
        for number in adr_numbers(&text) {
            if !existing.contains(&number) && !removed(&number) {
                missing.push(format!(
                    "{}: ADR-{number}",
                    path.strip_prefix(root()).unwrap().display()
                ));
            }
        }
    }
    missing.sort();
    missing.dedup();
    assert!(missing.is_empty(), "missing ADRs:\n{}", missing.join("\n"));
}

/// 引用得到、文件不在的编号。**在文档里点明「已删/已废止」的才准留**——
/// 这比默默引用一个不存在的编号诚实，也防止把新的失效引用混进来。
fn removed(number: &str) -> bool {
    matches!(
        number,
        // 0017 吸收了它的结论：过程 ADR 已从工作树删除。
        "0005"
        // 0019 记录的「旧栈失败点」。
        | "0007"
        // 0014 点名的过程 ADR（0010–0013 一并删了）。
        | "0010"
        // 0038 废止的渲染层三篇。
        | "0035" | "0036" | "0037"
    )
}

/// `ADR-0043`、`ADR 0043`、`adr/0043`、`0043-xxx.md` 里的四位编号。
fn adr_numbers(text: &str) -> Vec<String> {
    let mut out = Vec::new();
    let bytes: Vec<char> = text.chars().collect();
    let mut index = 0;
    while index + 4 <= bytes.len() {
        let window: String = bytes[index..index + 4].iter().collect();
        if window.chars().all(|ch| ch.is_ascii_digit()) {
            let before: String = bytes[index.saturating_sub(8)..index].iter().collect();
            let after: String = bytes[index + 4..bytes.len().min(index + 8)]
                .iter()
                .collect();
            let looks_like_adr = before.ends_with("ADR-")
                || before.ends_with("ADR ")
                || before.ends_with("adr/")
                || (after.starts_with('-') && before.to_lowercase().contains("adr"));
            if looks_like_adr {
                out.push(window);
            }
        }
        index += 1;
    }
    out
}

fn rust_files() -> Vec<PathBuf> {
    let mut out = Vec::new();
    walk_rust(&root().join("src"), &mut out);
    out
}

fn walk_rust(dir: &Path, out: &mut Vec<PathBuf>) {
    let Ok(entries) = std::fs::read_dir(dir) else {
        return;
    };
    for entry in entries.flatten() {
        let path = entry.path();
        if path.is_dir() {
            walk_rust(&path, out);
        } else if path.extension().map(|ext| ext == "rs").unwrap_or(false) {
            out.push(path);
        }
    }
}

// ------------------------------------------------------------ 指令表

/// 指令表里的一条。字段是 `docs/data/commands.json` 的一行，按行读：
/// 表是手写的，格式固定成一目一行；格式一变，下面 `entries` 会立刻报错。
struct Entry {
    bash: String,
    via: String,
    surface: bool,
    implemented: bool,
    internal: bool,
    rejected: Option<String>,
    sample: Option<String>,
    note: Option<String>,
}

fn entries(text: &str) -> Vec<Entry> {
    let mut out = Vec::new();
    for line in text.lines() {
        let trimmed = line.trim();
        if !trimmed.starts_with("{ ") || !trimmed.contains("\"bash\":") {
            continue;
        }
        let bash = value(trimmed, "bash").expect("every row has a bash field");
        out.push(Entry {
            bash,
            via: value(trimmed, "via").unwrap_or_else(|| "machine".to_string()),
            surface: value(trimmed, "surface").as_deref() == Some("true"),
            implemented: value(trimmed, "implemented").as_deref() == Some("true"),
            internal: value(trimmed, "internal").as_deref() == Some("true"),
            rejected: value(trimmed, "rejected"),
            sample: value(trimmed, "sample"),
            note: value(trimmed, "note"),
        });
    }
    out
}

/// 从一行 JSON 里取一个键的值；字符串去引号，非字符串原样（`true`/`null`）。
fn value(line: &str, key: &str) -> Option<String> {
    let at = line.find(&format!("\"{key}\":"))? + key.len() + 3;
    let rest = line[at..].trim_start();
    if let Some(stripped) = rest.strip_prefix('"') {
        let mut out = String::new();
        let mut chars = stripped.chars();
        while let Some(ch) = chars.next() {
            match ch {
                '"' => break,
                '\\' => {
                    if let Some(next) = chars.next() {
                        out.push(next);
                    }
                }
                other => out.push(other),
            }
        }
        return Some(out);
    }
    let end = rest.find([',', '}']).unwrap_or(rest.len());
    Some(rest[..end].trim().to_string())
}

#[test]
fn commands_table_matches_the_parser() {
    let table = entries(&read("docs/data/commands.json"));
    assert!(table.len() > 40, "table not parsed: {} rows", table.len());

    let mut problems = Vec::new();

    // 1) 表里说收的，解析器必须真收——用表里那条 sample 断言。
    for entry in &table {
        if !entry.implemented || entry.rejected.is_some() {
            continue;
        }
        let Some(sample) = &entry.sample else {
            // 危险动词走 Kernel 五步（另有测试），内部指令没有表面写法。
            if matches!(entry.via.as_str(), "danger") || entry.internal {
                continue;
            }
            problems.push(format!("{}: implemented but has no sample", entry.bash));
            continue;
        };
        if matches!(entry.via.as_str(), "danger") {
            // 危险动词不进 `parse`：它们走 Kernel 的五步授权，另有测试。
            continue;
        }
        match machine::parse(&format!("{sample}\n")) {
            Ok(steps) => {
                let live = steps
                    .iter()
                    .filter(|step| !matches!(step, machine::Step::Unsupported { .. }))
                    .count();
                if live == 0 {
                    // `cd` 是解析期指令：它改的是后续行的前缀，本身不产 Step。
                    if entry.bash != "cd" {
                        problems.push(format!(
                            "{}: sample {sample:?} parsed to nothing but Unsupported",
                            entry.bash
                        ));
                    }
                }
            }
            Err(error) => problems.push(format!(
                "{}: sample {sample:?} does not parse: {error}",
                entry.bash
            )),
        }
    }

    // 2) 表里说拒的，解析器必须真拒。
    for entry in &table {
        if entry.rejected.is_none() {
            continue;
        }
        let probe = format!("{} x\n", entry.bash);
        let accepted = match machine::parse(&probe) {
            Ok(steps) => steps
                .iter()
                .any(|step| !matches!(step, machine::Step::Unsupported { .. })),
            Err(_) => false,
        };
        if accepted {
            problems.push(format!(
                "{}: rejected in the table but the parser takes it",
                entry.bash
            ));
        }
    }

    // 3) 没实现又没理由的行只能有一条：`vacuum`（等对象库引用计数）。
    for entry in &table {
        if entry.implemented || entry.rejected.is_some() {
            continue;
        }
        if entry.bash != "vacuum" {
            problems.push(format!(
                "{}: neither implemented nor rejected, and it is not a known gap",
                entry.bash
            ));
        }
    }

    // 4) 表面动词表与表里的 `bash` 首词必须互相覆盖。
    //    `pipeline` 的行（`|`、`tee`）是管道语法，不是动词，不参与这项。
    let mut documented: BTreeSet<String> = BTreeSet::new();
    for entry in &table {
        if entry.surface && entry.via != "pipeline" {
            documented.insert(
                entry
                    .bash
                    .split_whitespace()
                    .next()
                    .unwrap_or("")
                    .to_string(),
            );
        }
    }
    for verb in documented.iter() {
        if *verb == "./NAME" {
            continue;
        }
        if !machine::is_surface_verb(verb) {
            problems.push(format!("{verb}: in the table, missing from the verb set"));
        }
    }
    for verb in machine::surface_verbs() {
        if !documented.contains(verb) {
            problems.push(format!("{verb}: in the verb set, missing from the table"));
        }
    }

    problems.sort();
    problems.dedup();
    assert!(
        problems.is_empty(),
        "doc/code drift ({}):\n{}",
        problems.len(),
        problems.join("\n")
    );
}

/// 每个真实存在的小节都要有对应的字段，避免「加了行忘了填」。
#[test]
fn commands_table_has_no_half_filled_rows() {
    let table = entries(&read("docs/data/commands.json"));
    let mut problems = Vec::new();
    for entry in &table {
        if !entry.implemented && entry.rejected.is_none() && entry.note.is_none() {
            problems.push(format!("{}: gaps must explain themselves", entry.bash));
        }
        if entry.implemented && entry.rejected.is_some() {
            problems.push(format!("{}: implemented and rejected at once", entry.bash));
        }
    }
    assert!(problems.is_empty(), "{}", problems.join("\n"));
}

#[test]
fn git_table_matches_the_admitting_code() {
    // docs/detail/06-tools.md 的「命令集」表是唯一的 git 子命令清单，代码里的
    // LOCAL/NETWORK 两张表必须与它一致：文档说收的，classify_git 必须收；
    // 文档说拒的，classify_git 必须拒。
    let text = read("docs/detail/06-tools.md");
    let rows = table_rows(&text, "### 命令集");

    let mut admitted = Vec::new();
    let mut refused = Vec::new();
    for row in &rows {
        let Some(command) = row.first() else { continue };
        let Some(disposition) = row.get(2) else {
            continue;
        };
        for word in backticked_words(command) {
            // 带参数的写法（`checkout -- <path>`、`rebase --exec`）只说「这个词能收」；
            // 参数本身的限制由各自模块的单元测试管。
            let Some(head) = word.split_whitespace().next() else {
                continue;
            };
            if head.starts_with('-') || head.contains(':') || head.contains('/') {
                continue;
            }
            // 拒的那几行里混着「带某个开关才拒」的写法，跳过它——
            // 否则会把「rebase --exec 拒」读成「rebase 拒」。
            if disposition.contains("拒") && word.contains(' ') {
                continue;
            }
            if disposition.contains("拦截") {
                admitted.push(head.to_string());
            } else if disposition.contains("拒") {
                refused.push(head.to_string());
            }
        }
    }
    assert!(
        admitted.len() > 20 && refused.len() > 5,
        "git table not parsed: {} admitted, {} refused",
        admitted.len(),
        refused.len()
    );

    let argv = |word: &str| vec![word.to_string()];
    let mut drift = Vec::new();
    for word in &admitted {
        if external::classify_git(&argv(word)).is_err() {
            drift.push(format!(
                "docs say `git {word}` is admitted, but classify_git refuses it"
            ));
        }
    }
    for word in &refused {
        if external::classify_git(&argv(word)).is_ok() {
            drift.push(format!(
                "docs say `git {word}` is refused, but classify_git admits it"
            ));
        }
    }
    drift.sort();
    drift.dedup();
    assert!(drift.is_empty(), "doc/code drift:\n{}", drift.join("\n"));
}

/// 从某个小标题开始、到下一个 `###` 前，把 markdown 表格读成 `Vec<Vec<String>>`。
fn table_rows(text: &str, heading: &str) -> Vec<Vec<String>> {
    let mut rows = Vec::new();
    let mut inside = false;
    for line in text.lines() {
        if line.starts_with("### ") || line.starts_with("## ") {
            if inside {
                break;
            }
            inside = line.trim() == heading;
            continue;
        }
        if !inside || !line.trim_start().starts_with('|') {
            continue;
        }
        let cells: Vec<String> = line
            .trim()
            .trim_matches('|')
            .split('|')
            .map(|cell| cell.trim().to_string())
            .collect();
        // 跳过表头与分隔行。
        if cells
            .iter()
            .all(|cell| cell.chars().all(|ch| ch == '-' || ch == ':' || ch == ' '))
        {
            continue;
        }
        if cells.first().map(|cell| cell == "命令").unwrap_or(false) {
            continue;
        }
        rows.push(cells);
    }
    rows
}

fn backticked_words(cell: &str) -> Vec<String> {
    let mut out = Vec::new();
    let mut rest = cell;
    while let Some(start) = rest.find('`') {
        let after = &rest[start + 1..];
        let Some(end) = after.find('`') else { break };
        out.push(after[..end].trim().to_string());
        rest = &after[end + 1..];
    }
    out
}

// ------------------------------------------------------------ 需求指针

/// 一条表行：ID、九列、所在行号。
struct RequirementRow {
    id: String,
    cells: Vec<String>,
    line: usize,
}

/// 从一张九列需求表里读出所有 `<prefix><两位数字>` 行。
///
/// 列数不对就当场红：表形状变了必须被看见，不能靠「过滤掉看不懂的行」静默通过。
fn requirement_rows(relative: &str, prefix: char) -> Vec<RequirementRow> {
    let text = read(relative);
    let mut rows = Vec::new();
    for (index, line) in text.lines().enumerate() {
        let cells = table_cells(line);
        if cells.is_empty() {
            continue;
        }
        let id = cells[0].clone();
        // 只要第一格以 `P`／`R` 开头、后面全是数字，就当需求行；
        // ID 形状不对要当场红，不能因为「看不懂」而静默漏掉一行。
        if !id.starts_with(prefix) || id.len() < 2 || !id[1..].chars().all(|ch| ch.is_ascii_digit())
        {
            continue;
        }
        assert!(
            id.len() == 3,
            "{relative}:{}: 需求 ID {id:?} 不是 {prefix}<两位数字>（表形状变了）",
            index + 1
        );
        assert!(
            cells.len() == 9,
            "{relative}:{}: {id} 应有 9 个数据列，实际 {}（表形状变了）",
            index + 1,
            cells.len()
        );
        rows.push(RequirementRow {
            id,
            cells,
            line: index + 1,
        });
    }
    rows
}

fn project_rows() -> Vec<RequirementRow> {
    requirement_rows("docs/requirements/project.md", 'P')
}

/// 文本里所有 `[Rdd]`／`[Pdd]` 标签（返回 `R01` 这种，不含方括号）。
fn requirement_tags(text: &str) -> Vec<String> {
    let chars: Vec<char> = text.chars().collect();
    let mut out = Vec::new();
    let mut index = 0;
    while index + 4 < chars.len() {
        if chars[index] == '['
            && matches!(chars[index + 1], 'R' | 'P')
            && chars[index + 2].is_ascii_digit()
            && chars[index + 3].is_ascii_digit()
            && chars[index + 4] == ']'
        {
            out.push(chars[index + 1..index + 4].iter().collect());
            index += 5;
        } else {
            index += 1;
        }
    }
    out
}

/// 删掉一行里的行内代码（`` `…` ``）：把词放进反引号是引用，不是立规。
fn strip_inline_code(line: &str) -> String {
    let mut out = String::new();
    let mut rest = line.to_string();
    loop {
        let Some(start) = rest.find('`') else {
            out.push_str(&rest);
            return out;
        };
        out.push_str(&rest[..start]);
        let after = rest[start + 1..].to_string();
        let Some(end) = after.find('`') else {
            out.push_str(&rest[start..]);
            return out;
        };
        rest = after[end + 1..].to_string();
    }
}

/// 活跃层＝根 `README.md` / `ROADMAP.md` + `docs/` 一层的 md（不递归）。
fn active_docs() -> Vec<PathBuf> {
    let mut out = Vec::new();
    for name in ["README.md", "ROADMAP.md"] {
        let path = root().join(name);
        if path.is_file() {
            out.push(path);
        }
    }
    let docs = root().join("docs");
    let entries =
        std::fs::read_dir(&docs).unwrap_or_else(|error| panic!("read {}: {error}", docs.display()));
    for entry in entries.flatten() {
        let path = entry.path();
        if path.is_file() && path.extension().map(|ext| ext == "md").unwrap_or(false) {
            out.push(path);
        }
    }
    out.sort();
    out
}

const FORBIDDEN_MODALS: [&str; 9] = [
    "必须",
    "不得",
    "禁止",
    "只能",
    "一律",
    "不许",
    "不允许",
    "shall",
    "should",
];

/// P13：规则只活在两张需求表里，活跃文档只描述和指路。
///
/// 这里同时查四端：情态词为零、每份至少一条指针、每条指针都落到表行、
/// 每条 P 行的第 7 列（Feature）指回拥有它的文档且那份文档里有这个 `[P##]`。
/// 任一端断掉即红——否则「文档说了算」和「表说了算」会各说各话。
#[test]
fn active_docs_cite_requirements() {
    let docs = active_docs();
    assert!(
        docs.len() >= 5,
        "活跃文档只找到 {} 份（README/ROADMAP/docs 一层），测试不能空跑",
        docs.len()
    );
    let texts: Vec<(String, String)> = docs
        .iter()
        .map(|path| {
            let relative = path
                .strip_prefix(root())
                .unwrap_or(path)
                .display()
                .to_string();
            let text = std::fs::read_to_string(path)
                .unwrap_or_else(|error| panic!("read {relative}: {error}"));
            (relative, text)
        })
        .collect();

    let project = project_rows();
    let features = requirement_rows("docs/requirements/features.md", 'R');
    assert!(
        project.len() >= 15,
        "docs/requirements/project.md 只解析出 {} 行（应 ≥ 15），表形状变了",
        project.len()
    );
    for (index, row) in project.iter().enumerate() {
        let expected = format!("P{:02}", index + 1);
        assert_eq!(
            row.id, expected,
            "docs/requirements/project.md:{}: ID 不连续，应为 {expected}，实际 {}（表形状变了）",
            row.line, row.id
        );
    }
    let project_ids: BTreeSet<String> = project.iter().map(|row| row.id.clone()).collect();
    let feature_ids: BTreeSet<String> = features.iter().map(|row| row.id.clone()).collect();

    // a. 活跃文档不出现情态词（引号与代码块里的不算）。
    let mut restated = Vec::new();
    for (relative, text) in &texts {
        let mut in_fence = false;
        for (index, line) in text.lines().enumerate() {
            if line.trim_start().starts_with("```") {
                in_fence = !in_fence;
                continue;
            }
            if in_fence {
                continue;
            }
            let stripped = strip_inline_code(line).to_lowercase();
            for token in FORBIDDEN_MODALS {
                if stripped.contains(&token.to_lowercase()) {
                    restated.push(format!("{relative}:{}: 出现情态词 {token:?}", index + 1));
                }
            }
        }
    }
    assert!(
        restated.is_empty(),
        "活跃文档立了表外的规则（P13：情态词只能出现在需求表里）：\n{}",
        restated.join("\n")
    );

    // b. 每份活跃文档至少指向一条需求。
    let mut silent = Vec::new();
    for (relative, text) in &texts {
        if requirement_tags(text).is_empty() {
            silent.push(relative.clone());
        }
    }
    assert!(
        silent.is_empty(),
        "这些活跃文档没有指向任何需求（P13：每份至少含一个 `[Rdd]`／`[Pdd]`）：\n{}",
        silent.join("\n")
    );

    // c. 每个标签都能落到对应的表行。
    let mut dangling = Vec::new();
    for (relative, text) in &texts {
        for tag in requirement_tags(text) {
            let known = if tag.starts_with('R') {
                &feature_ids
            } else {
                &project_ids
            };
            if !known.contains(&tag) {
                let table = if tag.starts_with('R') {
                    "docs/requirements/features.md"
                } else {
                    "docs/requirements/project.md"
                };
                dangling.push(format!("{relative}: [{tag}] 在 {table} 里没有对应行"));
            }
        }
    }
    assert!(
        dangling.is_empty(),
        "需求指针悬空（P13）：\n{}",
        dangling.join("\n")
    );

    // d. 每条 P 行的第 7 列指回拥有它的文档，且那份文档里有这个 `[P##]`。
    let mut broken = Vec::new();
    for row in &project {
        let feature = &row.cells[6];
        let relative = Path::new(feature);
        if relative.is_absolute() {
            broken.push(format!(
                "docs/requirements/project.md:{}: {} 的 Feature 列 {feature:?} 不是仓内相对路径",
                row.line, row.id
            ));
            continue;
        }
        let file = root().join(relative);
        match std::fs::read_to_string(&file) {
            Ok(text) => {
                let tag = format!("[{}]", row.id);
                if !text.contains(&tag) {
                    broken.push(format!(
                        "docs/requirements/project.md:{}: {} 的 Feature 指向 {feature}，但该文件里没有 {tag}",
                        row.line, row.id
                    ));
                }
            }
            Err(error) => broken.push(format!(
                "docs/requirements/project.md:{}: {} 的 Feature 指向 {feature}，文件读不到：{error}",
                row.line, row.id
            )),
        }
    }
    assert!(
        broken.is_empty(),
        "P 行的反向指针断了（P13／P11）：\n{}",
        broken.join("\n")
    );
}

/// P16：feature 页是 R 行的反向指针，两端都要能走通。
///
/// R 表说「这条需求由哪页承载」，页说「我承载的是哪条需求」；只查一端时，
/// 改 ID、换页名、把页删掉都能悄悄通过。
#[test]
fn every_feature_page_cites_its_requirement() {
    let features = requirement_rows("docs/requirements/features.md", 'R');
    let mut owner: BTreeMap<String, String> = BTreeMap::new();
    for row in &features {
        owner.insert(row.id.clone(), row.cells[6].clone());
    }

    let dir = root().join("docs").join("features");
    let mut pages = 0;
    let mut problems = Vec::new();
    let entries =
        std::fs::read_dir(&dir).unwrap_or_else(|error| panic!("read {}: {error}", dir.display()));
    for entry in entries.flatten() {
        let path = entry.path();
        let name = entry.file_name().to_string_lossy().into_owned();
        if !path.is_file() || !name.ends_with(".md") {
            continue;
        }
        if !name.starts_with('F')
            || name.len() < 4
            || !name[1..3].chars().all(|ch| ch.is_ascii_digit())
            || !name[3..].starts_with('-')
        {
            continue;
        }
        pages += 1;
        let text =
            std::fs::read_to_string(&path).unwrap_or_else(|error| panic!("{name}: read {error}"));
        let tags: Vec<String> = requirement_tags(&text)
            .into_iter()
            .filter(|tag| tag.starts_with('R'))
            .collect();
        if tags.is_empty() {
            problems.push(format!("{name}: 没有指向任何 [`Rdd`] 需求"));
            continue;
        }
        let page = &name[..3];
        for tag in tags {
            match owner.get(&tag) {
                Some(feature) if feature == page => {}
                Some(feature) => problems.push(format!(
                    "{name}: 引用了 [{tag}]，但该 R 行的 Feature 是 {feature}，不是 {page}"
                )),
                None => problems.push(format!(
                    "{name}: 引用了 [{tag}]，但 features.md 里没有这个 ID"
                )),
            }
        }
    }
    assert!(
        pages >= 10,
        "docs/features/ 只扫到 {pages} 页（应 ≥ 10），测试不能空跑"
    );
    assert!(
        problems.is_empty(),
        "feature 页与 R 表的指针断了（P16）：\n{}",
        problems.join("\n")
    );
}

/// P17：P 行的「执行体」也要真的存在，否则表里的 `代码` 列只是自述。
///
/// 每行的第 8 列必须是 `tests/<file>.rs::<fn>` 且那个文件里有 `#[test]` 和
/// `fn <fn>(`；第 9 列（见证）同样要落到一个含 `#[test]` 的 `tests/…rs`。
#[test]
fn project_rows_name_existing_tests() {
    let rows = project_rows();
    assert!(
        rows.len() >= 15,
        "docs/requirements/project.md 只解析出 {} 行（应 ≥ 15），测试不能空跑",
        rows.len()
    );

    let mut problems = Vec::new();
    for row in &rows {
        let code = &row.cells[7];
        // 严格只收 `tests/…rs::fn`。`scripts/…` 只是「替换执行体」的退路，
        // 今天没有一行这么写，所以出现即失败，而不是默默放行。
        let Some(rest) = code.strip_prefix("tests/") else {
            problems.push(format!(
                "docs/requirements/project.md:{}: {} 的代码列 {code:?} 不是 tests/<file>.rs::<fn>",
                row.line, row.id
            ));
            continue;
        };
        let Some((file, function)) = rest.split_once("::") else {
            problems.push(format!(
                "docs/requirements/project.md:{}: {} 的代码列 {code:?} 缺少 `::<fn>`",
                row.line, row.id
            ));
            continue;
        };
        if file.is_empty() || !file.ends_with(".rs") || function.is_empty() {
            problems.push(format!(
                "docs/requirements/project.md:{}: {} 的代码列 {code:?} 不是 tests/<file>.rs::<fn>",
                row.line, row.id
            ));
            continue;
        }
        let path = root().join("tests").join(file);
        match std::fs::read_to_string(&path) {
            Ok(text) => {
                if !text.contains("#[test]") {
                    problems.push(format!(
                        "docs/requirements/project.md:{}: {} 指向 {code}，但 tests/{file} 里没有 #[test]",
                        row.line, row.id
                    ));
                }
                let signature = format!("fn {function}(");
                if !text.contains(&signature) {
                    problems.push(format!(
                        "docs/requirements/project.md:{}: {} 指向 {code}，但 tests/{file} 里没有 {signature}",
                        row.line, row.id
                    ));
                }
            }
            Err(error) => problems.push(format!(
                "docs/requirements/project.md:{}: {} 指向 {code}，但 tests/{file} 读不到：{error}",
                row.line, row.id
            )),
        }

        let witness = &row.cells[8];
        if !witness.starts_with("tests/") || !witness.ends_with(".rs") {
            problems.push(format!(
                "docs/requirements/project.md:{}: {} 的见证列 {witness:?} 不是 tests/<file>.rs",
                row.line, row.id
            ));
            continue;
        }
        let path = root().join(witness);
        match std::fs::read_to_string(&path) {
            Ok(text) => {
                if !text.contains("#[test]") {
                    problems.push(format!(
                        "docs/requirements/project.md:{}: {} 的见证 {witness} 里没有 #[test]",
                        row.line, row.id
                    ));
                }
            }
            Err(error) => problems.push(format!(
                "docs/requirements/project.md:{}: {} 的见证 {witness} 读不到：{error}",
                row.line, row.id
            )),
        }
    }
    assert!(
        problems.is_empty(),
        "P 行的执行体指向了不存在的东西（P17）：\n{}",
        problems.join("\n")
    );
}
