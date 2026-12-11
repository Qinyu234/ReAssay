//! Workspace overlay.
//!
//! A workspace is an ordered list of mounts. Virtual paths are resolved by
//! longest matching prefix; equal prefixes favour the later mount. A host source
//! path never leaves this crate.

use reassay_path::RelPath;
use std::fmt;
use std::path::{Path, PathBuf};

/// One mount: a virtual prefix backed by one host directory.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MountSpec {
    pub mount_path: RelPath,
    pub source: PathBuf,
    pub snapshot: Option<[u8; 32]>,
}

/// Errors raised by overlay resolution.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum WorkspaceError {
    NotUnderMount,
    InvalidMount { empty_source: bool },
}

impl WorkspaceError {
    pub fn code(self) -> &'static str {
        match self {
            WorkspaceError::NotUnderMount => "not_under_mount",
            WorkspaceError::InvalidMount { .. } => "invalid_mount",
        }
    }
}

impl fmt::Display for WorkspaceError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            WorkspaceError::NotUnderMount => write!(
                f,
                "That path is outside every mounted folder. Pick a path under a mount."
            ),
            WorkspaceError::InvalidMount { empty_source } => {
                if *empty_source {
                    write!(
                        f,
                        "The mount source path is empty. Provide an existing folder."
                    )
                } else {
                    write!(
                        f,
                        "The mount source is not a readable folder. Check the path."
                    )
                }
            }
        }
    }
}

impl std::error::Error for WorkspaceError {}

/// The ordered mount list of one workspace.
#[derive(Debug, Clone, Default)]
pub struct Overlay {
    mounts: Vec<MountSpec>,
}

impl Overlay {
    /// Build from mounts in insertion order.
    pub fn new(mounts: Vec<MountSpec>) -> Overlay {
        Overlay { mounts }
    }

    /// Mounts in insertion order.
    pub fn mounts(&self) -> &[MountSpec] {
        &self.mounts
    }

    /// Add a mount. A later mount at the same virtual path sits on top.
    pub fn push(&mut self, mount: MountSpec) {
        self.mounts.push(mount);
    }

    /// Remove mounts at one virtual path.
    pub fn remove(&mut self, mount_path: &RelPath) -> bool {
        let before = self.mounts.len();
        self.mounts.retain(|mount| &mount.mount_path != mount_path);
        self.mounts.len() != before
    }

    /// Every layer that could serve `virtual_path`, highest layer first.
    ///
    /// Ordering: deeper prefix first; equal depth favours the later mount.
    pub fn candidates(&self, virtual_path: &RelPath) -> Vec<(&MountSpec, RelPath)> {
        let mut matched: Vec<(usize, &MountSpec, RelPath)> = Vec::new();
        for (index, mount) in self.mounts.iter().enumerate() {
            if !virtual_path.is_within(&mount.mount_path) {
                continue;
            }
            let Some(rest) = mount_rest(mount, virtual_path) else {
                continue;
            };
            matched.push((index, mount, rest));
        }
        matched.sort_by(|left, right| {
            right
                .1
                .mount_path
                .depth()
                .cmp(&left.1.mount_path.depth())
                .then(right.0.cmp(&left.0))
        });
        matched
            .into_iter()
            .map(|(_, mount, rest)| (mount, rest))
            .collect()
    }

    /// The top layer for a path, whether or not it exists on disk.
    pub fn top(&self, virtual_path: &RelPath) -> Result<(&MountSpec, RelPath), WorkspaceError> {
        self.candidates(virtual_path)
            .into_iter()
            .next()
            .ok_or(WorkspaceError::NotUnderMount)
    }

    /// The highest layer whose host path exists.
    pub fn find_existing(
        &self,
        virtual_path: &RelPath,
    ) -> Result<Option<(&MountSpec, RelPath)>, WorkspaceError> {
        let candidates = self.candidates(virtual_path);
        if candidates.is_empty() {
            return Err(WorkspaceError::NotUnderMount);
        }
        for (mount, rest) in candidates {
            let host = host_path(mount, &rest);
            if std::fs::symlink_metadata(host).is_ok() {
                return Ok(Some((mount, rest)));
            }
        }
        Ok(None)
    }

    /// Merge one directory listing across every layer. A name appears once, from
    /// the highest layer that owns it.
    pub fn merge_names(&self, virtual_dir: &RelPath) -> Result<Vec<String>, WorkspaceError> {
        let candidates = self.candidates(virtual_dir);
        if candidates.is_empty() {
            return Err(WorkspaceError::NotUnderMount);
        }
        let mut seen: Vec<String> = Vec::new();
        for (mount, rest) in candidates {
            let host = host_path(mount, &rest);
            let Ok(read) = std::fs::read_dir(&host) else {
                continue;
            };
            for item in read.flatten() {
                let name = item.file_name().to_string_lossy().to_string();
                if RelPath::parse(&name).is_err() {
                    continue;
                }
                if !seen.iter().any(|existing| existing == &name) {
                    seen.push(name);
                }
            }
        }
        seen.sort();
        Ok(seen)
    }
}

/// The remainder after a mount prefix, if the path is under the mount.
fn mount_rest(mount: &MountSpec, virtual_path: &RelPath) -> Option<RelPath> {
    if mount.mount_path.is_root() {
        return Some(virtual_path.clone());
    }
    if virtual_path == &mount.mount_path {
        return Some(RelPath::root());
    }
    virtual_path.strip_prefix(&mount.mount_path)
}

/// Host path for one mount plus a remainder. Never returned to a caller.
pub fn host_path(mount: &MountSpec, rest: &RelPath) -> PathBuf {
    let mut out = mount.source.clone();
    for segment in rest.segments() {
        out.push(segment);
    }
    out
}

/// A mount whose source is not a directory is rejected at registration.
pub fn validate_source(source: &Path) -> Result<(), WorkspaceError> {
    if source.as_os_str().is_empty() {
        return Err(WorkspaceError::InvalidMount { empty_source: true });
    }
    let is_real_dir = std::fs::symlink_metadata(source)
        .is_ok_and(|metadata| metadata.is_dir() && !metadata.file_type().is_symlink());
    if !is_real_dir {
        return Err(WorkspaceError::InvalidMount {
            empty_source: false,
        });
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::fs;

    fn path(raw: &str) -> RelPath {
        RelPath::parse(raw).unwrap()
    }

    use reassay_test_support::{ScratchDir, TempDir};

    fn tmp(name: &str) -> ScratchDir {
        TempDir::new(&format!("reassay-ws-{name}"))
    }

    fn mount(virtual_path: &str, source: PathBuf) -> MountSpec {
        MountSpec {
            mount_path: path(virtual_path),
            source,
            snapshot: None,
        }
    }

    #[test]
    fn error_codes_have_friendly_messages() {
        assert_eq!(WorkspaceError::NotUnderMount.code(), "not_under_mount");
        assert!(WorkspaceError::NotUnderMount
            .to_string()
            .contains("mounted folder"));
        let empty = WorkspaceError::InvalidMount { empty_source: true };
        assert_eq!(empty.code(), "invalid_mount");
        assert!(empty.to_string().contains("empty"));
        let bad = WorkspaceError::InvalidMount {
            empty_source: false,
        };
        assert_eq!(bad.code(), "invalid_mount");
        assert!(bad.to_string().contains("readable folder"));
    }

    #[test]
    fn push_and_mounts_are_observable() {
        let dir = tmp("push");
        fs::write(dir.join("x.txt"), b"x").unwrap();
        let mut overlay = Overlay::default();
        assert_eq!(overlay.mounts(), []);
        overlay.push(mount("a", dir.path()));
        assert_eq!(overlay.mounts().len(), 1);
        assert_eq!(overlay.mounts()[0].mount_path.as_str(), "a");
        assert!(overlay.top(&path("a/x.txt")).is_ok());
    }

    #[test]
    fn remove_reports_whether_it_removed() {
        let overlay_dir = tmp("remove");
        let mut overlay = Overlay::new(vec![mount("a", overlay_dir.path())]);
        assert!(overlay.remove(&path("a")));
        assert_eq!(overlay.mounts(), []);
        assert!(!overlay.remove(&path("a")));
    }

    #[test]
    fn longest_prefix_wins() {
        let outer = tmp("outer");
        let inner = tmp("inner");
        fs::write(outer.join("x.txt"), b"outer").unwrap();
        fs::write(inner.join("x.txt"), b"inner").unwrap();
        let overlay = Overlay::new(vec![
            mount("a", outer.path()),
            mount("a/src/gen", inner.path()),
        ]);
        let (mount_spec, rest) = overlay.top(&path("a/src/gen/x.txt")).unwrap();
        assert_eq!(mount_spec.mount_path.as_str(), "a/src/gen");
        assert_eq!(rest.as_str(), "x.txt");
    }

    #[test]
    fn equal_prefix_favours_the_later_mount() {
        let first = tmp("first");
        let second = tmp("second");
        let overlay = Overlay::new(vec![mount("a", first.path()), mount("a", second.path())]);
        let (mount_spec, _) = overlay.top(&path("a/x")).unwrap();
        assert_eq!(mount_spec.source, second.path());
        let mut reversed = Overlay::new(vec![mount("a", second.path()), mount("a", first.path())]);
        let (mount_spec, _) = reversed.top(&path("a/x")).unwrap();
        assert_eq!(mount_spec.source, first.path());
        reversed.remove(&path("a"));
        assert!(matches!(
            reversed.top(&path("a/x")),
            Err(WorkspaceError::NotUnderMount)
        ));
    }

    #[test]
    fn outside_any_mount_is_rejected() {
        let only = tmp("only");
        let overlay = Overlay::new(vec![mount("a", only.path())]);
        assert_eq!(
            overlay.top(&path("b/x")).unwrap_err().code(),
            "not_under_mount"
        );
        assert_eq!(overlay.candidates(&path("ab/x")).len(), 0);
    }

    #[test]
    fn a_read_falls_through_to_a_lower_layer() {
        let top_dir = tmp("ft-top");
        let bottom_dir = tmp("ft-bottom");
        fs::write(bottom_dir.join("only.txt"), b"bottom").unwrap();
        let overlay = Overlay::new(vec![
            mount("a", bottom_dir.path()),
            mount("a", top_dir.path()),
        ]);
        let (mount_spec, rest) = overlay.find_existing(&path("a/only.txt")).unwrap().unwrap();
        assert_eq!(mount_spec.source, bottom_dir.path());
        assert_eq!(rest.as_str(), "only.txt");
    }

    #[test]
    fn listing_merges_names_and_hides_lower_duplicates() {
        let top_dir = tmp("merge-top");
        let bottom_dir = tmp("merge-bottom");
        fs::write(top_dir.join("shared.txt"), b"top").unwrap();
        fs::write(bottom_dir.join("shared.txt"), b"bottom").unwrap();
        fs::write(bottom_dir.join("extra.txt"), b"only").unwrap();
        let overlay = Overlay::new(vec![
            mount("a", bottom_dir.path()),
            mount("a", top_dir.path()),
        ]);
        let names = overlay.merge_names(&path("a")).unwrap();
        assert_eq!(
            names,
            vec!["extra.txt".to_string(), "shared.txt".to_string()]
        );
    }

    #[test]
    fn root_mount_serves_everything() {
        let dir = tmp("root");
        fs::write(dir.join("f.txt"), b"x").unwrap();
        let overlay = Overlay::new(vec![mount("a", dir.path())]);
        let (_, rest) = overlay.top(&path("a/f.txt")).unwrap();
        assert_eq!(rest.as_str(), "f.txt");
    }

    #[test]
    fn mount_point_itself_resolves_to_an_empty_remainder() {
        let point = tmp("point");
        let overlay = Overlay::new(vec![mount("a/b", point.path())]);
        let (_, rest) = overlay.top(&path("a/b")).unwrap();
        assert!(rest.is_root());
    }

    #[test]
    fn validate_source_rejects_files_and_empty() {
        let dir = tmp("validate");
        let file = dir.join("f.txt");
        fs::write(&file, b"x").unwrap();
        assert!(validate_source(&dir).is_ok());
        assert_eq!(
            validate_source(&file).unwrap_err(),
            WorkspaceError::InvalidMount {
                empty_source: false
            }
        );
        assert_eq!(
            validate_source(Path::new("")).unwrap_err(),
            WorkspaceError::InvalidMount { empty_source: true }
        );
    }

    fn xorshift(state: &mut u64) -> u64 {
        let mut x = *state;
        x ^= x << 13;
        x ^= x >> 7;
        x ^= x << 17;
        *state = x;
        x
    }

    fn random_prefix(state: &mut u64) -> RelPath {
        let segments = 1 + (xorshift(state) % 3) as usize;
        let mut parts: Vec<String> = Vec::new();
        for _ in 0..segments {
            let c = b"abc"[(xorshift(state) % 3) as usize] as char;
            parts.push(c.to_string());
        }
        RelPath::parse(&parts.join("/")).unwrap()
    }

    fn naive_winner<'a>(mounts: &'a [MountSpec], query: &RelPath) -> Option<&'a MountSpec> {
        let mut best: Option<(usize, &MountSpec)> = None;
        for (index, mount) in mounts.iter().enumerate() {
            if !query.is_within(&mount.mount_path) {
                continue;
            }
            let depth = mount.mount_path.depth();
            let better = match best {
                Some((best_index, best_mount)) => {
                    depth > best_mount.mount_path.depth()
                        || (depth == best_mount.mount_path.depth() && index > best_index)
                }
                None => true,
            };
            if better {
                best = Some((index, mount));
            }
        }
        best.map(|(_, mount)| mount)
    }

    #[test]
    fn overlay_matches_naive_reference_over_random_mounts() {
        let mut state = 0x9E37_79B9_7F4A_7C15_u64;
        for _ in 0..10_000 {
            let mount_count = 1 + (xorshift(&mut state) % 4) as usize;
            let mounts: Vec<MountSpec> = (0..mount_count)
                .map(|index| MountSpec {
                    mount_path: random_prefix(&mut state),
                    source: PathBuf::from(format!("/src-{index}")),
                    snapshot: None,
                })
                .collect();
            let overlay = Overlay::new(mounts.clone());
            let query = random_prefix(&mut state);
            let expected = naive_winner(&mounts, &query);
            match overlay.top(&query) {
                Ok((got, _)) => {
                    let expected = expected.expect("top succeeds, a winner must exist");
                    assert_eq!(got.mount_path, expected.mount_path);
                }
                Err(WorkspaceError::NotUnderMount) => {
                    assert!(expected.is_none(), "an eligible mount must resolve");
                }
                Err(_) => unreachable!("top only rejects paths outside mounts"),
            }
        }
    }
}
