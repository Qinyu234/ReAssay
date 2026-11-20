//! F23 引用树：谁引用了谁。纯函数，可丢可重算。
//!
//! 输入是 `(path, bytes)` 集合，输出两个方向；不读盘、不落链、不改世界。
//! 边上只放**真实存在**的文件（`known` 由调用方给），因为引用树是投影不是真相：
//! 缺一条边只是少画一条线，编一个节点却会让人以为那个文件存在（F23 反例③）。
//! 同理，认边规则刻意保守——动态拼接的路径、看不懂的语法一律不猜。

use std::collections::{BTreeMap, BTreeSet};

/// 两个方向都是排好序、去过重的相邻表：`by_source` 是正向，`by_target` 是反向。
#[derive(Debug, Default, Clone, PartialEq, Eq)]
pub struct Index {
    pub by_source: BTreeMap<String, Vec<String>>,
    pub by_target: BTreeMap<String, Vec<String>>,
}

/// 一个源文件正文里指向的路径（已解析、已规范化、只留真实存在的目标）。
///
/// `known` 是唯一的“世界”入口：调用方拿文件集合判断目标在不在。
/// 这里不碰文件系统，所以同样的字节永远得到同样的边。
pub fn extract(source: &str, text: &str, known: &dyn Fn(&str) -> bool) -> Vec<String> {
    let source_norm = normalize_path("", source).unwrap_or_else(|| source.to_string());
    let base = base_dir(&source_norm);
    let mut out = BTreeSet::new();

    // 自引用不进图：一个文件的正文提到自己，不是“谁引用了它”。
    let mut keep = |target: Option<String>| {
        if let Some(path) = target {
            if path != source_norm {
                out.insert(path);
            }
        }
    };

    scan_markdown(base, text, known, &mut keep);
    scan_wiki(base, text, known, &mut keep);
    scan_mentions(base, text, known, &mut keep);
    scan_imports(base, text, known, &mut keep);

    out.into_iter().collect()
}

/// 全部文件 → 两个方向的索引。`files` 是 `(path, bytes)` 集合。
///
/// 先按路径排序再建索引：`by_source` / `by_target` 是 `BTreeMap`，但反向表里的
/// 出现顺序取决于遍历顺序，排序才能让“同一集合、不同输入顺序”逐字节相等（F23 正例⑤）。
pub fn index<'a>(files: impl IntoIterator<Item = (&'a str, &'a [u8])>) -> Index {
    let mut ordered: Vec<(&str, &[u8])> = files.into_iter().collect();
    ordered.sort_by(|left, right| left.0.cmp(right.0));
    ordered.dedup_by(|left, right| left.0 == right.0);

    let known_set: BTreeSet<&str> = ordered.iter().map(|(path, _)| *path).collect();
    let known = |path: &str| known_set.contains(path);

    let mut by_source = BTreeMap::new();
    let mut by_target: BTreeMap<String, Vec<String>> = BTreeMap::new();
    for (path, bytes) in &ordered {
        // 非 UTF-8 只影响“这一行看不懂”，不该让整个索引失败。
        let text = String::from_utf8_lossy(bytes);
        let targets = extract(path, &text, &known);
        for target in &targets {
            by_target
                .entry(target.clone())
                .or_default()
                .push((*path).to_string());
        }
        by_source.insert((*path).to_string(), targets);
    }
    for sources in by_target.values_mut() {
        sources.sort();
        sources.dedup();
    }
    Index {
        by_source,
        by_target,
    }
}

pub fn forward(index: &Index, path: &str) -> Vec<String> {
    index.by_source.get(path).cloned().unwrap_or_default()
}

pub fn reverse(index: &Index, path: &str) -> Vec<String> {
    index.by_target.get(path).cloned().unwrap_or_default()
}

type Keep<'a> = dyn FnMut(Option<String>) + 'a;

/// 行内 markdown 链接：`[label](target)`。图片 `![x](y)` 也认——它同样指向一个文件。
fn scan_markdown(base: &str, text: &str, known: &dyn Fn(&str) -> bool, keep: &mut Keep<'_>) {
    let mut cursor = 0;
    while let Some(offset) = text[cursor..].find("](") {
        let start = cursor + offset + 2;
        let Some(close) = text[start..].find(')') else {
            break;
        };
        let raw = &text[start..start + close];
        keep(resolve_reference(base, markdown_target(raw), known));
        cursor = start + close + 1;
    }
}

/// `[[target]]` / `[[target|label]]`：先找 `target`，再退到 `target.md`。
/// 尖括号里跨行的东西不当作 wiki 链接。
fn scan_wiki(base: &str, text: &str, known: &dyn Fn(&str) -> bool, keep: &mut Keep<'_>) {
    let mut cursor = 0;
    while let Some(offset) = text[cursor..].find("[[") {
        let start = cursor + offset + 2;
        let Some(close) = text[start..].find("]]") else {
            break;
        };
        let inner = &text[start..start + close];
        cursor = start + close + 2;
        if inner.contains('\n') {
            continue;
        }
        let target = inner.split('|').next().unwrap_or("").trim();
        if target.is_empty() {
            continue;
        }
        // `target` 存在就用它，否则才退到 `target.md`（wiki 的省略扩展名习惯）。
        if let Some(path) = resolve_reference(base, target, known) {
            keep(Some(path));
        } else {
            keep(resolve_reference(base, &format!("{target}.md"), known));
        }
    }
}

/// `@path` 提及：`@` 紧跟一个含 `/` 或 `.` 的 token；邮箱里的 `@` 不算。
fn scan_mentions(base: &str, text: &str, known: &dyn Fn(&str) -> bool, keep: &mut Keep<'_>) {
    for (offset, ch) in text.char_indices() {
        if ch != '@' {
            continue;
        }
        if let Some(previous) = text[..offset].chars().next_back() {
            // `me@example.com` 不是文件提及；`@` 前面是路径字符时也只是正文。
            if previous.is_alphanumeric()
                || previous == '_'
                || previous == '@'
                || previous == '.'
                || previous == '-'
            {
                continue;
            }
        }
        let token: String = text[offset + 1..]
            .chars()
            .take_while(|c| !c.is_whitespace() && !"<>\"'`()[]{},;:".contains(*c))
            .collect();
        let token =
            token.trim_end_matches(|c: char| matches!(c, '.' | ',' | ';' | ':' | '!' | '?'));
        if !(token.contains('/') || token.contains('.')) {
            continue;
        }
        keep(resolve_reference(base, token, known));
    }
}

/// 代码导入。只有行首（trim 后）是关键字才算——正文里提一句 `import` 不产生边。
fn scan_imports(base: &str, text: &str, known: &dyn Fn(&str) -> bool, keep: &mut Keep<'_>) {
    for line in text.lines() {
        let trimmed = line.trim();
        if trimmed.is_empty() {
            continue;
        }

        if let Some(rest) = keyword_rest(trimmed, "require") {
            let inner = rest.trim_start();
            let inner = inner.strip_prefix('(').unwrap_or(inner);
            if let Some(quoted) = first_quoted(inner) {
                keep(resolve_reference(base, quoted, known));
            }
            continue;
        }

        // Python：`from X import ...`。先于 `import` 判断，否则前缀会被吃掉。
        if let Some(rest) = keyword_rest(trimmed, "from") {
            let mut words = rest.split_whitespace();
            if let (Some(module), Some("import")) = (words.next(), words.next()) {
                keep(resolve_module(base, module, known));
            }
            continue;
        }

        if let Some(rest) = keyword_rest(trimmed, "import") {
            for part in rest.split(',') {
                let token = part.split_whitespace().next().unwrap_or("");
                keep(resolve_module(base, token, known));
            }
            continue;
        }

        // Rust：`use a::b;`。`use a::{b, c}` / 通配不猜——展开要靠编译器，不靠这里。
        if let Some(rest) = keyword_rest(trimmed, "use") {
            let rest = rest.trim();
            if rest.contains('{') || rest.contains('*') {
                continue;
            }
            let token = rest.split_whitespace().next().unwrap_or("");
            keep(resolve_module(base, token, known));
        }
    }
}

/// 关键字后必须跟空白或 `(`，这样 `user` / `importlib` 不会被误认成关键字。
fn keyword_rest<'a>(line: &'a str, keyword: &str) -> Option<&'a str> {
    let rest = line.strip_prefix(keyword)?;
    match rest.chars().next() {
        None => Some(rest),
        Some(ch) if ch.is_whitespace() || ch == '(' => Some(rest),
        _ => None,
    }
}

/// 行内链接 target：去标题、去尖括号；`#fragment` 与 scheme 在 `resolve_reference` 里丢。
fn markdown_target(raw: &str) -> &str {
    let raw = strip_angle(raw.trim());
    raw.split_whitespace().next().unwrap_or("")
}

/// 路径解析：相对源文件目录、规范化，只有 `known` 说在才算数。
fn resolve_reference(base: &str, raw: &str, known: &dyn Fn(&str) -> bool) -> Option<String> {
    let raw = strip_angle(raw.trim());
    if raw.is_empty() || has_scheme(raw) {
        return None;
    }
    let target = raw.split('#').next().unwrap_or("");
    let path = normalize_path(base, target)?;
    if known(&path) {
        Some(path)
    } else {
        None
    }
}

/// 模块名 → 文件。点号转路径；带引号的相对写法走路径解析；第一个存在的候选胜出。
fn resolve_module(base: &str, raw: &str, known: &dyn Fn(&str) -> bool) -> Option<String> {
    // Rust 的 `use a::b;` 会把分号带进来；模块名本身不含分号。
    let raw = raw.trim().trim_end_matches(';').trim();
    if raw.is_empty() {
        return None;
    }
    if let Some(inner) = strip_quotes(raw) {
        return resolve_reference(base, inner, known);
    }
    // Rust 的 `::` 与 Python 的 `.` 在这里是同一件事：一段模块路径。
    let module = raw.replace("::", ".");
    if module.contains('/') || module.contains('\\') {
        return resolve_reference(base, &module, known);
    }
    // 相对导入（`from .app import`）需要知道包根，这里不猜。
    if module.starts_with('.') || module.ends_with('.') || module.contains(':') {
        return None;
    }
    let stem = module.replace('.', "/");
    if stem.is_empty() {
        return None;
    }
    let candidates = [
        stem.clone(),
        format!("{stem}.py"),
        format!("{stem}.ts"),
        format!("{stem}.js"),
        format!("{stem}.rs"),
        format!("{stem}/index.ts"),
    ];
    for candidate in candidates {
        if let Some(path) = normalize_path(base, &candidate) {
            if known(&path) {
                return Some(path);
            }
        }
    }
    None
}

/// 规范化：反斜杠转 `/`、折叠 `//`、吃掉 `./`、弹掉 `a/../b`。
/// 根外（`..` 弹空）或绝对路径一律拒绝——宁可漏，也不指向目录外。
fn normalize_path(base: &str, raw: &str) -> Option<String> {
    let raw = raw.replace('\\', "/");
    if raw.starts_with('/') {
        return None;
    }
    let mut segments: Vec<&str> = base.split('/').filter(|part| !part.is_empty()).collect();
    for part in raw.split('/') {
        match part {
            "" | "." => {}
            ".." => {
                segments.pop()?;
            }
            part => {
                // 冒号段只可能是盘符或 scheme 残留，两者都不是仓库内路径。
                if part.contains(':') {
                    return None;
                }
                segments.push(part);
            }
        }
    }
    if segments.is_empty() {
        return None;
    }
    Some(segments.join("/"))
}

fn base_dir(path: &str) -> &str {
    match path.rfind('/') {
        Some(index) => &path[..index],
        None => "",
    }
}

fn strip_angle(value: &str) -> &str {
    if value.len() >= 2 && value.starts_with('<') && value.ends_with('>') {
        &value[1..value.len() - 1]
    } else {
        value
    }
}

fn strip_quotes(value: &str) -> Option<&str> {
    let mut chars = value.chars();
    let quote = chars.next()?;
    if quote != '"' && quote != '\'' {
        return None;
    }
    let rest = &value[quote.len_utf8()..];
    rest.strip_suffix(quote)
}

/// `http:` / `mailto:` 之类整条都不是文件路径，直接丢。
fn has_scheme(raw: &str) -> bool {
    let mut chars = raw.chars();
    match chars.next() {
        Some(ch) if ch.is_ascii_alphabetic() => {}
        _ => return false,
    }
    for ch in chars {
        match ch {
            ':' => return true,
            ch if ch.is_ascii_alphanumeric() || ch == '+' || ch == '-' || ch == '.' => {}
            _ => return false,
        }
    }
    false
}

fn first_quoted(text: &str) -> Option<&str> {
    let offset = text.find(|c: char| c == '"' || c == '\'')?;
    let quote = text[offset..].chars().next()?;
    let rest = &text[offset + quote.len_utf8()..];
    let close = rest.find(quote)?;
    Some(&rest[..close])
}

#[cfg(test)]
mod tests {
    use super::*;

    fn predicate<'a>(files: &'a [&'a str]) -> impl Fn(&str) -> bool + 'a {
        move |path: &str| files.contains(&path)
    }

    #[test]
    fn resolves_relative_to_source_dir() {
        let known = predicate(&["docs/b.md", "b.md"]);
        assert_eq!(
            extract("docs/a.md", "[x](b.md)", &known),
            vec!["docs/b.md".to_string()]
        );
        assert_eq!(
            extract("docs/a.md", "[x](../b.md)", &known),
            vec!["b.md".to_string()]
        );
    }

    #[test]
    fn drops_fragments_schemes_and_self() {
        let known = predicate(&["a.md", "b.md"]);
        assert!(extract("a.md", "[x](https://example.com/y)", &known).is_empty());
        assert!(extract("a.md", "[x](#anchor)", &known).is_empty());
        assert!(extract("a.md", "[x](a.md)", &known).is_empty());
        assert_eq!(
            extract("a.md", "[x](b.md#part)", &known),
            vec!["b.md".to_string()]
        );
    }

    #[test]
    fn rejects_escapes_and_absolute_paths() {
        let known = predicate(&["b.md", "a/b.md"]);
        assert!(extract("a/x.md", "[x](../../b.md)", &known).is_empty());
        assert!(extract("a/x.md", "[x](/b.md)", &known).is_empty());
        assert_eq!(
            extract("a/x.md", "[x](./b/../b.md)", &known),
            vec!["a/b.md".to_string()]
        );
    }

    #[test]
    fn recognises_wiki_and_mentions_and_imports() {
        let known = predicate(&["b.md", "src/app.py", "src/lib.rs"]);
        assert_eq!(extract("a.md", "[[b]]", &known), vec!["b.md".to_string()]);
        assert_eq!(
            extract("a.md", "[[b|见 b]]", &known),
            vec!["b.md".to_string()]
        );
        assert_eq!(
            extract("a.md", "见 @src/app.py", &known),
            vec!["src/app.py".to_string()]
        );
        assert_eq!(
            extract("a.md", "from src.app import greet", &known),
            vec!["src/app.py".to_string()]
        );
        assert_eq!(
            extract("a.md", "use src::lib;", &known),
            vec!["src/lib.rs".to_string()]
        );
        assert_eq!(
            extract("a.md", "const x = require(\"./b.md\")", &known),
            Vec::<String>::new()
        );
        assert_eq!(
            extract("src/a.js", "require(\"../b.md\")", &known),
            vec!["b.md".to_string()]
        );
    }
}
