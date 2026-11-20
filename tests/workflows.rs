//! 默认门里的「复杂业务逻辑」：不是单个动词的边界，而是一段**真的会被写出来的**
//! 多步脚本——建目录、写文件、复制、行级编辑、计数、条件分支、多目标 tee、删备份，
//! 然后撤销其中一步、重放整条链。
//!
//! 这些用例取代了原来默认门里的 Euler6（那三个是 4032 步的数值积分，覆盖的是冻结
//! 模块 `account.rs`，拿 `-Slow` 单独跑）。这里每条都在几百毫秒内，走的是会被改动的面。
//!
//! 只用公开 API：`Engine::open` + `mcp::run_script` + `reconstruct_at`。

use reassay::engine::Engine;
use reassay::instruction::StoredEvent;
use reassay::kernel::timetravel::reconstruct_at;
use reassay::mcp::{open_caps_from_list, run_script};
use reassay::trial::PathBytes;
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
        "reassay-workflow-{tag}-{}-{nanos}-{seq}",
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

/// 一段发版收尾脚本：真实工作里会写出来的那种顺序。
fn release_script() -> &'static str {
    "\
mkdir docs
echo \"# Release 1.2\" > docs/notes.md
echo \"- fixed a\" >> docs/notes.md
cp docs/notes.md docs/notes.bak
sed -n 2p docs/notes.md > docs/body.txt
wc -l docs/notes.md > docs/lines.txt
find docs -name *.md
if [ -f docs/body.txt ]
  echo ok > docs/check.txt
else
  echo missing > docs/check.txt
fi
cat docs/notes.md | tee docs/a.txt docs/b.txt
rm docs/notes.bak
"
}

fn text(world: &PathBytes, path: &str) -> String {
    String::from_utf8(
        world
            .get(path)
            .unwrap_or_else(|| panic!("missing {path} in {world:?}"))
            .clone(),
    )
    .unwrap()
}

/// 每个窗口最后一条指令的 seq（`run_script` 的 log 里每行都带着）。
fn last_instruction_seq(log: &[String]) -> u64 {
    log.iter()
        .rev()
        .find_map(|line| {
            let fields: Vec<&str> = line.split('\t').collect();
            match fields.as_slice() {
                [verb, _, seq] if *verb == "rm" || *verb == "write" || *verb == "append" => {
                    seq.parse().ok()
                }
                _ => None,
            }
        })
        .expect("the script ends with a recorded instruction")
}

#[test]
fn green_release_workflow_lands_every_file() {
    let caps = open_caps_from_list(&["fs"]).unwrap();
    let (dir, mut engine) = temp_engine("release");
    let report = run_script(&mut engine, &caps, release_script()).unwrap();
    assert!(report.ok, "script failed: {:?}", report.log);
    assert_eq!(report.stopped_at, None);

    let world = engine.workspace().snapshot().unwrap();
    assert_eq!(text(&world, "docs/notes.md"), "# Release 1.2\n- fixed a\n");
    // `sed -n 2p` 只打印第二行；`>` 把它写成新文件，不改原文件。
    assert_eq!(text(&world, "docs/body.txt"), "- fixed a\n");
    // `wc -l` 的行数据带着路径（和 GNU 一样），不是裸数字。
    let lines = text(&world, "docs/lines.txt");
    assert!(lines.starts_with('2'), "wc said {lines:?}");
    assert!(lines.contains("docs/notes.md"), "wc said {lines:?}");
    // 条件分支读到了上一行刚写出来的文件。
    assert_eq!(text(&world, "docs/check.txt"), "ok\n");
    // `tee` 的每个目标都拿到同一份文本，各自是一条指令。
    assert_eq!(text(&world, "docs/a.txt"), "# Release 1.2\n- fixed a\n");
    assert_eq!(text(&world, "docs/b.txt"), "# Release 1.2\n- fixed a\n");
    // 备份被删掉：世界不再有它。
    assert!(!world.contains_key("docs/notes.bak"));
    // 只读的 `find` 打印到 log，不落文件。
    assert!(
        report
            .log
            .iter()
            .any(|line| line.contains("docs/notes.md") && line.starts_with("find")),
        "find printed nothing: {:?}",
        report.log
    );

    // 链能独立重放到同一个世界——日志才是真相。
    assert!(engine.verify().unwrap().matched);
    cleanup(&dir);
}

#[test]
fn green_undo_restores_the_deleted_backup() {
    let caps = open_caps_from_list(&["fs"]).unwrap();
    let (dir, mut engine) = temp_engine("undo-rm");
    let report = run_script(&mut engine, &caps, release_script()).unwrap();
    assert!(report.ok);

    let seq = last_instruction_seq(&report.log);
    let before: PathBytes = reconstruct_at(engine.state_dir(), Some(seq - 1)).unwrap();
    assert_eq!(
        String::from_utf8(before.get("docs/notes.bak").unwrap().clone()).unwrap(),
        "# Release 1.2\n- fixed a\n"
    );

    engine.undo(seq).unwrap();
    let after = engine.workspace().snapshot().unwrap();
    assert_eq!(after, before, "undo must equal the pre-delete replay");
    assert!(engine.verify().unwrap().matched);
    cleanup(&dir);
}

#[test]
fn green_bad_line_keeps_the_steps_before_it() {
    let caps = open_caps_from_list(&["fs"]).unwrap();
    let (dir, mut engine) = temp_engine("partial");
    let report = run_script(
        &mut engine,
        &caps,
        "echo one > a.txt\necho two > b.txt\ncat missing.txt\necho three > c.txt\n",
    )
    .unwrap();

    assert!(!report.ok, "reading a missing file must stop the script");
    assert_eq!(report.stopped_at, Some(2));
    // 失败行自己说清动词与路径（宿主原文是本地化的，不当作断言）。
    let failed = report.log.last().expect("a failure line");
    assert!(
        failed.starts_with("error\tcat missing.txt:"),
        "the failing line must name the verb and path: {failed:?}"
    );
    let world = engine.workspace().snapshot().unwrap();
    assert_eq!(text(&world, "a.txt"), "one\n");
    assert_eq!(text(&world, "b.txt"), "two\n");
    assert!(!world.contains_key("c.txt"));
    // 坏行之前的步已经入链，重放仍然等价。
    assert!(engine.verify().unwrap().matched);
    cleanup(&dir);
}

#[test]
fn green_the_same_script_lands_in_the_same_world_twice() {
    let caps = open_caps_from_list(&["fs"]).unwrap();
    let (first_dir, mut first) = temp_engine("determinism-a");
    let (second_dir, mut second) = temp_engine("determinism-b");
    let a = run_script(&mut first, &caps, release_script()).unwrap();
    let b = run_script(&mut second, &caps, release_script()).unwrap();
    assert!(a.ok && b.ok);
    assert_eq!(a.log, b.log, "same script, same log lines");
    assert_eq!(
        first.workspace().snapshot().unwrap(),
        second.workspace().snapshot().unwrap()
    );
    cleanup(&first_dir);
    cleanup(&second_dir);
}

#[test]
fn green_cd_moves_the_path_prefix_and_nothing_else() {
    let caps = open_caps_from_list(&["fs"]).unwrap();
    let (dir, mut engine) = temp_engine("cd");
    let report = run_script(
        &mut engine,
        &caps,
        "mkdir src\ncd src\necho body > main.txt\npwd\ncd ..\necho top > top.txt\n",
    )
    .unwrap();
    assert!(report.ok, "{:?}", report.log);
    let world = engine.workspace().snapshot().unwrap();
    assert_eq!(text(&world, "src/main.txt"), "body\n");
    assert_eq!(text(&world, "top.txt"), "top\n");
    // `pwd` 只是打印，`cd` 不写世界。
    assert!(report.log.iter().any(|line| line.contains("src")));
    cleanup(&dir);
}

/// [R30] 撤销一次写之后，同一个路径再写一次必须重新**可见**。
///
/// 删除＝把字节搬进隐藏集；搬回来的标记如果没人清，世界与链就此分家：
/// 文件在盘上、`contents` 里也有，`read`／`list` 却说不存在，`verify` 报 `matched=false`。
#[test]
fn green_write_after_undo_makes_the_path_visible_again() {
    let (dir, mut engine) = temp_engine("rewrite-after-undo");
    let seq = engine
        .execute(StoredEvent::redirect("a.txt", b"v1".to_vec()))
        .unwrap();
    engine.undo(seq).unwrap();
    assert!(!engine.workspace().exists_file("a.txt").unwrap());

    engine
        .execute(StoredEvent::redirect("a.txt", b"v2".to_vec()))
        .unwrap();
    assert!(
        engine.workspace().exists_file("a.txt").unwrap(),
        "writing a path again after an undo left it invisible"
    );
    assert_eq!(engine.workspace().read_bytes("a.txt").unwrap(), b"v2");
    assert!(
        engine.verify().unwrap().matched,
        "the chain and the world disagree after the rewrite"
    );
    cleanup(&dir);
}

/// [R31] 撤销**较早**的一次行编辑，必须改到它自己那几行。
///
/// 逆元按行号寻址时，中间插入过行，撤销就会落到别人的行上（W10 实测的那种）。
/// 逆元改为内容锚定之后，锚点找到哪里就改哪里；找不到就拒，绝不落错行。
#[test]
fn green_undo_of_an_earlier_line_edit_lands_on_its_own_lines() {
    let (dir, mut engine) = temp_engine("undo-nonlifo");
    engine
        .execute(StoredEvent::redirect("a.txt", b"a\nb\nc\n".to_vec()))
        .unwrap();
    let edit = engine
        .execute(StoredEvent::sed_subst("a.txt", 2, 2, b"X".to_vec()))
        .unwrap();
    engine
        .execute(StoredEvent::sed_insert("a.txt", 1, b"N".to_vec()))
        .unwrap();
    assert_eq!(
        engine.workspace().read_bytes("a.txt").unwrap(),
        b"a\nN\nX\nc\n"
    );

    engine.undo(edit).unwrap();
    assert_eq!(
        engine.workspace().read_bytes("a.txt").unwrap(),
        b"a\nN\nb\nc\n",
        "undoing an earlier edit overwrote the line a later insert added"
    );
    assert!(engine.verify().unwrap().matched);
    cleanup(&dir);
}
