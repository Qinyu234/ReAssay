use super::*;

#[test]
fn component_missing_distinguishes_absence_from_other_io_errors() {
    use std::io::ErrorKind;

    let kinds = [
        (ErrorKind::NotFound, true),
        (ErrorKind::PermissionDenied, false),
        (ErrorKind::NotADirectory, false),
        (ErrorKind::Other, false),
    ];
    for (kind, expected) in kinds {
        let error = std::io::Error::from(kind);
        assert_eq!(
            crate::write::component_missing(&error),
            expected,
            "{kind:?}"
        );
    }
}

#[cfg(unix)]
#[test]
fn non_not_found_component_errors_are_not_treated_as_absence() {
    let dir = TempDir::new("component-io-error");
    fs::write(dir.0.join("file"), b"x").unwrap();

    let error = crate::write::guard_components(&dir.0, &rel("file/child"), true).unwrap_err();

    match error {
        FsError::Io { source, .. } => {
            assert_eq!(source.kind(), std::io::ErrorKind::NotADirectory);
        }
        other => panic!("wrong error: {other:?}"),
    }
}

#[cfg(not(unix))]
#[test]
fn non_unix_chmod_records_false_prior_exec_and_preserves_bytes() {
    let dir = TempDir::new("non-unix-chmod");
    let path = rel("a.txt");
    fs::write(dir.0.join("a.txt"), b"x").unwrap();

    let inverse = chmod(&dir.0, &path, true).unwrap();

    match inverse {
        Inverse::RestoreExec { was_exec, .. } => assert!(!was_exec),
        other => panic!("wrong inverse: {other:?}"),
    }
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"x");
}

#[test]
fn tee_creates_replaces_and_compensates() {
    let dir = TempDir::new("tee");
    let path = rel("a.txt");
    tee(&dir.0, &path, b"first", false, false, false).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"first");
    let inverse = tee(&dir.0, &path, b"second", false, false, false).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"second");
    compensate(&dir.0, &[inverse]).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"first");
}

#[test]
fn tee_rejects_an_existing_when_absent_required() {
    let dir = TempDir::new("tee-absent");
    let path = rel("a.txt");
    tee(&dir.0, &path, b"x", false, false, true).unwrap();
    let error = tee(&dir.0, &path, b"y", false, false, true).unwrap_err();
    assert_eq!(error.code(), "exists");
}

#[test]
fn sed_replaces_and_compensates() {
    let dir = TempDir::new("sed");
    let path = rel("a.txt");
    fs::write(dir.0.join("a.txt"), b"red fox").unwrap();
    let inverse = sed(&dir.0, &path, b"red", b"brown", false).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"brown fox");
    compensate(&dir.0, &[inverse]).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"red fox");
}

#[test]
fn sed_rejects_a_missing_old_string() {
    let dir = TempDir::new("sed-miss");
    let path = rel("a.txt");
    fs::write(dir.0.join("a.txt"), b"red fox").unwrap();
    let error = sed(&dir.0, &path, b"blue", b"green", false).unwrap_err();
    assert_eq!(error.code(), "not_found");
}

#[test]
fn rm_restores_the_file_on_compensation() {
    let dir = TempDir::new("rm");
    let path = rel("a.txt");
    fs::write(dir.0.join("a.txt"), b"keep").unwrap();
    let inverse = rm(&dir.0, &path).unwrap();
    assert!(!dir.0.join("a.txt").exists());
    compensate(&dir.0, &[inverse]).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"keep");
}

#[test]
fn rm_removes_an_empty_directory() {
    let dir = TempDir::new("rm-empty-dir");
    fs::create_dir(dir.0.join("empty")).unwrap();
    let inverse = rm(&dir.0, &rel("empty")).unwrap();
    assert!(!dir.0.join("empty").exists());
    compensate(&dir.0, &[inverse]).unwrap();
    assert!(dir.0.join("empty").is_dir());
}

#[test]
fn mv_renames_and_compensates() {
    let dir = TempDir::new("mv");
    fs::write(dir.0.join("a.txt"), b"moved").unwrap();
    let src = rel("a.txt");
    let dst = rel("b.txt");
    let inverse = mv(&dir.0, &src, &dst).unwrap();
    assert!(dir.0.join("b.txt").exists());
    compensate(&dir.0, &[inverse]).unwrap();
    assert!(dir.0.join("a.txt").exists());
}

#[test]
fn mkdir_and_rmdir_round_trip() {
    let dir = TempDir::new("mkdir");
    let sub = rel("sub");
    let created = mkdir(&dir.0, &sub).unwrap();
    assert!(dir.0.join("sub").is_dir());
    let removed = rmdir(&dir.0, &sub).unwrap();
    assert!(!dir.0.join("sub").exists());
    compensate(&dir.0, &[removed]).unwrap();
    assert!(dir.0.join("sub").is_dir());
    compensate(&dir.0, &[created]).unwrap();
    assert!(!dir.0.join("sub").exists());
}

#[test]
fn batch_failure_compensates_prior_atoms() {
    let dir = TempDir::new("batch");
    fs::write(dir.0.join("a.txt"), b"old").unwrap();
    let inverses = vec![tee(&dir.0, &rel("a.txt"), b"new", false, false, false).unwrap()];
    let failed = tee(&dir.0, &rel("a.txt"), b"again", false, false, true);
    assert!(matches!(failed.unwrap_err(), FsError::Exists(_)));
    compensate(&dir.0, &inverses).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"old");
}

#[test]
fn compensation_restores_the_tree_hash() {
    let dir = TempDir::new("tree");
    fs::write(dir.0.join("a.txt"), b"one").unwrap();
    fs::write(dir.0.join("b.txt"), b"two").unwrap();
    let before = tree_hash(&dir.0);
    let before_state = tree_snapshot(&dir.0);

    let inverses = vec![
        tee(&dir.0, &rel("c.txt"), b"three", false, true, false).unwrap(),
        sed(&dir.0, &rel("a.txt"), b"one", b"1", false).unwrap(),
        mv(&dir.0, &rel("b.txt"), &rel("d.txt")).unwrap(),
    ];

    assert_ne!(tree_hash(&dir.0), before);
    assert_ne!(tree_snapshot(&dir.0), before_state);
    compensate(&dir.0, &inverses).unwrap();
    assert_eq!(tree_hash(&dir.0), before);
    assert_eq!(tree_snapshot(&dir.0), before_state);
}

#[test]
fn tee_appends_prior_bytes() {
    let dir = TempDir::new("tee-append");
    let path = rel("a.txt");
    tee(&dir.0, &path, b"first", false, false, false).unwrap();
    tee(&dir.0, &path, b" second", true, false, false).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"first second");
}

#[test]
fn sed_all_replaces_every_match() {
    let dir = TempDir::new("sed-all");
    let path = rel("a.txt");
    fs::write(dir.0.join("a.txt"), b"red red red").unwrap();
    sed(&dir.0, &path, b"red", b"blue", true).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"blue blue blue");
}

#[test]
fn sed_insert_embeds_at_offset() {
    let dir = TempDir::new("sed-ins");
    let path = rel("a.txt");
    fs::write(dir.0.join("a.txt"), b"hello\nworld").unwrap();
    sed_insert(&dir.0, &path, 1, 2, b"XY").unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"heXYllo\nworld");
}

#[test]
fn sed_insert_rejects_missing_line() {
    let dir = TempDir::new("sed-ins-miss");
    let path = rel("a.txt");
    fs::write(dir.0.join("a.txt"), b"a\nb").unwrap();
    assert_eq!(
        sed_insert(&dir.0, &path, 0, 0, b"x").unwrap_err().code(),
        "not_found"
    );
    assert_eq!(
        sed_insert(&dir.0, &path, 999, 0, b"x").unwrap_err().code(),
        "not_found"
    );
}

#[test]
fn sed_delete_removes_range_and_clamps() {
    let dir = TempDir::new("sed-del");
    let path = rel("a.txt");
    fs::write(dir.0.join("a.txt"), b"hello").unwrap();
    sed_delete(&dir.0, &path, 1, 1, 2).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"hlo");
    fs::write(dir.0.join("a.txt"), b"hello").unwrap();
    sed_delete(&dir.0, &path, 1, 9, 5).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"hello");
}

#[test]
fn rm_rejects_nonempty_directory() {
    let dir = TempDir::new("rm-dir");
    let sub = dir.0.join("sub");
    fs::create_dir(&sub).unwrap();
    fs::write(sub.join("x.txt"), b"x").unwrap();
    let error = rm(&dir.0, &rel("sub")).unwrap_err();
    assert_eq!(error.code(), "not_empty");
}

#[test]
fn touch_creates_empty_and_keeps_existing() {
    let dir = TempDir::new("touch");
    let absent = rel("new.txt");
    touch(&dir.0, &absent).unwrap();
    assert_eq!(fs::read(dir.0.join("new.txt")).unwrap(), b"");

    fs::write(dir.0.join("old.txt"), b"keep").unwrap();
    touch(&dir.0, &rel("old.txt")).unwrap();
    assert_eq!(fs::read(dir.0.join("old.txt")).unwrap(), b"keep");
}

#[test]
fn truncate_cuts_and_pads() {
    let dir = TempDir::new("truncate");
    fs::write(dir.0.join("a.txt"), b"hello").unwrap();
    truncate(&dir.0, &rel("a.txt"), 3).unwrap();
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"hel");
    truncate(&dir.0, &rel("a.txt"), 6).unwrap();
    assert_eq!(
        fs::read(dir.0.join("a.txt")).unwrap(),
        [b'h', b'e', b'l', 0, 0, 0]
    );
}

#[test]
fn cp_copies_bytes_and_rejects_existing_target() {
    let dir = TempDir::new("cp");
    fs::write(dir.0.join("a.txt"), b"copy-me").unwrap();
    cp(&dir.0, &rel("a.txt"), &rel("b.txt")).unwrap();
    assert_eq!(fs::read(dir.0.join("b.txt")).unwrap(), b"copy-me");
    let error = cp(&dir.0, &rel("a.txt"), &rel("b.txt")).unwrap_err();
    assert_eq!(error.code(), "exists");
}

#[test]
fn cp_compensates_by_removing_the_copy() {
    let dir = TempDir::new("cp-rt");
    fs::write(dir.0.join("a.txt"), b"x").unwrap();
    let inverse = cp(&dir.0, &rel("a.txt"), &rel("b.txt")).unwrap();
    assert!(dir.0.join("b.txt").exists());
    compensate(&dir.0, &[inverse]).unwrap();
    assert!(!dir.0.join("b.txt").exists());
    assert_eq!(fs::read(dir.0.join("a.txt")).unwrap(), b"x");
}

#[test]
fn rmdir_rejects_nonempty_directory() {
    let dir = TempDir::new("rmdir-dir");
    let sub = dir.0.join("sub");
    fs::create_dir(&sub).unwrap();
    fs::write(sub.join("x.txt"), b"x").unwrap();
    let error = rmdir(&dir.0, &rel("sub")).unwrap_err();
    assert_eq!(error.code(), "not_empty");
}

#[cfg(unix)]
#[test]
fn chmod_sets_clears_exec_bit_and_compensates() {
    use std::os::unix::fs::PermissionsExt;
    let dir = TempDir::new("chmod");
    let path = rel("run.sh");
    fs::write(dir.0.join("run.sh"), b"#!/bin/sh\n").unwrap();

    assert!(!stat(&dir.0, &path).unwrap().exec);

    let inverse = chmod(&dir.0, &path, true).unwrap();
    assert!(stat(&dir.0, &path).unwrap().exec);

    let exec_path = rel("exec.sh");
    fs::write(dir.0.join("exec.sh"), b"x").unwrap();
    fs::set_permissions(dir.0.join("exec.sh"), fs::Permissions::from_mode(0o755)).unwrap();
    let already = chmod(&dir.0, &exec_path, true).unwrap();
    assert!(stat(&dir.0, &exec_path).unwrap().exec);
    if let Inverse::RestoreExec { was_exec, .. } = already {
        assert!(was_exec);
    }

    chmod(&dir.0, &path, false).unwrap();
    assert!(!stat(&dir.0, &path).unwrap().exec);

    compensate(&dir.0, &[inverse]).unwrap();
    assert!(!stat(&dir.0, &path).unwrap().exec);
}

#[cfg(unix)]
#[test]
fn symlink_components_and_leaves_are_rejected_but_moved_as_leaves() {
    use std::os::unix::fs::symlink;

    let dir = TempDir::new("symlink-guard");
    fs::create_dir(dir.0.join("real")).unwrap();
    fs::write(dir.0.join("real").join("file"), b"x").unwrap();
    symlink(dir.0.join("real"), dir.0.join("linked-dir")).unwrap();
    symlink(dir.0.join("real").join("file"), dir.0.join("linked-file")).unwrap();

    let through_dir = tee(&dir.0, &rel("linked-dir/new"), b"x", false, false, false).unwrap_err();
    assert!(matches!(through_dir, FsError::WrongKind(_)));
    let through_file = tee(&dir.0, &rel("linked-dir/file"), b"x", false, false, false).unwrap_err();
    assert!(matches!(through_file, FsError::WrongKind(_)));
    let leaf = tee(&dir.0, &rel("linked-file"), b"x", false, false, false).unwrap_err();
    assert!(matches!(leaf, FsError::WrongKind(_)));

    let destination = rel("moved-link");
    mv(&dir.0, &rel("linked-file"), &destination).unwrap();
    assert!(fs::symlink_metadata(dir.0.join("moved-link")).is_ok());

    let linked_root = dir.0.join("linked-root");
    symlink(dir.0.join("real"), &linked_root).unwrap();
    let through_root = tee(
        &linked_root,
        &rel("created-through-root"),
        b"x",
        false,
        false,
        false,
    )
    .unwrap_err();
    assert!(matches!(through_root, FsError::WrongKind(_)));
    assert!(!dir.0.join("real").join("created-through-root").exists());
}
