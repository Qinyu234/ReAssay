//! CRAP 报告：复杂度 × 覆盖率。**没有依赖**，只用 std。
//!
//! 一个函数最难测的地方是「分支多 + 没人走过」。CRAP 把这两件事乘起来：
//!
//! ```text
//! CRAP(m) = cc(m)^2 * (1 - cov(m))^3 + cc(m)
//! ```
//!
//! `cc` 是圈复杂度（1 + 判定点），`cov` 是这个函数里被走过的行占比。
//! cc=1 时恒等于 1（再简单也是 1）；cc 高而 cov 低会平方三次方地炸开。
//!
//! 输入是 `cargo llvm-cov --lcov --output-path target/cov.lcov --lib` 的产物：
//!
//! ```text
//! cargo llvm-cov --lib --lcov --output-path target\cov.lcov
//! cargo run --example crap -- target\cov.lcov
//! ```
//!
//! 阈值用环境变量 `CRAP_MAX`：**设了它才当门**（超过就退出码 1），不设只报告。
//!
//! 为什么默认不拦：现在最高的几项是**冻结模块**——`account.rs` 里那段 Euler6 源码
//! 生成器，它的三个用例要算 4032 步，跑覆盖率时被跳过，于是覆盖率是假的低。给一个
//! 恒红的门不如给一张能读的表；要收紧就 `CRAP_MAX=60 pwsh -File scripts/check.ps1 -Full`。

use std::collections::HashMap;
use std::fs;
use std::path::{Path, PathBuf};

fn main() {
    let path = std::env::args()
        .nth(1)
        .unwrap_or_else(|| "target/cov.lcov".to_string());
    let lcov = fs::read_to_string(&path).unwrap_or_else(|error| {
        eprintln!("read {path}: {error}\n先跑 cargo llvm-cov --lib --lcov --output-path {path}");
        std::process::exit(2);
    });
    let max: Option<f64> = std::env::var("CRAP_MAX")
        .ok()
        .and_then(|text| text.parse().ok());

    let coverage = parse_lcov(&lcov);
    let mut rows: Vec<Row> = Vec::new();
    for (file, lines) in &coverage {
        let source = match fs::read_to_string(file) {
            Ok(text) => text,
            Err(_) => continue,
        };
        // 测试代码不参与评分：它的覆盖率是「测试跑到过自己」，没有意义。
        let testing_from = test_module_line(&source);
        for function in functions(&source) {
            if let Some(bound) = testing_from {
                if function.start > bound {
                    continue;
                }
            }
            let span: Vec<(u32, u64)> = lines
                .iter()
                .filter(|(line, _)| *line >= function.start && *line <= function.end)
                .map(|(line, count)| (*line, *count))
                .collect();
            // 没有插桩行＝这段在测试构建里不存在（例如 `#[cfg(test)]` 自身）。
            if span.is_empty() {
                continue;
            }
            let hit = span.iter().filter(|(_, count)| *count > 0).count();
            let cov = hit as f64 / span.len() as f64;
            let cc = function.complexity as f64;
            let crap = cc * cc * (1.0 - cov).powi(3) + cc;
            rows.push(Row {
                file: file.clone(),
                name: function.name,
                line: function.start,
                cc: function.complexity,
                cov,
                crap,
            });
        }
    }

    rows.sort_by(|a, b| {
        b.crap
            .partial_cmp(&a.crap)
            .unwrap_or(std::cmp::Ordering::Equal)
    });
    println!(
        "{:<28} {:>4} {:>7} {:>7}  {}",
        "函数", "cc", "cover", "crap", "位置"
    );
    for row in rows.iter().take(25) {
        println!(
            "{:<28} {:>4} {:>6.0}% {:>7.1}  {}:{}",
            row.name,
            row.cc,
            row.cov * 100.0,
            row.crap,
            short(&row.file),
            row.line
        );
    }

    let total = rows.len();
    let uncovered = rows.iter().filter(|row| row.cov < 1.0).count();
    let worst = rows.first().map(|row| row.crap).unwrap_or(0.0);
    println!("\n函数 {total}，有未覆盖行 {uncovered}，最高 CRAP {worst:.1}");

    // 不设阈值时只报告：这些数字是「先动哪里」的排序，不是通过条件。
    let Some(max) = max else {
        println!("\n没设 CRAP_MAX：只报告不拦。想当门就设，例如 CRAP_MAX=60。");
        return;
    };

    let over: Vec<&Row> = rows.iter().filter(|row| row.crap > max).collect();
    if over.is_empty() {
        println!("CRAP <= {max}：全部通过");
        return;
    }
    println!("\n超过 {max} 的（要么拆函数，要么补测试）：");
    for row in &over {
        println!(
            "  {} ({}:{}) cc={} cover={:.0}% crap={:.1}",
            row.name,
            short(&row.file),
            row.line,
            row.cc,
            row.cov * 100.0,
            row.crap
        );
    }
    std::process::exit(1);
}

struct Row {
    file: PathBuf,
    name: String,
    line: u32,
    cc: u32,
    cov: f64,
    crap: f64,
}

struct Function {
    name: String,
    start: u32,
    end: u32,
    complexity: u32,
}

/// 测试模块从哪一行开始（`#[cfg(test)]` 或 `mod tests`）。之后定义的函数不计分。
fn test_module_line(source: &str) -> Option<u32> {
    let mut from = None;
    for (index, line) in source.lines().enumerate() {
        let trimmed = line.trim_start();
        if trimmed.starts_with("#[cfg(test)]") || trimmed.starts_with("mod tests") {
            from = Some(index as u32 + 1);
        }
    }
    from
}

fn short(path: &Path) -> String {
    let text = path.to_string_lossy().replace('\\', "/");
    match text.find("/src/") {
        Some(index) => text[index + 1..].to_string(),
        None => text,
    }
}

/// LCOV 里一个 `SF:` 段的 `DA:<行>,<命中次数>`；路径按小写去重（Windows 大小写无关）。
fn parse_lcov(text: &str) -> HashMap<PathBuf, Vec<(u32, u64)>> {
    let mut out: HashMap<PathBuf, Vec<(u32, u64)>> = HashMap::new();
    let mut current: Option<PathBuf> = None;
    for line in text.lines() {
        if let Some(path) = line.strip_prefix("SF:") {
            current = Some(PathBuf::from(normalize(path)));
            out.entry(current.clone().unwrap()).or_default();
            continue;
        }
        if line == "end_of_record" {
            current = None;
            continue;
        }
        let Some(rest) = line.strip_prefix("DA:") else {
            continue;
        };
        let Some(path) = current.as_ref() else {
            continue;
        };
        let mut fields = rest.split(',');
        let (Some(number), Some(count)) = (fields.next(), fields.next()) else {
            continue;
        };
        let (Ok(number), Ok(count)) = (number.parse::<u32>(), count.parse::<u64>()) else {
            continue;
        };
        out.entry(path.clone()).or_default().push((number, count));
    }
    out
}

fn normalize(path: &str) -> String {
    path.replace('\\', "/").to_ascii_lowercase()
}

/// 找出每个 `fn` 的起止行与圈复杂度。
///
/// 判断函数结束靠花括号配对；配对前先把字符串、字符、注释都抹成空格，
/// 免得 `"{"` 这种内容把深度算错。
fn functions(source: &str) -> Vec<Function> {
    let stripped = strip_noise(source);
    let lines: Vec<&str> = stripped.lines().collect();
    let raw: Vec<&str> = source.lines().collect();
    let mut out = Vec::new();
    let mut depth = 0i32;
    let mut index = 0usize;
    let mut open: Option<(String, u32, i32)> = None;
    while index < lines.len() {
        let line = lines[index];
        if open.is_none() {
            if let Some(name) = function_name(line) {
                open = Some((name, index as u32 + 1, depth));
            }
        }
        for ch in line.chars() {
            match ch {
                '{' => depth += 1,
                '}' => {
                    depth -= 1;
                    if let Some((name, start, outer)) = open.clone() {
                        if depth == outer {
                            let end = index as u32 + 1;
                            let body: String = raw[(start as usize - 1)..(end as usize)].join("\n");
                            out.push(Function {
                                name,
                                start,
                                end,
                                complexity: 1 + decisions(&body),
                            });
                            open = None;
                        }
                    }
                }
                _ => {}
            }
        }
        index += 1;
    }
    out
}

fn function_name(line: &str) -> Option<String> {
    let mut search = line;
    loop {
        let index = search.find("fn ")?;
        let before = &search[..index];
        let boundary = before
            .chars()
            .last()
            .map(|ch| !(ch.is_alphanumeric() || ch == '_'))
            .unwrap_or(true);
        if boundary {
            let rest = &search[index + 3..];
            let name: String = rest
                .chars()
                .take_while(|ch| ch.is_alphanumeric() || *ch == '_')
                .collect();
            if !name.is_empty() {
                return Some(name);
            }
            return None;
        }
        search = &search[index + 3..];
    }
}

/// 把所有字符串/字符/注释替换成空格，保留换行以维持行号。
fn strip_noise(source: &str) -> String {
    let bytes: Vec<char> = source.chars().collect();
    let mut out = String::with_capacity(source.len());
    let mut index = 0usize;
    while index < bytes.len() {
        let ch = bytes[index];
        if ch == '/' && index + 1 < bytes.len() && bytes[index + 1] == '/' {
            while index < bytes.len() && bytes[index] != '\n' {
                out.push(' ');
                index += 1;
            }
            continue;
        }
        if ch == '/' && index + 1 < bytes.len() && bytes[index + 1] == '*' {
            index += 2;
            out.push_str("  ");
            while index < bytes.len() {
                if bytes[index] == '*' && index + 1 < bytes.len() && bytes[index + 1] == '/' {
                    out.push_str("  ");
                    index += 2;
                    break;
                }
                out.push(if bytes[index] == '\n' { '\n' } else { ' ' });
                index += 1;
            }
            continue;
        }
        if ch == '"' {
            out.push(' ');
            index += 1;
            while index < bytes.len() {
                if bytes[index] == '\\' {
                    out.push_str("  ");
                    index += 2;
                    continue;
                }
                if bytes[index] == '"' {
                    out.push(' ');
                    index += 1;
                    break;
                }
                out.push(if bytes[index] == '\n' { '\n' } else { ' ' });
                index += 1;
            }
            continue;
        }
        // 字符字面量与生命周期：`'a'` 抹掉，`&'a str` 保留（后面不是闭合引号的就不是字面量）。
        if ch == '\'' {
            let closing = bytes.get(index + 2);
            if closing == Some(&'\'') {
                out.push_str("   ");
                index += 3;
                continue;
            }
            if bytes.get(index + 1) == Some(&'\\') {
                let mut scan = index + 2;
                while scan < bytes.len() && bytes[scan] != '\'' {
                    scan += 1;
                }
                while index <= scan && index < bytes.len() {
                    out.push(' ');
                    index += 1;
                }
                continue;
            }
            out.push('\'');
            index += 1;
            continue;
        }
        out.push(ch);
        index += 1;
    }
    out
}

/// 抹掉字符串和注释后，分支关键字才是真的分支，而不是文本里的一串字母。
///
/// `match` 不单独计：它的每条臂都有 `=>`，按臂计等价于按分支计，少一次重复。
/// `else if` 里的 `if ` 已经数到，不再补。
fn decisions(body: &str) -> u32 {
    let mut count = 0u32;
    for word in ["if ", "for ", "while ", "loop ", "&&", "||", "=>"] {
        count += occurrences(body, word);
    }
    count
}

fn occurrences(text: &str, needle: &str) -> u32 {
    let mut count = 0;
    let mut rest = text;
    while let Some(index) = rest.find(needle) {
        count += 1;
        rest = &rest[index + needle.len()..];
    }
    count
}
