//! `sed -i` 的最小面：`s///[g]`、`Nd`、`Nc`。
//! 行号 **1 起算**（与 `sed 2d` 一致；`sed` 的 `0` 是特殊地址，不支持）。
//! 每个被改的行单独成为一条行级指令，逆元只含该行原文。

use crate::fs_workspace::FsWorkspace;
use crate::instruction::{Command, Doc};
use std::io;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Op {
    Subst {
        pattern: String,
        replacement: String,
        global: bool,
    },
    Delete {
        line: u64,
    },
    Change {
        line: u64,
        text: String,
    },
}

pub fn parse(script: &str) -> io::Result<Op> {
    let script = script.trim();
    if let Some(rest) = script.strip_prefix('s') {
        let sep = rest
            .chars()
            .next()
            .ok_or_else(|| invalid("s needs a separator, e.g. s/a/b/"))?;
        let parts: Vec<&str> = rest[sep.len_utf8()..].split(sep).collect();
        if parts.len() < 2 {
            return Err(invalid("s needs pattern and replacement"));
        }
        let flag = parts.get(2).copied().unwrap_or("");
        if !flag.is_empty() && flag != "g" {
            return Err(invalid("only the g flag is supported"));
        }
        return Ok(Op::Subst {
            pattern: parts[0].to_string(),
            replacement: parts[1].to_string(),
            global: flag == "g",
        });
    }
    let digits: String = script.chars().take_while(char::is_ascii_digit).collect();
    if digits.is_empty() {
        return Err(invalid("sed address must be a line number"));
    }
    let line: u64 = digits.parse().map_err(|_| invalid("bad line number"))?;
    if line == 0 {
        return Err(invalid("line 0 is not a line (lines are 1-based)"));
    }
    match script[digits.len()..].chars().next() {
        Some('d') => Ok(Op::Delete { line }),
        Some('c') => Ok(Op::Change {
            line,
            text: script[digits.len() + 1..].to_string(),
        }),
        _ => Err(invalid("only d and c are supported after an address")),
    }
}

/// 求值：返回要执行的指令序列（已按行号排序，删除按从后往前以免错位）。
pub fn commands(workspace: &FsWorkspace, path: &str, script: &str) -> io::Result<Vec<Command>> {
    let op = parse(script)?;
    let doc = Doc::parse(&workspace.read_bytes(path)?)?;
    match op {
        Op::Subst {
            pattern,
            replacement,
            global,
        } => {
            let mut out = Vec::new();
            for (index, line) in doc.lines.iter().enumerate() {
                let next = if global {
                    line.replace(&pattern, &replacement)
                } else {
                    line.replacen(&pattern, &replacement, 1)
                };
                if next != *line {
                    let number = index as u64 + 1;
                    out.push(Command::sed_subst(path, number, number, next.as_bytes()));
                }
            }
            Ok(out)
        }
        Op::Change { line, text } => {
            if line > doc.count() {
                return Err(invalid("sed address past end of file"));
            }
            Ok(vec![Command::sed_subst(path, line, line, text.as_bytes())])
        }
        Op::Delete { line } => {
            if line > doc.count() {
                return Err(invalid("sed address past end of file"));
            }
            Ok(vec![Command::sed_delete(path, line, line)])
        }
    }
}

fn invalid(message: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_parse_subst_forms() {
        assert_eq!(
            parse("s/a/b/").unwrap(),
            Op::Subst {
                pattern: "a".into(),
                replacement: "b".into(),
                global: false
            }
        );
        assert_eq!(
            parse("s/a/b/g").unwrap(),
            Op::Subst {
                pattern: "a".into(),
                replacement: "b".into(),
                global: true
            }
        );
    }

    #[test]
    fn green_parse_address_forms() {
        assert_eq!(parse("2d").unwrap(), Op::Delete { line: 2 });
        assert_eq!(
            parse("3c hello").unwrap(),
            Op::Change {
                line: 3,
                text: " hello".into()
            }
        );
    }

    #[test]
    fn red_rejects_zero_and_bad_flag() {
        assert!(parse("0d").is_err());
        assert!(parse("s/a/b/x").is_err());
        assert!(parse("hello").is_err());
    }
}
