//! 权限表（`acl/<user_id>`）的验收：权限是**受保护文件**，所以有记录、有逆元、可撤销。
//!
//! 判据对齐 [`docs/features/F19-identity.md`](../docs/features/F19-identity.md) 的 F19 第一刀：
//! ① 没登记就零权限；② `acl/` 只有 kernel 能写（不可申请）；③ 撤销授权＝普通 undo。

use reassay::engine::Engine;
use reassay::instruction::StoredEvent;
use reassay::user::{Action, UserId};
use std::fs;
use std::io;
use std::path::PathBuf;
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
        "reassay-acl-{}-{}-{}",
        std::process::id(),
        nanos,
        seq
    ));
    fs::create_dir_all(&dir).unwrap();
    dir
}

fn engine(root: &PathBuf, user: u64) -> Engine {
    Engine::open_as(root, UserId::new(user)).unwrap()
}

/// kernel 给 7 号登记 `write`：一次普通的受保护写。
fn grant_write(root: &PathBuf, user: u64) {
    let mut kernel = engine(root, UserId::KERNEL);
    kernel
        .execute(StoredEvent::redirect(
            format!("acl/{user}"),
            b"write\n".to_vec(),
        ))
        .unwrap();
}

#[test]
fn green_kernel_grants_then_the_user_can_write() -> io::Result<()> {
    let dir = temp_dir();
    grant_write(&dir, 7);

    let mut seven = engine(&dir, 7);
    seven.execute(StoredEvent::redirect("a.txt", b"hi".to_vec()))?;
    assert_eq!(seven.workspace().read("a.txt")?, "hi");

    fs::remove_dir_all(dir)?;
    Ok(())
}

#[test]
fn red_unregistered_user_has_no_rights() -> io::Result<()> {
    let dir = temp_dir();
    let mut nobody = engine(&dir, 9);
    let err = nobody
        .execute(StoredEvent::redirect("a.txt", b"x".to_vec()))
        .expect_err("no acl/9 entry means no write");
    assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);
    assert!(err.to_string().contains("acl/9"), "{err}");
    assert!(!nobody.workspace().exists_file("a.txt")?);

    fs::remove_dir_all(dir)?;
    Ok(())
}

/// 有写权的用户也不能给自己加权限：`acl/` 保留给 kernel。
#[test]
fn red_user_cannot_self_grant_via_acl() -> io::Result<()> {
    let dir = temp_dir();
    grant_write(&dir, 7);

    let mut seven = engine(&dir, 7);
    let err = seven
        .execute(StoredEvent::redirect("acl/7", b"write\nexec\n".to_vec()))
        .expect_err("self-grant must be refused");
    assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);
    assert!(err.to_string().contains("reserved"), "{err}");
    // 被拒的操作也留痕（F03）。
    assert_eq!(seven.verify()?.denials, 1);

    fs::remove_dir_all(dir)?;
    Ok(())
}

/// 撤销授权＝普通 undo：权限表逐字段回到授权前。
#[test]
fn green_undo_of_grant_revokes_the_right() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    let seq = kernel
        .execute(StoredEvent::redirect("acl/7", b"write\n".to_vec()))
        .unwrap();
    kernel.undo(seq)?;

    let mut seven = engine(&dir, 7);
    let err = seven
        .execute(StoredEvent::redirect("a.txt", b"x".to_vec()))
        .expect_err("revoked grant must not authorize");
    assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);

    fs::remove_dir_all(dir)?;
    Ok(())
}

/// 权限表是普通受保护内容：授权写在链上，verify 仍自证。
#[test]
fn green_grant_is_a_tracked_stored_event() -> io::Result<()> {
    let dir = temp_dir();
    grant_write(&dir, 7);

    let kernel = engine(&dir, UserId::KERNEL);
    let records = kernel.records()?;
    assert!(
        records
            .iter()
            .any(|r| r.kind == "instruction" && r.payload.contains("acl/7")),
        "grant must be a plain instruction record"
    );
    assert!(kernel.verify()?.matched);
    Ok(())
}

/// kernel 发号：从 1 起单调递增，号从现有权限表推出（链外无计数器）。
#[test]
fn green_kernel_allocates_monotonic_ids() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    let a = kernel.grant(&[Action::Write])?;
    let b = kernel.grant(&[Action::Write, Action::Exec])?;
    assert_eq!((a, b), (1, 2), "ids start at 1 and never reuse");
    assert_eq!(kernel.next_user_id()?, 3);

    let mut seven = engine(&dir, a);
    seven.execute(StoredEvent::redirect("a.txt", b"ok".to_vec()))?;
    fs::remove_dir_all(dir)?;
    Ok(())
}

/// 非 kernel 不能发号：申请一律拒。
#[test]
fn red_non_kernel_cannot_grant() -> io::Result<()> {
    let dir = temp_dir();
    let mut seven = engine(&dir, 7);
    let err = seven
        .grant(&[Action::Write])
        .expect_err("only kernel grants");
    assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);
    fs::remove_dir_all(dir)?;
    Ok(())
}

/// 归零：旧 id 提权后立刻没权，且这次归零本身也是一条可逆写。
#[test]
fn green_revoke_zeroes_the_old_id() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    let id = kernel.grant(&[Action::Write])?;
    kernel.revoke(id)?;

    let mut old = engine(&dir, id);
    let err = old
        .execute(StoredEvent::redirect("a.txt", b"x".to_vec()))
        .expect_err("revoked id has zero rights");
    assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);
    fs::remove_dir_all(dir)?;
    Ok(())
}
/// 提权：新号拿到更宽的权利，旧号同一时刻起归零（两条普通写）。
#[test]
fn green_promote_grants_new_id_and_zeroes_the_old() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    let first = kernel.grant(&[Action::Write])?;
    let next = kernel.promote(first, &[Action::Write, Action::Exec])?;
    assert_ne!(first, next);

    let mut old = engine(&dir, first);
    let err = old
        .execute(StoredEvent::redirect("old.txt", b"x".to_vec()))
        .expect_err("promoted-away id is zeroed");
    assert_eq!(err.kind(), io::ErrorKind::PermissionDenied);

    let mut new = engine(&dir, next);
    new.execute(StoredEvent::redirect("new.txt", b"ok".to_vec()))?;
    assert_eq!(new.workspace().read("new.txt")?, "ok");

    fs::remove_dir_all(dir)?;
    Ok(())
}
/// 记录里带执行者：`user_id` 是链上事实，不是判定时的临时量。
#[test]
fn green_records_carry_the_executor() -> io::Result<()> {
    use reassay::instruction::decode_user;

    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    let id = kernel.grant(&[Action::Write])?;
    let mut user = engine(&dir, id);
    user.execute(StoredEvent::redirect("a.txt", b"hi".to_vec()))?;

    let records = engine(&dir, UserId::KERNEL).records()?;
    let users: Vec<Option<u64>> = records
        .iter()
        .filter(|r| r.kind == "instruction")
        .map(|r| decode_user(&r.payload))
        .collect();
    assert_eq!(
        users,
        vec![Some(0), Some(id)],
        "each instruction names its executor"
    );

    fs::remove_dir_all(dir)?;
    Ok(())
}
/// 每条记录都带 HLC；权限表的写多一个 `t0=`（开始修改），落链戳是「修改完成」。
#[test]
fn green_records_carry_hlc_and_grants_carry_two_stamps() -> io::Result<()> {
    let dir = temp_dir();
    let mut kernel = engine(&dir, UserId::KERNEL);
    let id = kernel.grant(&[Action::Write])?;
    let mut user = engine(&dir, id);
    user.execute(StoredEvent::redirect("a.txt", b"hi".to_vec()))?;

    let records = engine(&dir, UserId::KERNEL).records()?;
    let instruction: Vec<&str> = records
        .iter()
        .filter(|r| r.kind == "instruction")
        .map(|r| r.payload.as_str())
        .collect();

    assert!(instruction[0].starts_with("hlc="), "{}", instruction[0]);
    assert!(
        instruction[0].contains("\tt0=hlc="),
        "grant must carry t0: {}",
        instruction[0]
    );
    assert!(instruction[1].starts_with("hlc="), "{}", instruction[1]);
    assert!(
        !instruction[1].contains("t0="),
        "plain write has one stamp: {}",
        instruction[1]
    );

    fs::remove_dir_all(dir)?;
    Ok(())
}
