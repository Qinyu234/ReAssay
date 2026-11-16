//! 属性测试与模糊测试：**不引入依赖**，用固定种子的 PRNG（xorshift64*）。
//!
//! 与单元测试的分工：单元测试给具体例子（读得懂，能当文档）；这里给**不变量**
//! （读不完，但能找出反例）。样本由种子决定，失败时打印种子与输入，可原样重放：
//!
//! ```text
//! $env:REASSAY_FUZZ_ITERS="200000"; cargo test --test property
//! ```
//!
//! 默认 2000 轮，够在本地测试里跑完；调大只在需要挖的时候做。
//! 这里断言的都是**对外的不变量**，不复制实现：要么是 `parse`/`decode` 这类
//! 不可信输入的「不崩」性质，要么是编解码往返，要么是文档里写死的行为。

use reassay::instruction::{self, StoredEvent};
use reassay::machine;
use reassay::shellwords::{self, Token};
use reassay::sql_subset;
use reassay::surface::Surface;
use std::panic::{catch_unwind, AssertUnwindSafe};

// ---------------------------------------------------------------- PRNG

/// xorshift64*：一个够用的确定性随机源。种子由测试固定，所以结果可复现。
struct Prng(u64);

impl Prng {
    fn new(seed: u64) -> Self {
        // 0 是 xorshift 的不动点，必须避开。
        Self(if seed == 0 {
            0x9E37_79B9_7F4A_7C15
        } else {
            seed
        })
    }

    fn next_u64(&mut self) -> u64 {
        let mut x = self.0;
        x ^= x >> 12;
        x ^= x << 25;
        x ^= x >> 27;
        self.0 = x;
        x.wrapping_mul(0x2545_F491_4F6C_DD1D)
    }

    fn below(&mut self, n: usize) -> usize {
        (self.next_u64() % n as u64) as usize
    }

    fn pick<'a, T>(&mut self, items: &'a [T]) -> &'a T {
        &items[self.below(items.len())]
    }

    fn text(&mut self, alphabet: &[char], max_len: usize) -> String {
        let len = self.below(max_len + 1);
        (0..len).map(|_| *self.pick(alphabet)).collect()
    }

    fn bytes(&mut self, max_len: usize) -> Vec<u8> {
        let len = self.below(max_len + 1);
        (0..len).map(|_| (self.next_u64() & 0xFF) as u8).collect()
    }
}

fn iterations() -> usize {
    std::env::var("REASSAY_FUZZ_ITERS")
        .ok()
        .and_then(|text| text.parse().ok())
        .filter(|n| *n > 0)
        .unwrap_or(2000)
}

/// 跑一次，崩了就把种子和输入原样报出来——不然模糊测试的反例无法复现。
fn attempt<T>(label: &str, seed: u64, shown: &str, body: impl FnOnce() -> T) -> T {
    match catch_unwind(AssertUnwindSafe(body)) {
        Ok(value) => value,
        Err(_) => panic!("{label} panicked on seed={seed} input={shown:?}"),
    }
}

/// 合法世界路径的字符集：没有点开头、没有分隔符换名、没有控制字符。
/// 控制字符单独在 `fs_workspace` 里测，因为它要先被模型拒绝。
const PATH_ALPHABET: &[char] = &[
    'a', 'b', 'z', '0', '9', '_', '-', '.', 'A', 'Z', '中', '文', '~', '+',
];

fn random_path(prng: &mut Prng) -> String {
    let parts = 1 + prng.below(3);
    let mut words = Vec::new();
    for _ in 0..parts {
        // 点开头、点结尾的组件会被模型拒绝；路径生成器只造能进世界的。
        let mut word = prng.text(PATH_ALPHABET, 6);
        if word.is_empty() || word.starts_with('.') || word.ends_with('.') {
            word = format!("f{}", prng.below(100));
        }
        words.push(word);
    }
    words.join("/")
}

// ---------------------------------------------------------------- shellwords

#[test]
fn fuzz_shellwords_split_never_panics() {
    // 引号、反斜杠、重定向挤在一起，是最容易越界的地方。
    let alphabet: Vec<char> = "\"'\\<>| \t\na\r\u{7f}x".chars().collect();
    for seed in 0..iterations() as u64 {
        let mut prng = Prng::new(seed.wrapping_mul(0x9E37_79B9).wrapping_add(17));
        for _ in 0..8 {
            let line = prng.text(&alphabet, 24);
            attempt("split", seed, &line, || {
                let _ = shellwords::split(&line);
            });
        }
    }
}

#[test]
fn property_shellwords_plain_words_roundtrip() {
    // 不含任何特殊字符的一段词，切出来就是一个 Word，内容原样。
    for seed in 0..iterations() as u64 {
        let mut prng = Prng::new(seed);
        let word = prng.text(PATH_ALPHABET, 8);
        if word.is_empty() {
            continue;
        }
        let tokens = shellwords::split(&word).expect("plain word must split");
        assert_eq!(
            tokens,
            vec![Token::Word(word.clone())],
            "seed={seed} word={word:?}"
        );
    }
}

#[test]
fn property_shellwords_redirect_run_together() {
    // `a>b` 与 `a > b` 等价：重定向紧贴也得分得开（bash 就这样）。
    for seed in 0..iterations() as u64 {
        let mut prng = Prng::new(seed);
        let word = random_path(&mut prng);
        let tight = format!("cat {word}>{word}");
        let loose = format!("cat {word} > {word}");
        assert_eq!(
            shellwords::split(&tight).unwrap(),
            shellwords::split(&loose).unwrap(),
            "seed={seed} tight={tight:?}"
        );
    }
}

// ---------------------------------------------------------------- machine::parse

/// 能正常解析的行。模糊测试从这些行出发做变异——**贴着判定边界**探，
/// 比纯随机串有效得多：随机串几乎全在边界外面，测不到分支。
const VALID_LINES: &[&str] = &[
    "cat a.txt",
    "ls -a",
    "rm a.txt",
    "cp a.txt b.txt",
    "mv a.txt b.txt",
    "touch a.txt",
    "grep -n x *.txt",
    "glob *.txt",
    "head -n 3 a.txt",
    "tail a.txt",
    "wc -l a.txt",
    "du",
    "truncate -s 4 a.txt",
    "diff a.txt b.txt",
    "sed -i s/a/b/ a.txt",
    "mkdir d",
    "rmdir d",
    "echo hi > a.txt",
    "echo hi >> a.txt",
    "cat a.txt | wc -l",
    "cat a.txt | tee b.txt",
    "git status",
    "cargo build",
    "python a.py",
    "node a.js",
];

#[test]
fn fuzz_machine_parse_never_panics() {
    // 任意文本进来都不许崩：解析器是唯一的输入边界，崩一次就是一次 DoS。
    let words = [
        "cat",
        "ls",
        "rm",
        "cp",
        "mv",
        "sed",
        "echo",
        "grep",
        "if",
        "then",
        "fi",
        "|",
        "-i",
        "-n",
        ">",
        ">>",
        "$(",
        "`",
        "&&",
        "git",
        "cargo",
        "python",
        "sql",
        "[",
        "]",
        "..",
        "/",
        "a.txt",
        "s/a/b/",
        "--hard",
        "0",
        "999999999999999999999",
    ];
    let noise: Vec<char> = "\"'\\<>| \t\n[](){};:$`*\u{0}\u{1f}".chars().collect();
    // 生成器本身也要被检查：全收或全拒都说明样本退化了，测试就没在测东西。
    let mut accepted = 0usize;
    let mut rejected = 0usize;
    for seed in 0..iterations() as u64 {
        let mut prng = Prng::new(seed.wrapping_mul(31).wrapping_add(7));
        for _ in 0..6 {
            let line = match prng.below(3) {
                0 => {
                    let count = prng.below(6);
                    (0..count)
                        .map(|_| *prng.pick(&words))
                        .collect::<Vec<_>>()
                        .join(" ")
                }
                1 => prng.text(&noise, 30),
                _ => {
                    let base = *prng.pick(VALID_LINES);
                    mutate(&mut prng, base)
                }
            };
            // `parse` 是「总量函数」：坏行不返回 Err，而是降级成 `Unsupported` 步
            // （fail-closed 在运行期）。所以这里数的是「至少一步能变成真指令」。
            let outcome = attempt("parse", seed, &line, || {
                machine::parse(&line)
                    .map(|steps| {
                        steps
                            .iter()
                            .any(|step| !matches!(step, machine::Step::Unsupported { .. }))
                    })
                    .unwrap_or(false)
            });
            if outcome {
                accepted += 1;
            } else {
                rejected += 1;
            }
        }
    }
    let total = accepted + rejected;
    assert!(
        accepted * 10 > total && rejected * 10 > total,
        "samples degenerated: {accepted} accepted, {rejected} rejected of {total}"
    );
}

/// 对一行做一次小变异：换词、删词、加词、改一个字符。多数变异仍应能解析。
fn mutate(prng: &mut Prng, line: &str) -> String {
    let mut parts: Vec<String> = line.split(' ').map(str::to_string).collect();
    match prng.below(5) {
        0 if parts.len() > 1 => {
            parts.remove(prng.below(parts.len()));
        }
        1 => {
            let at = prng.below(parts.len() + 1);
            parts.insert(
                at,
                prng.pick(&["x", "-i", ">", "|", "0", "a b"]).to_string(),
            );
        }
        2 => {
            let at = prng.below(parts.len());
            parts[at] = parts[at].to_uppercase();
        }
        3 => {
            let at = prng.below(parts.len());
            if let Some(ch) = parts[at].pop() {
                parts[at].push(if ch == 'a' { 'b' } else { 'a' });
            }
        }
        _ => {
            let at = prng.below(parts.len());
            parts[at] = format!("{}-{}", parts[at], prng.below(9));
        }
    }
    parts.join(" ")
}

#[test]
fn property_machine_parse_is_total_on_valid_lines() {
    // 文档里列出的表面动词，给足参数就一定能解析成 Step（不是 Unsupported）。
    let valid = [
        "cat a.txt",
        "ls -a",
        "rm a.txt",
        "cp a.txt b.txt",
        "mv a.txt b.txt",
        "touch a.txt",
        "grep -n x *.txt",
        "glob *.txt",
        "head -n 3 a.txt",
        "tail a.txt",
        "wc -l a.txt",
        "du",
        "truncate -s 4 a.txt",
        "diff a.txt b.txt",
        "sed -i s/a/b/ a.txt",
        "mkdir d",
        "rmdir d",
        "echo hi > a.txt",
        "echo hi >> a.txt",
        "cat a.txt | wc -l",
        "cat a.txt | tee b.txt",
        "git status",
        "cargo build",
    ];
    for line in valid {
        let steps = machine::parse(line).unwrap_or_else(|error| panic!("{line:?}: {error}"));
        assert!(!steps.is_empty(), "{line:?} produced no step");
        for step in &steps {
            assert!(
                !matches!(step, machine::Step::Unsupported { .. }),
                "{line:?} degraded to Unsupported: {step:?}"
            );
            let (verb, _) = machine::describe(step);
            assert!(!verb.is_empty(), "{line:?} described with an empty verb");
        }
    }
}

#[test]
fn property_machine_parse_refuses_shell_escapes() {
    // 判据第 1 句：没有记账出口的效应在入口就拒。这些一条都不能被解析成 Step。
    let refused = [
        "bash -c ls",
        "sh -c ls",
        "zsh -c ls",
        "wget https://example.com",
        // `curl` 不再是逃逸：它被收成只读子集，要 `Net`。这里换成它真的会拒的形状。
        "curl -d a=1 https://example.com",
        "curl file:///C:/Windows",
        "sudo rm a.txt",
        "api get /x",
        "chmod 755 a.txt",
        "chown root a.txt",
        "ln -s a.txt b.txt",
        "go generate",
        "mvn package",
        "gradle build",
        "npm run",
        "npm run build extra",
        "npx create-app",
        "pnpm install",
    ];
    for line in refused {
        match machine::parse(line) {
            Err(_) => {}
            Ok(steps) => {
                // `parse` 允许把非法行降级成 Unsupported（fail-closed），但那不算通过。
                assert!(
                    steps
                        .iter()
                        .all(|step| matches!(step, machine::Step::Unsupported { .. })),
                    "{line:?} must be refused, got {steps:?}"
                );
            }
        }
    }
}

// ---------------------------------------------------------------- 链上的不可信输入

#[test]
fn fuzz_instruction_decode_pair_never_panics() {
    // 链是文件，能被改。解码任意字节都不许崩，只能 Err。
    let alphabet: Vec<char> = "fs.redirect\t\\n\u{1f}0123456789abcdefz中-"
        .chars()
        .collect();
    for seed in 0..iterations() as u64 {
        let mut prng = Prng::new(seed.wrapping_mul(0x5DEECE66D).wrapping_add(3));
        for _ in 0..6 {
            let raw = prng.text(&alphabet, 40);
            attempt("decode_pair", seed, &raw, || {
                let _ = instruction::decode_pair(&raw);
            });
        }
    }
}

#[test]
fn property_instruction_pair_roundtrip() {
    // 编码再解码必须回到同一对指令：内容里什么字节都有，包括非法 UTF-8。
    for seed in 0..iterations() as u64 {
        let mut prng = Prng::new(seed.rotate_left(13) | 1);
        let forward = random_command(&mut prng);
        let inverse = random_command(&mut prng);
        let shown = format!("{forward:?} / {inverse:?}");
        let decoded = attempt("roundtrip", seed, &shown, || {
            let encoded = instruction::encode_pair(&forward, &inverse);
            instruction::decode_pair(&encoded)
        });
        let (left, right) = decoded.unwrap_or_else(|error| panic!("seed={seed}: {error}"));
        assert_eq!(left, forward, "seed={seed} forward lost");
        assert_eq!(right, inverse, "seed={seed} inverse lost");
    }
}

fn random_command(prng: &mut Prng) -> StoredEvent {
    let path = random_path(prng);
    let other = random_path(prng);
    match prng.below(8) {
        0 => StoredEvent::redirect(path, prng.bytes(8)),
        1 => StoredEvent::append_redirect(path, prng.bytes(8)),
        2 => StoredEvent::rm(path),
        3 => StoredEvent::rm_undo(path),
        4 => StoredEvent::cp(path, other),
        5 => StoredEvent::mv(path, other),
        6 => StoredEvent::sed_subst(
            path,
            prng.below(5) as u64,
            prng.below(5) as u64,
            prng.bytes(4),
        ),
        _ => StoredEvent::sed_delete(path, prng.below(5) as u64, prng.below(5) as u64),
    }
}

// ---------------------------------------------------------------- SQL 白名单

#[test]
fn fuzz_sql_parse_never_panics() {
    let alphabet: Vec<char> = "insert updat delecsele * ; ' \" ( ) , = tbl x 01 -- \u{7f}"
        .chars()
        .collect();
    for seed in 0..iterations() as u64 {
        let mut prng = Prng::new(seed.wrapping_mul(0x1000_0001B3).wrapping_add(1));
        for _ in 0..6 {
            let raw = prng.text(&alphabet, 48);
            attempt("sql parse", seed, &raw, || {
                let _ = sql_subset::parse(&raw);
            });
        }
    }
}

#[test]
fn property_sql_never_accepts_a_second_statement() {
    // 「;」后面再接一条，是 SQL 注入的经典形状；白名单必须整条拒掉。
    let valid = [
        "INSERT INTO profile_meta (key, value_json) VALUES ('k', '{\"v\":1}')",
        "UPDATE profile_meta SET value_json = '{\"v\":2}' WHERE key = 'k'",
        "DELETE FROM profile_meta WHERE key = 'k'",
    ];
    let smuggled = [
        "DROP TABLE profile_meta",
        "PRAGMA writable_schema=1",
        "SELECT 1",
    ];
    for head in valid {
        for tail in smuggled {
            let joined = format!("{head}; {tail}");
            assert!(
                sql_subset::parse(&joined).is_err(),
                "chained statement must be refused: {joined:?}"
            );
        }
    }
}

#[test]
fn property_sql_render_roundtrips_through_parse() {
    // 渲染出来的文本必须还能被同一套白名单读回去——否则入链的东西无法重放。
    let valid = [
        "INSERT INTO profile_meta (key, value_json) VALUES ('k', '{\"v\":1}')",
        "UPDATE profile_meta SET value_json = '{\"v\":2}' WHERE key = 'k'",
        "DELETE FROM profile_meta WHERE key = 'k'",
        "INSERT INTO profile_trait (name, score, evidence_json) VALUES ('x', 0.5, '{}')",
    ];
    for line in valid {
        let parsed = sql_subset::parse(line).unwrap_or_else(|error| panic!("{line:?}: {error}"));
        let rendered = sql_subset::render(&parsed);
        let again = sql_subset::parse(&rendered)
            .unwrap_or_else(|error| panic!("render of {line:?} = {rendered:?}: {error}"));
        assert_eq!(
            sql_subset::render(&again),
            rendered,
            "render is not a fixed point for {line:?}"
        );
    }
}

// ---------------------------------------------------------------- 保护面

#[test]
fn fuzz_surface_parse_never_panics() {
    let alphabet: Vec<char> = "!*/?.abc \n\t#\u{0}中".chars().collect();
    for seed in 0..iterations() as u64 {
        let mut prng = Prng::new(seed.wrapping_mul(0x9E37).wrapping_add(5));
        for _ in 0..6 {
            let rules = prng.text(&alphabet, 40);
            attempt("surface parse", seed, &rules, || {
                let surface = Surface::parse(&rules);
                let _ = surface.protects("a/b");
            });
        }
    }
}

#[test]
fn property_surface_last_match_wins() {
    // 行序即优先级：末尾追加的规则决定结果。用字面前缀当预言机，不碰通配逻辑。
    for seed in 0..iterations() as u64 {
        let mut prng = Prng::new(seed.wrapping_mul(2654435761).wrapping_add(9));
        let dir = format!("d{}", prng.below(50));
        let file = format!("{dir}/{}", random_path(&mut prng));
        let head = format!("# 注释\n{dir}/\n");
        let excluded = Surface::parse(&head);
        assert!(
            !excluded.protects(&file),
            "seed={seed} {dir}/ should exclude {file:?}"
        );
        let reopened = Surface::parse(&format!("{head}!{file}\n"));
        assert!(
            reopened.protects(&file),
            "seed={seed} trailing !{file} should win"
        );
    }
}

#[test]
fn property_surface_keep_rules_never_exclude() {
    // 只有 `!` 规则时，什么都不该被排除：默认是全收，`!` 只能把已排除的翻回来。
    for seed in 0..iterations() as u64 {
        let mut prng = Prng::new(seed.wrapping_mul(40503).wrapping_add(11));
        let mut rules = String::new();
        for _ in 0..prng.below(4) + 1 {
            rules.push('!');
            rules.push_str(&random_path(&mut prng));
            rules.push('\n');
        }
        let surface = Surface::parse(&rules);
        let probe = random_path(&mut prng);
        assert!(
            surface.protects(&probe),
            "seed={seed} keep-only rules {rules:?} excluded {probe:?}"
        );
    }
}

#[test]
fn property_derived_patterns_are_ordered_before_file_rules() {
    // 06-tools.md 的话：工具的派生面排在文件规则之前，所以文件里的 `!` 能把它翻回来。
    let surface = Surface::parse("target/**\n").with_derived(&["target"]);
    assert!(!surface.protects("target/debug/a.o"));
    let flipped = Surface::parse("!target/debug/a.o\n").with_derived(&["target"]);
    assert!(flipped.protects("target/debug/a.o"));
    let kept = Surface::parse("!target/\n").with_derived(&["target"]);
    assert!(kept.protects("target/x"));
}
