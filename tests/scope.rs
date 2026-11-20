//! 内核的边界不靠自觉：依赖表与文件树都是可数的，少一个依赖、多一个
//! C/C++ 翻译单元都该在门里先红，而不是等评审时才发现范围已经漂了。

use std::path::{Path, PathBuf};

fn root() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR"))
}

/// P14：根包 `reassay` 不引任何外部 crate。
///
/// 只看仓库根的 `Cargo.toml`。`crates/` 与 `desktop/` 是冻结的边车，它们的
/// 依赖属于各自的世界，不在「内核构不构建得起来」这条范围内。
#[test]
fn no_external_crate() {
    let manifest = root().join("Cargo.toml");
    let text = std::fs::read_to_string(&manifest)
        .unwrap_or_else(|error| panic!("read {}: {error}", manifest.display()));
    assert!(
        text.contains("name = \"reassay\""),
        "{}: 没解析到根包 `name = \"reassay\"`，测试不能空跑",
        manifest.display()
    );

    let mut section = String::new();
    let mut dependencies_found = false;
    let mut problems = Vec::new();
    for (index, line) in text.lines().enumerate() {
        let trimmed = line.trim();
        if trimmed.starts_with('[') && trimmed.ends_with(']') {
            section = trimmed
                .trim_matches(|ch| ch == '[' || ch == ']')
                .trim()
                .to_string();
            if section == "dependencies" {
                dependencies_found = true;
            }
            if section == "dev-dependencies" || section == "build-dependencies" {
                problems.push(format!(
                    "Cargo.toml:{}: 根包不该有 [{section}] 段",
                    index + 1
                ));
            }
            if section.starts_with("dependencies.") {
                problems.push(format!(
                    "Cargo.toml:{}: 根包不该有 [{section}] 这样的单依赖段",
                    index + 1
                ));
            }
            continue;
        }
        if section == "dependencies" && !trimmed.is_empty() && !trimmed.starts_with('#') {
            problems.push(format!(
                "Cargo.toml:{}: 根包不能有外部依赖：{trimmed}",
                index + 1
            ));
        }
    }
    assert!(
        dependencies_found,
        "Cargo.toml: 没有找到 [dependencies] 段，表形状变了"
    );
    assert!(
        problems.is_empty(),
        "根包引入了外部 crate（P14）：\n{}",
        problems.join("\n")
    );
}

/// P15：仓库里不放 C/C++ 翻译单元。
///
/// 目录清单是显式的，`target`／`node_modules` 等生成物目录跳过；文件数下限
/// 用来防止「目录改名后悄悄变成空跑」。
#[test]
fn no_c_cpp_translation_unit() {
    const SKIP: [&str; 5] = ["target", "node_modules", ".git", ".venv", "dist"];
    const BANNED: [&str; 9] = [
        ".c", ".cc", ".cpp", ".cxx", ".h", ".hpp", ".hh", ".m", ".mm",
    ];

    fn walk(dir: &Path, scanned: &mut usize, offenders: &mut Vec<String>) {
        let Ok(entries) = std::fs::read_dir(dir) else {
            return;
        };
        for entry in entries.flatten() {
            let path = entry.path();
            let name = entry.file_name().to_string_lossy().into_owned();
            if path.is_dir() {
                if SKIP.iter().any(|skip| name == *skip) {
                    continue;
                }
                walk(&path, scanned, offenders);
                continue;
            }
            if !path.is_file() {
                continue;
            }
            *scanned += 1;
            let Some(extension) = path.extension().and_then(|ext| ext.to_str()) else {
                continue;
            };
            let extension = format!(".{}", extension.to_lowercase());
            if BANNED.contains(&extension.as_str()) {
                offenders.push(
                    path.strip_prefix(root())
                        .unwrap_or(path.as_path())
                        .display()
                        .to_string(),
                );
            }
        }
    }

    let mut scanned = 0;
    let mut offenders = Vec::new();
    for dir in ["src", "tests", "examples", "fixtures", "crates"] {
        walk(&root().join(dir), &mut scanned, &mut offenders);
    }
    offenders.sort();
    assert!(
        scanned >= 50,
        "只扫到 {scanned} 个文件（应 ≥ 50），目录清单可能已经失效"
    );
    assert!(
        offenders.is_empty(),
        "发现 C/C++ 翻译单元（P15）：\n{}",
        offenders.join("\n")
    );
}
