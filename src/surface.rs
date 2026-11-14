//! 保护面：世界到底收哪些路径。
//!
//! 默认全收（子树里的一切都属于被保护的部分），文件里逐行**排除**派生结果，
//! 用 `!` 反向保留。语法照 `.gitignore` 的意思：行序即优先级，最后一条命中的胜。
//!
//! 声明放在 `<state>/surface`，不放世界里：它是这台机器的策略，不是项目内容。
//! 空目录不在世界模型里，所以「保留一个空目录」这件事做不到——`!` 只能保住
//! 有字节的东西；真要占位就得有个文件，与 `.gitkeep` 同理，不自造标记。
//!
//! 模式里可以带通配：`*` 吃掉一段不含 `/` 的字符，`?` 吃掉一个不含 `/` 的字符，
//! 末尾的 `/**` 表示「这个前缀以及它下面的一切」。没有通配的模式仍按前缀算，
//! 连它下面的一起算；有通配的模式只对整条相对路径，除非末尾写了 `/**`。

use std::fs;
use std::io;
use std::path::Path;

/// 一条规则怎么命中：前缀，或者通配模式。
#[derive(Debug, Clone, PartialEq, Eq)]
enum Matcher {
    /// 不含通配：这个前缀本身，以及它下面的一切。
    Prefix(String),
    /// 含通配：`tail` 为真，说明末尾是 `/**`，前缀底下也算。
    Glob { pattern: String, tail: bool },
}

/// 一条规则：排除，或者反向保留。
#[derive(Debug, Clone, PartialEq, Eq)]
struct Rule {
    keep: bool,
    matcher: Matcher,
}

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct Surface {
    rules: Vec<Rule>,
}

impl Surface {
    /// 从 `<state>/surface` 读；没有这个文件就是「全收」。
    pub fn load(state_dir: &Path) -> io::Result<Self> {
        let path = state_dir.join("surface");
        match fs::read_to_string(&path) {
            Ok(text) => Ok(Self::parse(&text)),
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(Self::default()),
            Err(error) => Err(error),
        }
    }

    pub fn parse(text: &str) -> Self {
        let mut rules = Vec::new();
        for line in text.lines() {
            let line = line.trim();
            if line.is_empty() || line.starts_with('#') {
                continue;
            }
            let (keep, pattern) = match line.strip_prefix('!') {
                Some(rest) => (true, rest.trim()),
                None => (false, line),
            };
            let Some(matcher) = compile(pattern) else {
                continue;
            };
            rules.push(Rule { keep, matcher });
        }
        Self { rules }
    }

    /// 工具自己声明写哪儿。放在文件规则**之前**，所以文件里的 `!` 能翻回来。
    pub fn with_derived(self, derived: &[&str]) -> Self {
        let mut rules: Vec<Rule> = derived
            .iter()
            .filter_map(|pattern| {
                Some(Rule {
                    keep: false,
                    matcher: compile(pattern)?,
                })
            })
            .collect();
        rules.extend(self.rules);
        Self { rules }
    }

    /// 这个路径进不进世界。行序即优先级，最后一条命中的胜。
    pub fn protects(&self, path: &str) -> bool {
        let mut protected = true;
        for rule in &self.rules {
            if hits(path, &rule.matcher) {
                protected = rule.keep;
            }
        }
        protected
    }

    pub fn is_empty(&self) -> bool {
        self.rules.is_empty()
    }
}

/// 把一行模式变成匹配器。末尾的 `/` 只是「连同底下」的意思，去掉。
fn compile(pattern: &str) -> Option<Matcher> {
    let pattern = pattern.trim_end_matches('/').trim_start_matches("./");
    if pattern.is_empty() {
        return None;
    }
    let pattern = pattern.replace('\\', "/");
    if !pattern.contains('*') && !pattern.contains('?') {
        return Some(Matcher::Prefix(pattern));
    }
    // 末尾的 `**`（含 `/**`）是「这个前缀以及它下面的一切」。
    if let Some(base) = pattern.strip_suffix("**") {
        return Some(Matcher::Glob {
            pattern: base.trim_end_matches('/').to_string(),
            tail: true,
        });
    }
    Some(Matcher::Glob {
        pattern,
        tail: false,
    })
}

fn hits(path: &str, matcher: &Matcher) -> bool {
    match matcher {
        Matcher::Prefix(prefix) => path == prefix || path.starts_with(&format!("{prefix}/")),
        Matcher::Glob {
            pattern,
            tail: false,
        } => glob(pattern, path),
        Matcher::Glob {
            pattern,
            tail: true,
        } => {
            // 前缀本身命中也算；否则看它是不是某个祖先。
            if pattern.is_empty() || glob(pattern, path) {
                return true;
            }
            path.match_indices('/')
                .any(|(at, _)| glob(pattern, &path[..at]))
        }
    }
}

fn glob(pattern: &str, name: &str) -> bool {
    glob_bytes(pattern.as_bytes(), name.as_bytes())
}

/// 手写通配：`*` 与 `?` 都不跨 `/`。
fn glob_bytes(pattern: &[u8], name: &[u8]) -> bool {
    let Some(&head) = pattern.first() else {
        return name.is_empty();
    };
    match head {
        b'*' => {
            let rest = &pattern[1..];
            for at in 0..=name.len() {
                if glob_bytes(rest, &name[at..]) {
                    return true;
                }
                // `*` 不能跨过分隔符：只试到下一个 `/` 为止。
                if at < name.len() && name[at] == b'/' {
                    break;
                }
            }
            false
        }
        b'?' => !name.is_empty() && name[0] != b'/' && glob_bytes(&pattern[1..], &name[1..]),
        this => !name.is_empty() && name[0] == this && glob_bytes(&pattern[1..], &name[1..]),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn empty_surface_protects_everything() {
        let surface = Surface::default();
        assert!(surface.protects("src/main.rs"));
        assert!(surface.protects("target/debug/app.exe"));
    }

    #[test]
    fn declaration_excludes_and_keep_reverses() {
        let surface = Surface::parse(
            "# 派生结果\n\
             target/\n\
             node_modules\n\
             !target/keep.txt\n",
        );
        assert!(!surface.protects("target/debug/app.exe"));
        assert!(!surface.protects("node_modules/x/index.js"));
        assert!(surface.protects("target/keep.txt"));
        assert!(surface.protects("src/main.rs"));
    }

    #[test]
    fn last_match_wins() {
        let surface = Surface::parse("target/\n!target/\n");
        assert!(surface.protects("target/debug/app.exe"));
        let surface = Surface::parse("!target/\ntarget/\n");
        assert!(!surface.protects("target/debug/app.exe"));
    }

    #[test]
    fn tool_defaults_go_before_the_file_so_keep_wins() {
        let surface = Surface::parse("!target/keep.txt\n").with_derived(&["target"]);
        assert!(!surface.protects("target/debug/app.exe"));
        assert!(surface.protects("target/keep.txt"));
    }

    #[test]
    fn missing_file_means_protect_everything() {
        let dir = std::env::temp_dir().join(format!("reassay-surface-{}", std::process::id()));
        let _ = fs::remove_dir_all(&dir);
        fs::create_dir_all(&dir).unwrap();
        assert!(Surface::load(&dir).unwrap().is_empty());
        fs::write(dir.join("surface"), "target/\n").unwrap();
        assert!(!Surface::load(&dir).unwrap().protects("target/x"));
        let _ = fs::remove_dir_all(dir);
    }

    #[test]
    fn green_bare_name_still_excludes_a_whole_subtree() {
        let surface = Surface::parse("target\n");
        assert!(!surface.protects("target"));
        assert!(!surface.protects("target/debug/app.exe"));
        assert!(surface.protects("targets/debug/app.exe"));
    }

    #[test]
    fn green_trailing_slash_still_means_the_subtree() {
        let surface = Surface::parse("target/\n");
        assert!(!surface.protects("target"));
        assert!(!surface.protects("target/debug/app.exe"));
    }

    #[test]
    fn green_star_glob_matches_only_top_level() {
        let surface = Surface::parse("*.o\n");
        assert!(!surface.protects("a.o"));
        assert!(surface.protects("src/a.o"));
        assert!(surface.protects("a.c"));
    }

    #[test]
    fn green_star_glob_is_one_level() {
        let surface = Surface::parse("src/*.o\n");
        assert!(!surface.protects("src/a.o"));
        assert!(surface.protects("src/x/a.o"));
        assert!(surface.protects("other/a.o"));
    }

    #[test]
    fn green_question_matches_exactly_one_character() {
        let surface = Surface::parse("?.o\n");
        assert!(!surface.protects("a.o"));
        assert!(surface.protects("ab.o"));
        assert!(surface.protects(".o"));
        assert!(surface.protects("x/a.o"));
    }

    #[test]
    fn green_double_star_suffix_matches_deep_paths() {
        let surface = Surface::parse("build/**\n");
        assert!(!surface.protects("build"));
        assert!(!surface.protects("build/x"));
        assert!(!surface.protects("build/x/y/z"));
        assert!(surface.protects("builds/x"));
    }

    #[test]
    fn green_last_match_wins_when_glob_and_literal_overlap() {
        let surface = Surface::parse("src/*.o\n!src/a.o\n");
        assert!(surface.protects("src/a.o"));
        assert!(!surface.protects("src/b.o"));
        let surface = Surface::parse("src/a.o\n!src/*.o\n");
        assert!(surface.protects("src/a.o"));
        assert!(surface.protects("src/b.o"));
        let surface = Surface::parse("!src/a.o\nsrc/*.o\n");
        assert!(!surface.protects("src/a.o"));
        assert!(!surface.protects("src/b.o"));
    }

    #[test]
    fn green_keep_beats_tool_derived_glob() {
        let surface = Surface::parse("!target/keep.txt\n").with_derived(&["target/**"]);
        assert!(!surface.protects("target/debug/app.exe"));
        assert!(surface.protects("target/keep.txt"));
    }

    /// 注释与空行不是规则：只有它们时面板是空的（`is_empty` 是给调用方看的信号）。
    #[test]
    fn green_comments_and_blank_lines_are_not_rules() {
        assert!(Surface::parse("# 只是注释\n").is_empty());
        assert!(Surface::parse("\n\n  \t\n").is_empty());
        assert!(Surface::parse("").is_empty());
        assert!(!Surface::parse("target/\n").is_empty());
        // 注释行不能变成一条「永远命中不了」的规则而把面板撑起来。
        let surface = Surface::parse("# target/\n");
        assert!(surface.is_empty());
        assert!(surface.protects("target/x"));
    }

    /// `load` 只在**文件不存在**时当作「全收」；别的读错误必须原样报上去，
    /// 否则权限问题会安静地变成「这个世界没有保护面」。
    #[test]
    fn red_load_only_swallows_not_found() -> std::io::Result<()> {
        let root = std::env::temp_dir().join(format!(
            "reassay-surface-{}-{}",
            std::process::id(),
            std::time::SystemTime::now()
                .duration_since(std::time::UNIX_EPOCH)
                .map(|d| d.as_nanos())
                .unwrap_or(0)
        ));
        let _ = std::fs::remove_dir_all(&root);
        std::fs::create_dir_all(&root)?;
        // 没有 `surface`：全收。
        let empty = Surface::load(&root)?;
        assert!(empty.is_empty());
        assert!(empty.protects("anything"));
        // `surface` 是个目录：读不出来，但**不是** NotFound，得报错。
        std::fs::create_dir_all(root.join("surface"))?;
        assert!(
            Surface::load(&root).is_err(),
            "a broken surface must not become empty"
        );
        // 正常文件照样读。
        std::fs::remove_dir_all(root.join("surface"))?;
        std::fs::write(root.join("surface"), b"target/\n")?;
        let loaded = Surface::load(&root)?;
        assert!(!loaded.protects("target/x"));
        let _ = std::fs::remove_dir_all(&root);
        Ok(())
    }
}
