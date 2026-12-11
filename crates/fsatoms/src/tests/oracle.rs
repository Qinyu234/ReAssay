use super::*;
use reassay_path::RelPath;
use std::fs;
use std::path::Path;
use std::process::Command;

fn wsl_path(path: &Path) -> String {
    let raw = path.to_string_lossy().into_owned();
    let Some((drive, rest)) = raw.split_once(':') else {
        return raw;
    };
    let rest = rest.replace('\\', "/");
    format!("/mnt/{drive}{rest}", drive = drive.to_ascii_lowercase())
}

const WSL_DISTRO: &str = "Ubuntu-24.04";

fn wsl_bash(script: &str) -> Option<(i32, String)> {
    let output = Command::new("wsl.exe")
        .arg("-d")
        .arg(WSL_DISTRO)
        .arg("--")
        .arg("bash")
        .arg("-lc")
        .arg(script)
        .output()
        .ok()?;
    let stdout = String::from_utf8_lossy(&output.stdout).into_owned();
    Some((output.status.code().unwrap_or(-1), stdout))
}

fn wsl_check_with(run: impl Fn(&str) -> Option<(i32, String)>) -> Result<(), String> {
    let tools = [
        "bash",
        "sha256sum",
        "cat",
        "ls",
        "sed",
        "mv",
        "rm",
        "stat",
        "cp",
        "touch",
        "truncate",
        "mkdir",
        "rmdir",
        "grep",
    ];
    for tool in tools {
        match run(&format!("command -v {tool}")) {
            None => return Err("NOT_RUN oracle parity: wsl.exe required".to_string()),
            Some((0, _)) => {}
            Some((_, _)) => return Err(format!("NOT_RUN oracle parity: {tool} required")),
        }
    }
    Ok(())
}

fn wsl_check() -> Result<(), String> {
    wsl_check_with(wsl_bash)
}

fn require_wsl() {
    if let Err(reason) = wsl_check() {
        panic!("{reason}");
    }
}

#[test]
fn wsl_preflight_rejects_each_individual_missing_tool() {
    let tools = [
        "bash",
        "sha256sum",
        "cat",
        "ls",
        "sed",
        "mv",
        "rm",
        "stat",
        "cp",
        "touch",
        "truncate",
        "mkdir",
        "rmdir",
        "grep",
    ];
    for missing_tool in tools {
        let result = wsl_check_with(|script| {
            if script == format!("command -v {missing_tool}") {
                Some((1, String::new()))
            } else {
                Some((0, String::new()))
            }
        });
        assert_eq!(
            result.unwrap_err(),
            format!("NOT_RUN oracle parity: {missing_tool} required")
        );
    }
    assert_eq!(
        wsl_check_with(|_| None).unwrap_err(),
        "NOT_RUN oracle parity: wsl.exe required"
    );
    assert!(wsl_check_with(|_| Some((0, String::new()))).is_ok());
}

#[test]
fn wsl_preflight_names_the_missing_tool_and_passes_when_complete() {
    assert_eq!(
        wsl_check_with(|_| None).unwrap_err(),
        "NOT_RUN oracle parity: wsl.exe required"
    );
    let missing = wsl_check_with(|script| {
        if script == "command -v sha256sum" {
            Some((1, String::new()))
        } else {
            Some((0, String::new()))
        }
    });
    assert_eq!(
        missing.unwrap_err(),
        "NOT_RUN oracle parity: sha256sum required"
    );
    assert!(wsl_check_with(|_| Some((0, String::new()))).is_ok());
}

#[test]
fn oracle_sha256_matches_gnu_coreutils() {
    require_wsl();
    let dir = TempDir::new("oracle-sha");
    let body = b"reassay oracle parity\n";
    fs::write(dir.0.join("a.txt"), body).unwrap();

    let ours = hex(&sha256_file(&dir.0, &rel("a.txt")).unwrap());
    let host = wsl_path(&dir.0.join("a.txt"));
    let (code, stdout) = wsl_bash(&format!("sha256sum {host}")).unwrap();
    assert_eq!(code, 0);
    let upstream = stdout.split_whitespace().next().unwrap().to_string();
    assert_eq!(ours, upstream, "digest must match GNU sha256sum");
}

#[test]
fn oracle_cat_matches_gnu_cat() {
    require_wsl();
    let dir = TempDir::new("oracle-cat");
    let body = b"one\ntwo\nthree\n";
    fs::write(dir.0.join("a.txt"), body).unwrap();

    let ours = cat(&dir.0, &rel("a.txt"), None, None, None).unwrap();
    let host = wsl_path(&dir.0.join("a.txt"));
    let (code, stdout) = wsl_bash(&format!("cat {host}")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(
        ours.bytes,
        stdout.as_bytes(),
        "cat bytes must match GNU cat"
    );
}

#[test]
fn oracle_ls_matches_gnu_listing() {
    require_wsl();
    let dir = TempDir::new("oracle-ls");
    fs::write(dir.0.join("b.txt"), b"").unwrap();
    fs::write(dir.0.join("a.txt"), b"").unwrap();
    fs::create_dir(dir.0.join("sub")).unwrap();

    let ours = ls(&dir.0, &RelPath::root(), None).unwrap();
    let mut ours_names: Vec<&str> = ours.iter().map(|entry| entry.name.as_str()).collect();
    ours_names.sort_unstable();

    let host = wsl_path(&dir.0);
    let (code, stdout) = wsl_bash(&format!("ls -1 {host}")).unwrap();
    assert_eq!(code, 0);
    let mut upstream: Vec<&str> = stdout.lines().collect();
    upstream.sort_unstable();
    assert_eq!(ours_names, upstream, "ls names/order must match GNU ls");

    for entry in &ours {
        let path = format!("{host}/{}", entry.name);
        let is_dir = wsl_bash(&format!("[ -d {path} ] && echo dir"))
            .unwrap()
            .1
            .contains("dir");
        let expect = if is_dir { "dir" } else { "file" };
        assert_eq!(entry.kind, expect, "kind for {} must match GNU", entry.name);
    }
}

fn snapshot(dir: &Path) -> Vec<(String, Vec<u8>)> {
    let mut out: Vec<(String, Vec<u8>)> = Vec::new();
    let mut walk = vec![dir.to_path_buf()];
    while let Some(d) = walk.pop() {
        for entry in fs::read_dir(&d).unwrap().flatten() {
            let path = entry.path();
            if path.is_dir() {
                walk.push(path);
            } else {
                let rel = path
                    .strip_prefix(dir)
                    .unwrap()
                    .to_string_lossy()
                    .into_owned();
                out.push((rel, fs::read(&path).unwrap()));
            }
        }
    }
    out.sort();
    out
}

#[test]
fn oracle_tee_create_matches_gnu_redirection() {
    require_wsl();
    let ours = TempDir::new("oracle-tee");
    let gnu = TempDir::new("oracle-tee-g");
    tee(&ours.0, &rel("a.txt"), b"hello", false, false, false).unwrap();

    let host = wsl_path(&gnu.0.join("a.txt"));
    let (code, _) = wsl_bash(&format!("printf '%s' 'hello' > {host}")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(snapshot(&ours.0), snapshot(&gnu.0));
}

#[test]
fn oracle_tee_append_matches_gnu_append() {
    require_wsl();
    let ours = TempDir::new("oracle-append");
    let gnu = TempDir::new("oracle-append-g");
    fs::write(ours.0.join("a.txt"), b"first").unwrap();
    fs::write(gnu.0.join("a.txt"), b"first").unwrap();
    tee(&ours.0, &rel("a.txt"), b" second", true, false, false).unwrap();

    let host = wsl_path(&gnu.0.join("a.txt"));
    let (code, _) = wsl_bash(&format!("printf '%s' ' second' >> {host}")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(snapshot(&ours.0), snapshot(&gnu.0));
}

#[test]
fn oracle_sed_replace_matches_gnu_sed() {
    require_wsl();
    let ours = TempDir::new("oracle-sed");
    let gnu = TempDir::new("oracle-sed-g");
    fs::write(ours.0.join("a.txt"), b"red fox").unwrap();
    fs::write(gnu.0.join("a.txt"), b"red fox").unwrap();
    sed(&ours.0, &rel("a.txt"), b"red", b"brown", false).unwrap();

    let host = wsl_path(&gnu.0.join("a.txt"));
    let (code, _) = wsl_bash(&format!("sed -i 's/red/brown/' {host}")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(snapshot(&ours.0), snapshot(&gnu.0));
}

#[test]
fn oracle_mv_matches_gnu_mv() {
    require_wsl();
    let ours = TempDir::new("oracle-mv");
    let gnu = TempDir::new("oracle-mv-g");
    fs::write(ours.0.join("a.txt"), b"moved").unwrap();
    fs::write(gnu.0.join("a.txt"), b"moved").unwrap();
    mv(&ours.0, &rel("a.txt"), &rel("b.txt")).unwrap();

    let host = wsl_path(&gnu.0);
    let (code, _) = wsl_bash(&format!("mv {host}/a.txt {host}/b.txt")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(snapshot(&ours.0), snapshot(&gnu.0));
}

#[test]
fn oracle_rm_matches_gnu_rm() {
    require_wsl();
    let ours = TempDir::new("oracle-rm");
    let gnu = TempDir::new("oracle-rm-g");
    fs::write(ours.0.join("a.txt"), b"x").unwrap();
    fs::write(gnu.0.join("a.txt"), b"x").unwrap();
    rm(&ours.0, &rel("a.txt")).unwrap();

    let host = wsl_path(&gnu.0.join("a.txt"));
    let (code, _) = wsl_bash(&format!("rm {host}")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(snapshot(&ours.0), snapshot(&gnu.0));
}

#[test]
fn oracle_stat_matches_gnu_stat() {
    require_wsl();
    let dir = TempDir::new("oracle-stat");
    fs::write(dir.0.join("a.txt"), b"hello").unwrap();
    fs::create_dir(dir.0.join("sub")).unwrap();

    for name in ["a.txt", "sub"] {
        let ours = stat(&dir.0, &rel(name)).unwrap();
        let host = wsl_path(&dir.0.join(name));
        let (code, stdout) = wsl_bash(&format!("stat -c '%F %s' {host}")).unwrap();
        assert_eq!(code, 0);
        let tokens: Vec<&str> = stdout.split_whitespace().collect();
        let gnu_size: u64 = tokens.last().unwrap().parse().unwrap();
        let gnu_kind = tokens[..tokens.len() - 1].join(" ");
        let expect = match gnu_kind.as_str() {
            "regular file" => "file",
            "directory" => "dir",
            "symbolic link" => "symlink",
            other => panic!("unrecognized GNU kind: {other}"),
        };
        assert_eq!(ours.kind, expect, "kind for {name} must match GNU stat");
        if expect == "file" {
            assert_eq!(ours.size, gnu_size, "size for {name} must match GNU stat");
        }
    }
}

#[test]
fn oracle_cp_matches_gnu_cp() {
    require_wsl();
    let ours = TempDir::new("oracle-cp");
    let gnu = TempDir::new("oracle-cp-g");
    fs::write(ours.0.join("a.txt"), b"copy-me").unwrap();
    fs::write(gnu.0.join("a.txt"), b"copy-me").unwrap();
    cp(&ours.0, &rel("a.txt"), &rel("b.txt")).unwrap();

    let host = wsl_path(&gnu.0);
    let (code, _) = wsl_bash(&format!("cp {host}/a.txt {host}/b.txt")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(snapshot(&ours.0), snapshot(&gnu.0));
}

#[test]
fn oracle_touch_creates_an_empty_file_like_gnu() {
    require_wsl();
    let ours = TempDir::new("oracle-touch");
    let gnu = TempDir::new("oracle-touch-g");
    touch(&ours.0, &rel("new.txt")).unwrap();

    let host = wsl_path(&gnu.0.join("new.txt"));
    let (code, _) = wsl_bash(&format!("touch {host}")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(snapshot(&ours.0), snapshot(&gnu.0));
}

#[test]
fn oracle_truncate_matches_gnu_truncate() {
    require_wsl();
    let ours = TempDir::new("oracle-trunc");
    let gnu = TempDir::new("oracle-trunc-g");
    fs::write(ours.0.join("a.txt"), b"hello").unwrap();
    fs::write(gnu.0.join("a.txt"), b"hello").unwrap();
    truncate(&ours.0, &rel("a.txt"), 3).unwrap();

    let host = wsl_path(&gnu.0.join("a.txt"));
    let (code, _) = wsl_bash(&format!("truncate -s 3 {host}")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(snapshot(&ours.0), snapshot(&gnu.0));
}

#[test]
fn oracle_mkdir_matches_gnu_mkdir() {
    require_wsl();
    let ours = TempDir::new("oracle-mkdir");
    let gnu = TempDir::new("oracle-mkdir-g");
    mkdir(&ours.0, &rel("sub")).unwrap();

    let host = wsl_path(&gnu.0.join("sub"));
    let (code, _) = wsl_bash(&format!("mkdir {host}")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(snapshot(&ours.0), snapshot(&gnu.0));
}

#[test]
fn oracle_rmdir_matches_gnu_rmdir() {
    require_wsl();
    let ours = TempDir::new("oracle-rmdir");
    let gnu = TempDir::new("oracle-rmdir-g");
    fs::create_dir(ours.0.join("sub")).unwrap();
    fs::create_dir(gnu.0.join("sub")).unwrap();
    rmdir(&ours.0, &rel("sub")).unwrap();

    let host = wsl_path(&gnu.0.join("sub"));
    let (code, _) = wsl_bash(&format!("rmdir {host}")).unwrap();
    assert_eq!(code, 0);
    assert_eq!(snapshot(&ours.0), snapshot(&gnu.0));
}

#[test]
fn oracle_grep_matches_gnu_fixed_string() {
    require_wsl();
    let dir = TempDir::new("oracle-grep");
    fs::write(dir.0.join("a.txt"), b"alpha\nbeta\nALPHA\n").unwrap();

    let ours = grep_literal(&dir.0, &rel("a.txt"), "alpha", false, false, 10).unwrap();
    let host = wsl_path(&dir.0.join("a.txt"));
    let (code, stdout) = wsl_bash(&format!("grep -F -n alpha {host}")).unwrap();
    assert_eq!(code, 0);
    let upstream: Vec<u32> = stdout
        .lines()
        .map(|line| line.split(':').next().unwrap().parse().unwrap())
        .collect();
    let ours_lines: Vec<u32> = ours.iter().map(|hit| hit.line).collect();
    assert_eq!(ours_lines, upstream, "grep matches must match GNU grep -F");
}
