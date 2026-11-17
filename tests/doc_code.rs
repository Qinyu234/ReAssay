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
use std::collections::BTreeSet;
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
