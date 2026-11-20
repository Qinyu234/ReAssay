//! F21／F22 的验收：账号注册与项目创建。
//!
//! 判据对齐 [`docs/features/F21-root-account.md`](../docs/features/F21-root-account.md)
//! 与 [`docs/features/F22-project.md`](../docs/features/F22-project.md)：
//! 根身份只注册一次；权限是受保护文件；项目由 `project.json` 在不在决定，
//! 不在时回答「不是项目」而不是从缓存里编一个。

use reassay::engine::Engine;
use reassay::instruction::StoredEvent;
use reassay::monitor::{parse_event, EventKind, EVENT};
use reassay::permission::parse_rights;
use reassay::project::{self, PROJECT_CONTRACT, PROJECT_FILE};
use reassay::user::{Action, UserId};
use reassay::users::{self, Account, USER_CONTRACT};
use std::fs;
use std::io;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{SystemTime, UNIX_EPOCH};

static NEXT: AtomicU64 = AtomicU64::new(0);

fn temp_dir() -> PathBuf {
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap()
        .as_nanos();
    let seq = NEXT.fetch_add(1, Ordering::Relaxed);
    let dir = std::env::temp_dir().join(format!(
        "reassay-users-project-{}-{}-{}",
        std::process::id(),
        nanos,
        seq
    ));
    fs::create_dir_all(&dir).unwrap();
    dir
}

/// `Engine::open_as` 把状态根放在工作区旁边；清理时两个都删。
fn state_dir(dir: &Path) -> PathBuf {
    dir.with_file_name(format!(
        "{}.reassay",
        dir.file_name().unwrap().to_string_lossy()
    ))
}

fn cleanup(dir: &Path) {
    let _ = fs::remove_dir_all(dir);
    let _ = fs::remove_dir_all(state_dir(dir));
}

fn engine(root: &Path, user: u64) -> Engine {
    Engine::open_as(root, UserId::new(user)).unwrap()
}

/// 折叠某个契约下的 decision payload；已去掉 HLC 戳（`parse_event` 的职责）。
fn decision_payloads(engine: &Engine, contract: &str) -> io::Result<Vec<String>> {
    let mut out = Vec::new();
    for record in engine.records()? {
        if record.kind != EVENT {
            continue;
        }
        let Ok((kind, found, payload)) = parse_event(&record.payload) else {
            continue;
        };
        if kind == EventKind::Decision && found == contract {
            out.push(payload);
        }
    }
    Ok(out)
}

/// 正例 ①：空工作区注册 → `acl/1` 四个动作、一条 `user/1`、`accounts()` 读回 id=1。
#[test]
fn green_fresh_workspace_registers_root() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);

    let account = users::register_root(&mut kernel, "  ada  ")?;
    assert_eq!(
        account,
        Account {
            id: 1,
            name: "ada".to_string(),
            root: true
        },
        "name is trimmed and the first human id is 1"
    );

    let rights = parse_rights(&kernel.workspace().read("acl/1")?);
    for action in [Action::Write, Action::Remove, Action::Undo, Action::Exec] {
        assert!(
            rights.contains(&action),
            "acl/1 must grant {}: {rights:?}",
            action.as_str()
        );
    }

    assert_eq!(decision_payloads(&kernel, USER_CONTRACT)?, ["1\tada\troot"]);
    assert_eq!(users::accounts(&kernel)?, vec![account]);
    assert!(kernel.verify()?.matched);

    cleanup(&dir);
    Ok(())
}

/// 反例 ②：再注册被拒，链上仍只有一条 `user/1`（拒绝不写第二条）。
#[test]
fn red_second_registration_is_refused() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    users::register_root(&mut kernel, "ada")?;
    let before = kernel.records()?.len();

    let err = users::register_root(&mut kernel, "grace").expect_err("root is registered once");
    assert!(
        err.to_string().contains("root account already registered"),
        "{err}"
    );

    assert_eq!(kernel.records()?.len(), before, "a refusal writes nothing");
    assert_eq!(decision_payloads(&kernel, USER_CONTRACT)?.len(), 1);
    assert!(users::find(&kernel, 1)?.is_some());
    assert!(users::find(&kernel, 2)?.is_none());

    cleanup(&dir);
    Ok(())
}

/// 反例 ③：非 kernel 身份注册 → 拒（发号是 kernel 的动作）。
#[test]
fn red_non_kernel_cannot_register_root() -> io::Result<()> {
    let dir = temp_dir();
    let mut nobody = engine(&dir, 2);

    let err = users::register_root(&mut nobody, "ada").expect_err("only kernel issues ids");
    assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);
    assert!(users::accounts(&nobody)?.is_empty());
    assert!(nobody.records()?.is_empty());

    cleanup(&dir);
    Ok(())
}

/// 正例 ④：以 1 身份写文件通过；未注册的 2 被拒。
#[test]
fn green_registered_root_writes_unregistered_user_is_refused() -> io::Result<()> {
    let dir = temp_dir();
    {
        let mut kernel = engine(&dir, UserId::KERNEL);
        users::register_root(&mut kernel, "ada")?;
    }
    {
        let mut root = engine(&dir, 1);
        root.execute(StoredEvent::redirect("notes.txt", b"hi".to_vec()))?;
        assert_eq!(root.workspace().read("notes.txt")?, "hi");
    }
    {
        let mut other = engine(&dir, 2);
        let err = other
            .execute(StoredEvent::redirect("nope.txt", b"x".to_vec()))
            .expect_err("id 2 was never registered");
        assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);
        assert!(!other.workspace().exists_file("nope.txt")?);
    }

    cleanup(&dir);
    Ok(())
}

/// 正例 ①：创建 → `project.json` 在、内容含名字与所有者、链上有 `project/1`、`open()` 读回。
#[test]
fn green_create_writes_project_json_and_decision() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    let owner = UserId::new(1);

    let created = project::create(&mut kernel, &owner, " ReAssay ")?;
    assert_eq!(created.name, "ReAssay");
    assert_eq!(created.owner, 1);
    assert_eq!(
        created.root,
        kernel.workspace().root().display().to_string()
    );

    assert!(kernel.workspace().exists_file(PROJECT_FILE)?);
    assert_eq!(
        kernel.workspace().read(PROJECT_FILE)?,
        "{\"name\":\"ReAssay\",\"owner\":1}"
    );
    assert_eq!(
        decision_payloads(&kernel, PROJECT_CONTRACT)?,
        ["ReAssay\t1"]
    );
    assert_eq!(project::open(&kernel)?, Some(created));
    assert!(kernel.verify()?.matched);

    cleanup(&dir);
    Ok(())
}

/// 反例 ②：同根重复创建 → 拒，且不写第二条 `project/1`。
#[test]
fn red_second_create_is_refused() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    let owner = UserId::new(1);
    project::create(&mut kernel, &owner, "ReAssay")?;
    let before = kernel.records()?.len();

    let err = project::create(&mut kernel, &owner, "ReAssay").expect_err("project already exists");
    assert!(err.to_string().contains("project already exists"), "{err}");

    assert_eq!(kernel.records()?.len(), before, "a refusal writes nothing");
    assert_eq!(decision_payloads(&kernel, PROJECT_CONTRACT)?.len(), 1);

    cleanup(&dir);
    Ok(())
}

/// 反例 ③：空白名字 → 拒。
#[test]
fn red_blank_names_are_refused() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);

    let err = project::create(&mut kernel, &UserId::new(1), "   ").expect_err("blank name");
    assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
    assert!(!kernel.workspace().exists_file(PROJECT_FILE)?);

    let err = users::register_root(&mut kernel, " \t ").expect_err("blank account name");
    assert_eq!(err.kind(), io::ErrorKind::InvalidInput);
    assert!(users::accounts(&kernel)?.is_empty());

    cleanup(&dir);
    Ok(())
}

/// 正例 ④：删掉 `project.json` 再打开 → `Ok(None)`，不报错、不猜。
#[test]
fn green_removed_project_file_means_not_a_project() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    project::create(&mut kernel, &UserId::new(1), "ReAssay")?;

    kernel.execute(StoredEvent::rm(PROJECT_FILE))?;
    assert!(!kernel.workspace().exists_file(PROJECT_FILE)?);
    assert_eq!(project::open(&kernel)?, None);
    assert!(kernel.verify()?.matched);

    cleanup(&dir);
    Ok(())
}

/// 名字里的引号与反斜杠要能写进去再原样读回来。
#[test]
fn green_project_name_escapes_round_trip() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    let name = "a \"b\" \\ c";

    let created = project::create(&mut kernel, &UserId::new(1), name)?;
    assert_eq!(created.name, name);
    assert_eq!(
        kernel.workspace().read(PROJECT_FILE)?,
        "{\"name\":\"a \\\"b\\\" \\\\ c\",\"owner\":1}"
    );
    assert_eq!(project::open(&kernel)?.unwrap().name, name);

    cleanup(&dir);
    Ok(())
}

/// 读不懂的 `project.json` 是坏项目（`InvalidData`），不是「不是项目」。
#[test]
fn red_malformed_project_json_is_invalid_data() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    kernel.execute(StoredEvent::redirect(PROJECT_FILE, b"not json".to_vec()))?;

    let err = project::open(&kernel).expect_err("malformed project.json must not read as absent");
    assert_eq!(err.kind(), io::ErrorKind::InvalidData);

    cleanup(&dir);
    Ok(())
}

/// 正例 ⑤：root 把权限表改成只有 write → `rights` 读回一项、`grant/1` 入链、
/// 撤销那一次写之后回到四项。
#[test]
fn green_root_rewrites_rights_and_grant_is_on_the_chain() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    users::register_root(&mut kernel, "ada")?;
    assert_eq!(users::rights(&kernel, 1)?, users::RIGHTS.to_vec());

    let root = UserId::new(1);
    let now = users::set_rights(&mut kernel, &root, 1, &[Action::Write])?;
    assert_eq!(now, vec![Action::Write]);
    assert_eq!(users::rights(&kernel, 1)?, vec![Action::Write]);

    let grants = decision_payloads(&kernel, users::GRANT_CONTRACT)?;
    assert_eq!(grants, vec!["1\twrite\t1".to_string()]);

    // 撤销那条 `acl/1` 写（它是 `grant/1` 之前的一条），权限回到四项。
    let records = kernel.records()?;
    let acl_write_seq = records[records.len() - 2].seq;
    kernel.undo(acl_write_seq)?;
    assert_eq!(users::rights(&kernel, 1)?, users::RIGHTS.to_vec());
    assert!(kernel.verify()?.matched);

    cleanup(&dir);
    Ok(())
}

/// 反例 ⑥：引擎不是 kernel 时，谁都写不进权限表（「不可申请」）。
#[test]
fn red_user_engine_cannot_write_the_table() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    users::register_root(&mut kernel, "ada")?;

    let mut as_user = engine(&dir, 1);
    let err = users::set_rights(&mut as_user, &UserId::new(1), 1, &[Action::Exec])
        .expect_err("acl/ is kernel-only");
    assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);
    assert_eq!(users::rights(&as_user, 1)?, users::RIGHTS.to_vec());

    cleanup(&dir);
    Ok(())
}

/// 反例 ⑦：未注册的调用者、未注册的目标、以及 id 0 都被拒，且链上不留写。
#[test]
fn red_unregistered_actor_target_or_kernel_are_refused() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    users::register_root(&mut kernel, "ada")?;
    let before = kernel.records()?.len();

    let stranger = users::set_rights(&mut kernel, &UserId::new(7), 1, &[Action::Write])
        .expect_err("unregistered actor cannot grant");
    assert_eq!(stranger.kind(), io::ErrorKind::PermissionDenied);

    let nobody = users::set_rights(&mut kernel, &UserId::new(1), 9, &[Action::Write])
        .expect_err("unregistered target has no table");
    assert_eq!(nobody.kind(), io::ErrorKind::NotFound);

    let kernel_id = users::set_rights(&mut kernel, &UserId::new(1), 0, &[Action::Write])
        .expect_err("kernel has no table");
    assert_eq!(kernel_id.kind(), io::ErrorKind::InvalidInput);

    assert_eq!(kernel.records()?.len(), before);
    cleanup(&dir);
    Ok(())
}

/// 反例 ⑧：撤掉 exec 之后，执行这一下真的被拒（权限表不是装饰）。
#[test]
fn red_revoked_exec_denies_execution() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    users::register_root(&mut kernel, "ada")?;
    users::set_rights(
        &mut kernel,
        &UserId::new(1),
        1,
        &[Action::Write, Action::Undo],
    )?;

    let as_user = engine(&dir, 1);
    let err = as_user
        .authorize(Action::Exec)
        .expect_err("exec was revoked");
    assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);
    as_user.authorize(Action::Write)?;

    cleanup(&dir);
    Ok(())
}
