//! 语言脚本运行门：`python FILE` / `node FILE` 的静态扫描。
//!
//! 运行脚本是合法 bash 表面，但脚本本身是逃逸口：它能起任意进程、绕开整层拦截。
//! 故运行前先按语言扫一组进程逃逸 API，命中即拒（denial）。
//! 扫描是 **denylist，不是沙箱**：字符串拼接、`getattr` 之类都能绕过，
//! 它只是给诚实 agent 的减速带；真正的边界仍是进程沙箱。

/// 被拦截的脚本语言。解释器名与扫描 token 表都挂在这里。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Lang {
    Python,
    Node,
}

impl Lang {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Python => "python",
            Self::Node => "node",
        }
    }

    /// 实际 spawn 的解释器名。
    pub fn interpreter(self) -> &'static str {
        match self {
            Self::Python => "python",
            Self::Node => "node",
        }
    }

    /// 解析期的软错误说明：这些开关本身就是逃逸形态。
    pub fn escape_note(self) -> &'static str {
        match self {
            Self::Python => "-c/-m are escapes",
            Self::Node => "-e is an escape",
        }
    }
}

/// Python 进程逃逸 API；**长的在前**，同一行命中时优先报更具体的 token。
const PYTHON_TOKENS: &[&str] = &[
    "import subprocess",
    "from subprocess",
    "multiprocessing",
    "os.posix_spawn",
    "__import__",
    "importlib",
    "os.system",
    "os.popen",
    "os.spawn",
    "os.exec",
    "os.fork",
    "ctypes",
    "eval(",
    "exec(",
    "pty",
];

/// Node 进程逃逸 API；同样长的在前。
const NODE_TOKENS: &[&str] = &[
    "process.binding",
    "worker_threads",
    "child_process",
    "spawnSync",
    "execFile",
    "execSync",
    ".spawn(",
];

pub fn tokens(lang: Lang) -> &'static [&'static str] {
    match lang {
        Lang::Python => PYTHON_TOKENS,
        Lang::Node => NODE_TOKENS,
    }
}

/// 纯子串扫描（不引 regex）：返回首个命中 `(行号 1 起算, token)`。
/// 行内按最长优先的 token 顺序找，故一行里既有 `import subprocess` 又有
/// `os.system` 时，报的是前者。
pub fn scan(lang: Lang, source: &str) -> Option<(usize, &'static str)> {
    for (offset, line) in source.lines().enumerate() {
        if let Some(token) = tokens(lang)
            .iter()
            .copied()
            .find(|token| line.contains(token))
        {
            return Some((offset + 1, token));
        }
    }
    None
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn python_clean_file_has_no_hit() {
        assert_eq!(scan(Lang::Python, "print(1)\n"), None);
    }

    #[test]
    fn python_escape_api_is_caught_with_line() {
        assert_eq!(
            scan(Lang::Python, "x = 1\nimport subprocess\nos.system('x')\n"),
            Some((2, "import subprocess"))
        );
    }

    #[test]
    fn node_child_process_is_caught() {
        assert_eq!(
            scan(Lang::Node, "const cp = require('child_process');\n"),
            Some((1, "child_process"))
        );
        assert_eq!(scan(Lang::Node, "console.log(1);\n"), None);
    }

    /// 同一行多个 token：长表在前，报更具体的那个。
    #[test]
    fn longest_token_wins_within_a_line() {
        assert_eq!(
            scan(Lang::Python, "os.system('x'); import subprocess\n"),
            Some((1, "import subprocess"))
        );
    }
}
