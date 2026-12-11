use super::*;
use reassay_path::PathError;
use std::path::Path;

#[test]
fn error_messages_render_each_variant() {
    let path = FsError::from(PathError::Empty);
    assert_eq!(path.code(), "invalid_path");

    let not_found = FsError::NotFound("a/b".to_string());
    assert_eq!(not_found.code(), "not_found");
    assert!(not_found.to_string().contains("a/b"));

    let wrong_kind = FsError::WrongKind("c".to_string());
    assert_eq!(wrong_kind.code(), "wrong_kind");
    assert!(wrong_kind.to_string().contains('c'));

    let too_many = FsError::TooManyFiles(9);
    assert_eq!(too_many.code(), "too_many_files");
    assert!(too_many.to_string().contains('9'));

    let exists = FsError::Exists("dup.txt".to_string());
    assert_eq!(exists.code(), "exists");
    assert!(exists.to_string().contains("dup.txt"));

    let not_empty = FsError::NotEmpty("folder".to_string());
    assert_eq!(not_empty.code(), "not_empty");
    assert!(not_empty.to_string().contains("folder"));

    let io = FsError::Io {
        path: "d".to_string(),
        source: std::io::Error::other("disk"),
    };
    assert_eq!(io.code(), "io");
    assert!(io.to_string().contains('d'));
}

#[cfg(not(unix))]
#[test]
fn non_unix_stat_reports_exec_false() {
    let dir = TempDir::new("non-unix-exec");
    let path = rel("a.txt");
    fs::write(dir.0.join("a.txt"), b"x").unwrap();
    assert!(!stat(&dir.0, &path).unwrap().exec);
}

#[test]
fn stat_reports_file_and_directory() {
    let dir = TempDir::new("stat");
    fs::write(dir.0.join("a.txt"), b"hello").unwrap();
    fs::create_dir(dir.0.join("sub")).unwrap();
    assert_eq!(stat(&dir.0, &rel("a.txt")).unwrap().kind, "file");
    assert_eq!(stat(&dir.0, &rel("a.txt")).unwrap().size, 5);
    assert_eq!(stat(&dir.0, &rel("sub")).unwrap().kind, "dir");
}

#[test]
fn missing_path_is_not_found() {
    let dir = TempDir::new("missing");
    let error = stat(&dir.0, &rel("nope")).unwrap_err();
    assert_eq!(error.code(), "not_found");
    assert!(!error
        .to_string()
        .contains(&dir.0.to_string_lossy().to_string()));
}

#[test]
fn cat_reads_the_whole_file_by_default() {
    let dir = TempDir::new("cat");
    fs::write(dir.0.join("a.txt"), b"one\ntwo\nthree").unwrap();
    let window = cat(&dir.0, &rel("a.txt"), None, None, None).unwrap();
    assert_eq!(window.bytes, b"one\ntwo\nthree");
    assert_eq!(window.start_line, 1);
}

#[test]
fn cat_starts_at_a_line() {
    let dir = TempDir::new("cat-line");
    fs::write(dir.0.join("a.txt"), b"one\ntwo\nthree").unwrap();
    let window = cat(&dir.0, &rel("a.txt"), Some(2), None, None).unwrap();
    assert_eq!(window.bytes, b"two\nthree");
}

#[test]
fn cat_takes_a_character_window() {
    let dir = TempDir::new("cat-window");
    fs::write(dir.0.join("a.txt"), "abcdef\nsecond".as_bytes()).unwrap();
    let window = cat(&dir.0, &rel("a.txt"), Some(1), Some(2), Some(3)).unwrap();
    assert_eq!(window.bytes, b"cde");
}

#[test]
fn cat_offset_without_chars_slices_from_offset() {
    let dir = TempDir::new("cat-offset");
    fs::write(dir.0.join("a.txt"), "abcdef".as_bytes()).unwrap();
    let window = cat(&dir.0, &rel("a.txt"), Some(1), Some(2), None).unwrap();
    assert_eq!(window.bytes, b"cdef");
}

#[test]
fn cat_rejects_a_directory() {
    let dir = TempDir::new("cat-dir");
    fs::create_dir(dir.0.join("sub")).unwrap();
    assert_eq!(
        cat(&dir.0, &rel("sub"), None, None, None)
            .unwrap_err()
            .code(),
        "wrong_kind"
    );
}

#[test]
fn ls_rejects_a_file() {
    let dir = TempDir::new("ls-file");
    fs::write(dir.0.join("a.txt"), b"").unwrap();
    assert_eq!(
        ls(&dir.0, &rel("a.txt"), None).unwrap_err().code(),
        "wrong_kind"
    );
}

#[test]
fn ls_lists_in_byte_order_and_respects_the_cap() {
    let dir = TempDir::new("ls-order");
    fs::write(dir.0.join("b.txt"), b"").unwrap();
    fs::write(dir.0.join("a.txt"), b"").unwrap();
    fs::create_dir(dir.0.join("c")).unwrap();
    let listed = ls(&dir.0, &RelPath::root(), None).unwrap();
    let names: Vec<&str> = listed.iter().map(|entry| entry.name.as_str()).collect();
    assert_eq!(names, vec!["a.txt", "b.txt", "c"]);
    assert_eq!(ls(&dir.0, &RelPath::root(), Some(2)).unwrap().len(), 2);
    assert_eq!(ls(&dir.0, &RelPath::root(), None).unwrap()[0].kind, "file");
    assert_eq!(ls(&dir.0, &RelPath::root(), None).unwrap()[2].kind, "dir");
}

#[test]
fn grep_finds_literal_lines() {
    let dir = TempDir::new("grep");
    fs::write(dir.0.join("a.txt"), b"alpha\nbeta\nALPHA").unwrap();
    let hits = grep_literal(&dir.0, &rel("a.txt"), "alpha", false, false, 10).unwrap();
    assert_eq!(hits.len(), 1);
    let insensitive = grep_literal(&dir.0, &rel("a.txt"), "alpha", false, true, 10).unwrap();
    assert_eq!(insensitive.len(), 2);
}

#[test]
fn grep_is_recursive_and_skips_internal_dirs() {
    let dir = TempDir::new("grep-rec");
    fs::create_dir_all(dir.0.join("sub")).unwrap();
    fs::create_dir_all(dir.0.join(".git")).unwrap();
    fs::write(dir.0.join("sub/x.txt"), b"needle").unwrap();
    fs::write(dir.0.join(".git/y.txt"), b"needle").unwrap();
    let hits = grep_literal(&dir.0, &rel("sub"), "needle", true, false, 10).unwrap();
    assert_eq!(hits.len(), 1);
    assert_eq!(hits[0].path, "sub/x.txt");
}

#[test]
fn grep_skips_internal_dirs_under_target() {
    let dir = TempDir::new("grep-hidden");
    fs::create_dir_all(dir.0.join("sub/.git")).unwrap();
    fs::create_dir_all(dir.0.join("sub/.reassay")).unwrap();
    fs::write(dir.0.join("sub/.git/x.txt"), b"needle").unwrap();
    fs::write(dir.0.join("sub/.reassay/y.txt"), b"needle").unwrap();
    fs::write(dir.0.join("sub/visible.txt"), b"needle").unwrap();
    let hits = grep_literal(&dir.0, &rel("sub"), "needle", true, false, 10).unwrap();
    assert_eq!(hits.len(), 1);
    assert_eq!(hits[0].path, "sub/visible.txt");
}

#[test]
fn grep_reports_one_based_line_number() {
    let dir = TempDir::new("grep-line");
    fs::write(dir.0.join("a.txt"), b"one\ntwo needle\nthree").unwrap();
    let hits = grep_literal(&dir.0, &rel("a.txt"), "needle", false, false, 10).unwrap();
    assert_eq!(hits[0].line, 2);
}

#[test]
fn grep_respects_the_match_cap() {
    let dir = TempDir::new("grep-cap");
    fs::write(dir.0.join("a.txt"), b"x\nx\nx\nx").unwrap();
    let hits = grep_literal(&dir.0, &rel("a.txt"), "x", false, false, 2).unwrap();
    assert_eq!(hits.len(), 2);
}

#[test]
fn grep_rejects_an_empty_pattern() {
    let dir = TempDir::new("grep-empty");
    fs::write(dir.0.join("a.txt"), b"x").unwrap();
    assert_eq!(
        grep_literal(&dir.0, &rel("a.txt"), "", false, false, 1)
            .unwrap_err()
            .code(),
        "invalid_pattern"
    );
}

#[test]
fn hash_matches_known_digest() {
    let dir = TempDir::new("hash");
    fs::write(dir.0.join("a.txt"), b"abc").unwrap();
    let digest = sha256_file(&dir.0, &rel("a.txt")).unwrap();
    let expected = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad";
    assert_eq!(hex(&digest), expected);
}

#[test]
fn diff_reports_one_hunk() {
    let hunk = diff_text(b"a\nb\nc", b"a\nB\nc").unwrap();
    assert_eq!(hunk.old_start, 2);
    assert_eq!(hunk.removed, vec!["b".to_string()]);
    assert_eq!(hunk.added, vec!["B".to_string()]);
}

#[test]
fn diff_of_equal_text_is_none() {
    assert!(diff_text(b"same", b"same").is_none());
}

#[test]
fn diff_handles_pure_addition() {
    let hunk = diff_text(b"a\nc", b"a\nb\nc").unwrap();
    assert_eq!(hunk.removed, [] as [String; 0]);
    assert_eq!(hunk.added, vec!["b".to_string()]);
}

fn apply_hunk(old: &str, hunk: &Hunk) -> String {
    let lines: Vec<&str> = old.split('\n').collect();
    let start = (hunk.old_start as usize).saturating_sub(1);
    let mut out: Vec<String> = lines[..start].iter().map(ToString::to_string).collect();
    out.extend(hunk.added.iter().cloned());
    let tail = start + hunk.removed.len();
    out.extend(
        lines[tail.min(lines.len())..]
            .iter()
            .map(ToString::to_string),
    );
    out.join("\n")
}

#[test]
fn diff_fuzz_reconstructs_the_new_text() {
    let words = ["a", "b", "", "c", "aa"];
    let mut state = 0x9E37_79B9_7F4A_7C15_u64;
    let mut next = |bound: usize| {
        state ^= state << 13;
        state ^= state >> 7;
        state ^= state << 17;
        (state % bound as u64) as usize
    };
    for _ in 0..20_000 {
        let old_len = next(6);
        let new_len = next(6);
        let mut old: Vec<&str> = Vec::new();
        for _ in 0..old_len {
            let index = next(words.len());
            old.push(words[index]);
        }
        let mut new: Vec<&str> = Vec::new();
        for _ in 0..new_len {
            let index = next(words.len());
            new.push(words[index]);
        }
        let old_text = old.join("\n");
        let new_text = new.join("\n");
        match diff_text(old_text.as_bytes(), new_text.as_bytes()) {
            None => assert_eq!(old_text, new_text, "no hunk means identical text"),
            Some(hunk) => {
                assert_eq!(
                    apply_hunk(&old_text, &hunk),
                    new_text,
                    "hunk must rebuild the new text from the old one; \
                         old={old_text:?} new={new_text:?}"
                );
                assert_eq!(hunk.old_start, hunk.new_start);
                assert_eq!(hunk.old_len as usize, hunk.removed.len());
                assert_eq!(hunk.new_len as usize, hunk.added.len());
            }
        }
    }
}

#[test]
fn resolve_never_escapes_the_root() {
    let base = Path::new("/root");
    for raw in ["a/b", "a", "deep/a/b/c"] {
        let joined = resolve(base, &rel(raw));
        assert!(joined.starts_with(base));
    }
}

#[test]
fn glob_match_supports_literal_star_and_question() {
    assert!(glob_match("a.rs", "a.rs"));
    assert!(!glob_match("a.txt", "a.rs"));
    assert!(glob_match("main.rs", "*.rs"));
    assert!(!glob_match("main.txt", "*.rs"));
    assert!(glob_match("a.rs", "?.rs"));
    assert!(!glob_match("ab.rs", "?.rs"));
    assert!(glob_match("abc", "a*c"));
}

fn naive_glob_match(name: &[char], pattern: &[char]) -> bool {
    let Some((&head, rest_pattern)) = pattern.split_first() else {
        return name.is_empty();
    };
    match head {
        '*' => (0..=name.len()).any(|skip| naive_glob_match(&name[skip..], rest_pattern)),
        '?' => name
            .split_first()
            .is_some_and(|(_, rest_name)| naive_glob_match(rest_name, rest_pattern)),
        literal => name.split_first().is_some_and(|(&first, rest_name)| {
            first == literal && naive_glob_match(rest_name, rest_pattern)
        }),
    }
}

fn short_strings(max_len: usize, alphabet: &[char]) -> Vec<String> {
    let mut out = vec![String::new()];
    let mut current = vec![String::new()];
    for _ in 0..max_len {
        let mut next = Vec::new();
        for prefix in &current {
            for ch in alphabet {
                let mut candidate = prefix.clone();
                candidate.push(*ch);
                next.push(candidate);
            }
        }
        current = next;
        out.extend(current.iter().cloned());
    }
    out
}

#[test]
fn glob_match_matches_a_naive_reference_on_short_inputs() {
    let names = short_strings(3, &['a', 'b']);
    let patterns = short_strings(4, &['a', 'b', '*', '?']);
    for name in &names {
        let name_chars: Vec<char> = name.chars().collect();
        for pattern in &patterns {
            let pattern_chars: Vec<char> = pattern.chars().collect();
            assert_eq!(
                glob_match(name, pattern),
                naive_glob_match(&name_chars, &pattern_chars),
                "name={name:?} pattern={pattern:?}"
            );
        }
    }
}

#[test]
fn glob_match_terminates_on_backtracking_inputs() {
    use std::sync::mpsc;
    use std::time::Duration;

    let cases = [("ab", "*b"), ("abc", "a*c"), ("aa", "aa"), ("aaaa", "*a*a")];
    for (name, pattern) in cases {
        let (sender, receiver) = mpsc::channel();
        let owned_name = name.to_string();
        let owned_pattern = pattern.to_string();
        std::thread::spawn(move || {
            let _ = sender.send(glob_match(&owned_name, &owned_pattern));
        });
        let actual = receiver.recv_timeout(Duration::from_secs(5));
        let expected = naive_glob_match(
            &name.chars().collect::<Vec<_>>(),
            &pattern.chars().collect::<Vec<_>>(),
        );
        assert_eq!(
            actual,
            Ok(expected),
            "glob_match must terminate: name={name:?} pattern={pattern:?}"
        );
    }
}

#[test]
fn find_matches_recursively_and_skips_hidden() {
    let dir = TempDir::new("find");
    fs::create_dir_all(dir.0.join("src")).unwrap();
    fs::create_dir_all(dir.0.join("docs")).unwrap();
    fs::create_dir_all(dir.0.join(".git")).unwrap();
    fs::create_dir_all(dir.0.join(".reassay")).unwrap();
    fs::write(dir.0.join("src/a.rs"), b"x").unwrap();
    fs::write(dir.0.join("src/b.txt"), b"x").unwrap();
    fs::write(dir.0.join("docs/a.md"), b"x").unwrap();
    fs::write(dir.0.join(".git/a.rs"), b"x").unwrap();
    fs::write(dir.0.join(".reassay/a.md"), b"x").unwrap();

    let root = RelPath::root();
    let hits = find(&dir.0, &root, "a.*", true, None).unwrap();
    let names: Vec<&str> = hits.iter().map(|entry| entry.name.as_str()).collect();
    assert!(names.contains(&"src/a.rs"));
    assert!(names.contains(&"docs/a.md"));
    assert!(!names.iter().any(|name| name.starts_with(".git")));
    assert!(!names.iter().any(|name| name.starts_with(".reassay")));

    let shallow = find(&dir.0, &root, "*.rs", false, None).unwrap();
    assert_eq!(shallow, []);
}

#[test]
fn find_respects_the_limit() {
    let dir = TempDir::new("find-limit");
    for index in 0..5 {
        fs::write(dir.0.join(format!("f{index}.rs")), b"x").unwrap();
    }
    let hits = find(&dir.0, &RelPath::root(), "*.rs", false, Some(2)).unwrap();
    assert_eq!(hits.len(), 2);
}

#[test]
fn find_rejects_empty_pattern() {
    let dir = TempDir::new("find-empty");
    let error = find(&dir.0, &RelPath::root(), "", false, None).unwrap_err();
    assert_eq!(error.code(), "invalid_pattern");
}
