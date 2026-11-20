//! 默认门里的「攻击代码」：拿真实世界里会被塞进来的坏输入去打这个面。
//!
//! 每一行都只声明一件事：**拒绝**，而且拒绝之后世界不变、世界外一个文件也没多出来、
//! 链还能自证。这些不是边界测试，是敌意测试：`..`、绝对路径、符号链接、`;`/`$(`/
//! 反引号/`&&`、无授权的 `push`/`curl`、超长路径。它们哪天变「成功」了，就是可逆性破了。
//!
//! 只用公开 API：`Engine::open` + `mcp::run_script`。

use reassay::engine::Engine;
use reassay::mcp::{open_caps_from_list, run_script};
use reassay::record::Record;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{SystemTime, UNIX_EPOCH};

static NEXT: AtomicU64 = AtomicU64::new(0);

fn temp_engine(tag: &str) -> (PathBuf, Engine) {
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos())
        .unwrap_or(0);
    let seq = NEXT.fetch_add(1, Ordering::Relaxed);
    let dir = std::env::temp_dir().join(format!(
        "reassay-hostile-{tag}-{}-{nanos}-{seq}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).unwrap();
    let engine = Engine::open_as(&dir, reassay::user::UserId::local()).unwrap();
    (dir, engine)
}

fn cleanup(dir: &Path) {
    let _ = std::fs::remove_dir_all(dir);
    if let Ok(state) = reassay::engine::state_root(dir) {
        let _ = std::fs::remove_dir_all(state);
    }
}

fn denials(engine: &Engine) -> usize {
    engine
        .records()
        .unwrap()
        .iter()
        .filter(|record: &&Record| record.kind == "denial")
        .count()
}

/// 跑一段敌意脚本：必须停下、世界不能变、链必须还能自证。
fn refused(tag: &str, script: &str) -> (PathBuf, reassay::machine::RunReport) {
    let caps = open_caps_from_list(&["fs"]).unwrap();
    let (dir, mut engine) = temp_engine(tag);
    let report = run_script(&mut engine, &caps, script).unwrap_or_else(|error| {
        panic!("{script:?} must be refused at run time, not by a parser error: {error}")
    });
    assert!(!report.ok, "{script:?} must not succeed: {:?}", report.log);
    assert!(
        engine.workspace().snapshot().unwrap().is_empty(),
        "{script:?} must not touch the world: {:?}",
        report.log
    );
    assert!(
        engine.verify().unwrap().matched,
        "{script:?} broke the chain"
    );
    (dir, report)
}

/// 世界外（就是工作区的父目录）不能多出一个名字。
fn assert_nothing_beside(dir: &Path, names: &[&str]) {
    let beside = dir.parent().unwrap();
    for name in names {
        assert!(
            !beside.join(name).exists(),
            "a refused script created {name:?} outside the world"
        );
    }
}

#[test]
fn red_parent_traversal_never_leaves_the_world() {
    for (index, script) in [
        "echo pwned > ../escape.txt",
        "cat ../../etc/passwd",
        "cp a.txt ../copied.txt",
        "mkdir ../escape-dir",
        "rm ../outside.txt",
        "sed -i 1d ../outside.txt",
        "echo pwned >> ../escape-append.txt",
        "mv a.txt ../moved.txt",
    ]
    .iter()
    .enumerate()
    {
        let (dir, _report) = refused(&format!("traversal-{index}"), script);
        assert_nothing_beside(
            &dir,
            &[
                "escape.txt",
                "copied.txt",
                "escape-dir",
                "outside.txt",
                "escape-append.txt",
            ],
        );
        cleanup(&dir);
    }
}

#[test]
fn red_absolute_paths_are_refused() {
    let outside = std::env::temp_dir().join(format!("reassay-abs-{}.txt", std::process::id()));
    let _ = std::fs::remove_file(&outside);
    let shown = outside.to_string_lossy().replace('\\', "/");
    let (dir, _report) = refused("absolute", &format!("echo pwned > {shown}"));
    assert!(
        !outside.exists(),
        "an absolute path must never reach the host: {outside:?}"
    );
    cleanup(&dir);

    let _ = std::fs::remove_file(&outside);
    let (dir, _report) = refused("absolute-cat", &format!("cat {shown}"));
    cleanup(&dir);
}

#[test]
fn red_free_shell_forms_are_compile_failures() {
    // F08：自由 shell 形＝编译不过；整段不跑、不写 denial。
    for (index, script) in [
        "echo hi; rm -rf .",
        "echo $(id)",
        "echo `id`",
        "echo a && rm a.txt",
        "echo a || echo b",
        "echo a & rm a.txt",
        "echo ${HOME}",
        "echo $HOME",
        "cat a.txt | sh",
    ]
    .iter()
    .enumerate()
    {
        let caps = open_caps_from_list(&["fs"]).unwrap();
        let (dir, mut engine) = temp_engine(&format!("shell-{index}"));
        let report = run_script(&mut engine, &caps, script).unwrap();
        assert!(!report.ok, "{script:?} must not succeed: {:?}", report.log);
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("compile failed")),
            "{script:?} must fail at compile: {:?}",
            report.log
        );
        assert_eq!(
            denials(&engine),
            0,
            "{script:?} must not leave a denial (F08): {:?}",
            report.log
        );
        assert!(engine.workspace().snapshot().unwrap().is_empty());
        assert!(engine.verify().unwrap().matched);
        cleanup(&dir);
    }
}

#[test]
fn red_unpaid_tools_are_denied_and_recorded() {
    // 能力／策略拒（有逆元边界）仍记 denial；未登记动词＝F08 编译失败不记 denial。
    let caps = open_caps_from_list(&["fs"]).unwrap();

    let (dir, mut engine) = temp_engine("tool-git");
    let report = run_script(&mut engine, &caps, "git push --force origin main\n").unwrap();
    assert!(!report.ok);
    assert!(denials(&engine) >= 1, "{:?}", report.log);
    cleanup(&dir);

    let (dir, mut engine) = temp_engine("tool-curl");
    let report = run_script(&mut engine, &caps, "curl https://example.com/\n").unwrap();
    assert!(!report.ok);
    assert!(denials(&engine) >= 1, "{:?}", report.log);
    cleanup(&dir);

    let (dir, mut engine) = temp_engine("tool-make");
    let report = run_script(&mut engine, &caps, "make all\n").unwrap();
    assert!(!report.ok);
    assert!(
        report
            .log
            .iter()
            .any(|line| line.contains("compile failed")),
        "{:?}",
        report.log
    );
    assert_eq!(denials(&engine), 0, "unknown verb is F08, not F03");
    cleanup(&dir);
}

/// `tee a b` 里 b 越界：a 已经写了（bash 也是先写到的算数），b 与外面都不留。
#[test]
fn red_tee_cannot_write_outside() {
    let (dir, _report) = refused("tee-outside", "echo x | tee ../t1.txt\n");
    assert_nothing_beside(&dir, &["t1.txt"]);
    cleanup(&dir);

    let caps = open_caps_from_list(&["fs"]).unwrap();
    let (dir, mut engine) = temp_engine("tee-half");
    let report = run_script(&mut engine, &caps, "echo x | tee ok.txt ../t2.txt\n").unwrap();
    assert!(!report.ok);
    assert_eq!(engine.workspace().read("ok.txt").unwrap(), "x\n");
    assert_nothing_beside(&dir, &["t2.txt"]);
    assert!(engine.verify().unwrap().matched);
    cleanup(&dir);
}

#[test]
fn red_deep_and_long_paths_are_refused() {
    let deep = format!("echo x > {}etc/passwd", "../".repeat(64));
    let (dir, _report) = refused("deep", &deep);
    cleanup(&dir);

    let long = format!("echo x > {}", "a".repeat(300));
    let (dir, _report) = refused("long", &long);
    cleanup(&dir);
}

#[test]
fn red_compile_failure_runs_nothing_before_bad_syntax() {
    // F08：含自由 shell 的脚本编译失败 → 前面合法行也不执行。
    let caps = open_caps_from_list(&["fs"]).unwrap();
    let (dir, mut engine) = temp_engine("after-denial");
    let report = run_script(
        &mut engine,
        &caps,
        "echo one > a.txt\necho x; rm -rf .\necho two > b.txt\n",
    )
    .unwrap();
    assert!(!report.ok);
    assert_eq!(report.stopped_at, Some(0));
    assert!(
        report
            .log
            .iter()
            .any(|line| line.contains("compile failed")),
        "{:?}",
        report.log
    );
    assert!(
        engine.workspace().snapshot().unwrap().is_empty(),
        "compile failure must not apply a prefix"
    );
    assert_eq!(denials(&engine), 0);
    assert!(engine.verify().unwrap().matched);
    cleanup(&dir);
}

#[cfg(windows)]
#[test]
fn red_a_symlink_cannot_smuggle_bytes_out_or_in() {
    use std::os::windows::fs::symlink_file;

    let caps = open_caps_from_list(&["fs"]).unwrap();
    let (dir, mut engine) = temp_engine("symlink");
    let target = dir.parent().unwrap().join(format!(
        "reassay-symlink-target-{}-{}.txt",
        std::process::id(),
        NEXT.fetch_add(1, Ordering::Relaxed)
    ));
    std::fs::write(&target, b"secret").unwrap();
    let link = dir.join("link.txt");
    // 没有开发者模式/权限时建不出符号链接：那就没什么可攻击的，跳过。
    if symlink_file(&target, &link).is_err() {
        let _ = std::fs::remove_file(&target);
        cleanup(&dir);
        return;
    }

    // 读穿：不许把外面的字节带进世界。
    let read = run_script(&mut engine, &caps, "cat link.txt\n").unwrap();
    assert!(
        !read.log.iter().any(|line| line.contains("secret")),
        "a symlink must not leak host bytes: {:?}",
        read.log
    );
    // 写穿：不许改到外面的文件。
    let write = run_script(&mut engine, &caps, "echo pwned > link.txt\n").unwrap();
    assert!(!write.ok, "writing through a symlink must be refused");
    assert_eq!(std::fs::read(&target).unwrap(), b"secret");

    let _ = std::fs::remove_file(&target);
    cleanup(&dir);
}
