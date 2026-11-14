//! 引号感知的**词法切分**：一行 → [`Token`] 序列，所有动词共用这一份。
//!
//! 只切分，不展开：变量、通配、命令替换都不在范围内；未加引号的 `;`、
//! `&&`、`$(...)`、反引号一律拒绝——放过它们就等于放过「真 shell」。
//!
//! 规则（POSIX 子集）：
//! - 未加引号的空白分词，连续空白折叠；空行＝空序列；
//! - `'...'` 全字面、无转义；`"..."` 除 `\"`/`\\` 外全字面；
//! - 引号外的 `\` 转义下一个字符（含空格）；
//! - `""`/`''` 产生空词（`echo ""` 打一行空行）；
//! - 未加引号的 `>`/`>>` 是重定向 token，加引号的按字面进词；
//! - 未加引号的 `|` 是管道 token，加引号的按字面进词；`||` 仍是自由 shell；
//! - 不配对的引号、结尾悬空的 `\` 一律报错。

use std::io;

/// 一行切出的词法单元。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Token {
    /// 已解引号、已处理转义的普通词。
    Word(String),
    /// 未加引号的 `>`。
    Redirect,
    /// 未加引号的 `>>`。
    RedirectAppend,
    /// 未加引号的 `|`。
    Pipe,
}

/// 切分一行。错误由 `machine` 降级成运行期停步（`Step::Unsupported`）。
pub fn split(line: &str) -> io::Result<Vec<Token>> {
    let mut tokens = Vec::new();
    let mut word = String::new();
    let mut in_word = false;
    let mut chars = line.chars().peekable();
    while let Some(c) = chars.next() {
        match c {
            ' ' | '\t' => flush(&mut tokens, &mut word, &mut in_word),
            '>' => {
                flush(&mut tokens, &mut word, &mut in_word);
                if chars.peek() == Some(&'>') {
                    chars.next();
                    tokens.push(Token::RedirectAppend);
                } else {
                    tokens.push(Token::Redirect);
                }
            }
            '\'' => {
                in_word = true;
                loop {
                    match chars.next() {
                        Some('\'') => break,
                        Some(ch) => word.push(ch),
                        None => return Err(invalid("unbalanced single quote")),
                    }
                }
            }
            '"' => {
                in_word = true;
                loop {
                    match chars.next() {
                        Some('"') => break,
                        Some('\\') => match chars.next() {
                            Some('"') => word.push('"'),
                            Some('\\') => word.push('\\'),
                            Some(other) => {
                                word.push('\\');
                                word.push(other);
                            }
                            None => return Err(invalid("trailing backslash")),
                        },
                        Some(ch) => word.push(ch),
                        None => return Err(invalid("unbalanced double quote")),
                    }
                }
            }
            '\\' => {
                in_word = true;
                match chars.next() {
                    Some(ch) => word.push(ch),
                    None => return Err(invalid("trailing backslash")),
                }
            }
            '|' => {
                if chars.peek() == Some(&'|') {
                    return Err(free_shell());
                }
                flush(&mut tokens, &mut word, &mut in_word);
                tokens.push(Token::Pipe);
            }
            ';' => return Err(invalid("multi-statement ; rejected")),
            // bash 里裸 `&` 就是控制符（后台），不是文件名的一部分。只拒 `&&`
            // 会把 `a & b` 读成一个叫 `a & b` 的词——那是在悄悄改语义。
            '&' => return Err(free_shell()),
            // `$` 只有后面跟展开起始符时才是特殊字符（`$(`, `${`, `$NAME`…）；
            // `$` 后面是 `/` 或空格时 bash 也当字面量，这里照做。
            '$' if chars.peek().is_some_and(|next| is_expansion_start(*next)) => {
                return Err(free_shell())
            }
            '`' => return Err(free_shell()),
            other => {
                in_word = true;
                word.push(other);
            }
        }
    }
    flush(&mut tokens, &mut word, &mut in_word);
    Ok(tokens)
}

fn flush(tokens: &mut Vec<Token>, word: &mut String, in_word: &mut bool) {
    if !*in_word {
        return;
    }
    tokens.push(Token::Word(std::mem::take(word)));
    *in_word = false;
}

fn free_shell() -> io::Error {
    invalid("free-shell construct rejected; intercepted bash only")
}

/// bash 里 `$` 后面跟这些字符才算展开起始（`$(`, `${`, `$NAME`, `$?`, `$#`…）。
/// 其它情况（`s/$/x/` 的 `$`、行尾的 `$`）bash 也当字面量，这里照做。
fn is_expansion_start(ch: char) -> bool {
    ch.is_ascii_alphanumeric()
        || matches!(
            ch,
            '(' | '{' | '_' | '#' | '?' | '@' | '*' | '!' | '$' | '-'
        )
}

fn invalid(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn words(line: &str) -> Vec<String> {
        split(line)
            .unwrap()
            .into_iter()
            .map(|token| match token {
                Token::Word(word) => word,
                other => panic!("expected word, got {other:?}"),
            })
            .collect()
    }

    #[test]
    fn empty_line_and_collapsed_separators() {
        assert!(split("").unwrap().is_empty());
        assert!(split(" \t  ").unwrap().is_empty());
        assert_eq!(words("  a\t b   c "), ["a", "b", "c"]);
    }

    #[test]
    fn single_quotes_are_literal() {
        assert_eq!(
            words(r#"echo 'a b $x \n "q"'"#),
            ["echo", r#"a b $x \n "q""#]
        );
    }

    #[test]
    fn double_quotes_only_escape_quote_and_backslash() {
        assert_eq!(
            words(r#"echo "a \"b\" \\ $c \n""#),
            ["echo", r#"a "b" \ $c \n"#]
        );
    }

    #[test]
    fn backslash_escapes_outside_quotes() {
        assert_eq!(words(r"cp a\ b c"), ["cp", "a b", "c"]);
        assert_eq!(words(r"echo \> f"), ["echo", ">", "f"]);
    }

    #[test]
    fn empty_quotes_produce_an_empty_word() {
        assert_eq!(words(r#"echo "" ''"#), ["echo", "", ""]);
        assert_eq!(words(r#"a''b"#), ["ab"]);
    }

    #[test]
    fn unquoted_redirects_are_tokens() {
        assert_eq!(
            split("echo a > f").unwrap(),
            vec![
                Token::Word("echo".into()),
                Token::Word("a".into()),
                Token::Redirect,
                Token::Word("f".into()),
            ]
        );
        assert_eq!(
            split("echo a >> f").unwrap(),
            vec![
                Token::Word("echo".into()),
                Token::Word("a".into()),
                Token::RedirectAppend,
                Token::Word("f".into()),
            ]
        );
        // 贴着词的 `>`/`>>` 仍是重定向（bash 同样切）。
        assert_eq!(
            split("a>f").unwrap(),
            vec![
                Token::Word("a".into()),
                Token::Redirect,
                Token::Word("f".into()),
            ]
        );
        assert_eq!(
            split("a>>f").unwrap(),
            vec![
                Token::Word("a".into()),
                Token::RedirectAppend,
                Token::Word("f".into()),
            ]
        );
    }

    #[test]
    fn quoted_redirects_stay_literal_text() {
        assert_eq!(words(r#"echo "a > b""#), ["echo", "a > b"]);
        assert_eq!(words(r"echo 'x >> y'"), ["echo", "x >> y"]);
    }

    #[test]
    fn unquoted_pipes_are_tokens() {
        assert_eq!(
            split("echo a | wc -l").unwrap(),
            vec![
                Token::Word("echo".into()),
                Token::Word("a".into()),
                Token::Pipe,
                Token::Word("wc".into()),
                Token::Word("-l".into()),
            ]
        );
        // 贴着词的 `|` 同样是管道。
        assert_eq!(
            split("a|b").unwrap(),
            vec![
                Token::Word("a".into()),
                Token::Pipe,
                Token::Word("b".into()),
            ]
        );
        // 引号内是字面量，不是管道。
        assert_eq!(words(r#"echo "a | b""#), ["echo", "a | b"]);
    }

    #[test]
    fn free_shell_outside_quotes_is_rejected() {
        for line in ["a || b", "a; b", "a && b", "echo $(x)", "echo `x`"] {
            assert!(split(line).is_err(), "accepted free shell: {line:?}");
        }
    }

    /// bash 里裸 `&` 是控制符（后台），不是文件名的一部分。只拒 `&&` 会把
    /// `a & b` 读成一个叫 `a & b` 的词——那是把控制符悄悄变成文件名。
    #[test]
    fn a_bare_ampersand_is_free_shell_not_a_word() {
        for line in ["a & b", "echo a&b", "echo a &"] {
            assert!(
                split(line).is_err(),
                "accepted background operator: {line:?}"
            );
        }
        // 引号内仍是字面量。
        assert_eq!(words(r#"echo "a & b""#), ["echo", "a & b"]);
        assert_eq!(words("echo 'a & b'"), ["echo", "a & b"]);
    }

    /// `$` 只在跟展开起始符时特殊；`s/$/x/`、行尾 `$` 在 bash 里也是字面量。
    /// 认不出展开就拒，比按字面量写下去更接近 bash。
    #[test]
    fn dollar_is_special_only_before_an_expansion() {
        for line in [
            "echo $HOME",
            "echo ${x}",
            "echo $((1+2))",
            "echo $?",
            "echo $1",
            "echo $_x",
        ] {
            assert!(split(line).is_err(), "accepted expansion: {line:?}");
        }
        assert_eq!(words("echo s/$/x/"), ["echo", "s/$/x/"]);
        assert_eq!(words("echo a$ b"), ["echo", "a$", "b"]);
        assert_eq!(words("echo 100$"), ["echo", "100$"]);
    }

    #[test]
    fn unbalanced_quote_and_trailing_backslash_are_rejected() {
        for line in [r#"echo "abc"#, "echo 'abc", r"cp a\", r#"echo "abc\"#] {
            assert!(split(line).is_err(), "accepted malformed line: {line:?}");
        }
        assert_eq!(
            split(r"cp a\").unwrap_err().to_string(),
            "trailing backslash"
        );
        assert_eq!(
            split("echo 'x").unwrap_err().to_string(),
            "unbalanced single quote"
        );
        assert_eq!(
            split("echo \"x").unwrap_err().to_string(),
            "unbalanced double quote"
        );
    }
}
