use crate::fs_workspace::FsWorkspace;
use std::collections::{BTreeMap, BTreeSet};
use std::io;
use std::path::Path;

pub type World = BTreeMap<String, Vec<u8>>;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Difference {
    pub path: String,
    pub present_left: bool,
    pub present_right: bool,
}

pub fn snapshot(root: &str) -> io::Result<World> {
    if !Path::new(root).is_dir() {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            "trial root is not a directory",
        ));
    }
    FsWorkspace::open(root)?.snapshot()
}

pub fn first_difference(left: &World, right: &World) -> Option<Difference> {
    let mut paths = BTreeSet::new();
    paths.extend(left.keys().cloned());
    paths.extend(right.keys().cloned());
    for path in paths {
        let a = left.get(&path);
        let b = right.get(&path);
        if a != b {
            return Some(Difference {
                path,
                present_left: a.is_some(),
                present_right: b.is_some(),
            });
        }
    }
    None
}

#[cfg(test)]
mod tests {
    use super::*;

    fn world(entries: &[(&str, &str)]) -> World {
        entries
            .iter()
            .map(|(path, content)| (path.to_string(), content.as_bytes().to_vec()))
            .collect()
    }

    #[test]
    fn identical_worlds_have_no_difference() {
        let left = world(&[("a", "x"), ("b", "y")]);
        let right = world(&[("a", "x"), ("b", "y")]);
        assert_eq!(first_difference(&left, &right), None);
    }

    #[test]
    fn first_difference_is_the_smallest_path() {
        let left = world(&[("a", "x"), ("b", "x")]);
        let right = world(&[("a", "y"), ("b", "y")]);
        let diff = first_difference(&left, &right).unwrap();
        assert_eq!(diff.path, "a");
        assert!(diff.present_left);
        assert!(diff.present_right);
    }

    #[test]
    fn missing_path_is_reported_by_presence() {
        let left = world(&[("a", "x")]);
        let right = world(&[("a", "x"), ("b", "y")]);
        let diff = first_difference(&left, &right).unwrap();
        assert_eq!(diff.path, "b");
        assert!(!diff.present_left);
        assert!(diff.present_right);
    }

    #[test]
    fn byte_change_on_later_path_is_not_masked() {
        let left = world(&[("a", "x"), ("z", "old")]);
        let right = world(&[("a", "x"), ("z", "new")]);
        let diff = first_difference(&left, &right).unwrap();
        assert_eq!(diff.path, "z");
    }

    #[test]
    fn snapshot_rejects_missing_root() {
        assert!(snapshot("definitely-not-a-trial-root").is_err());
    }
}
