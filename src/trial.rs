//! REUSE 旁侧：[`trial.reuse/`](../trial.reuse/)（conformance 形状；A/B 仍 BUILD）。

use crate::fs_workspace::FsWorkspace;
use std::collections::{BTreeMap, BTreeSet};
use std::io;
use std::path::Path;

pub type PathBytes = BTreeMap<String, Vec<u8>>;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Difference {
    pub path: String,
    pub present_left: bool,
    pub present_right: bool,
}

pub fn snapshot(root: &str) -> io::Result<PathBytes> {
    if !Path::new(root).is_dir() {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            "trial root is not a directory",
        ));
    }
    FsWorkspace::open(root)?.snapshot()
}

pub fn first_difference(left: &PathBytes, right: &PathBytes) -> Option<Difference> {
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

    fn path_bytes(entries: &[(&str, &str)]) -> PathBytes {
        entries
            .iter()
            .map(|(path, content)| (path.to_string(), content.as_bytes().to_vec()))
            .collect()
    }

    fn small_path_bytes() -> Vec<PathBytes> {
        let paths = ["a", "b", "c"];
        let choices: [Option<&[u8]>; 3] = [None, Some(b"x"), Some(b"y")];
        let mut out = Vec::new();
        for code in 0..3usize.pow(paths.len() as u32) {
            let mut n = code;
            let mut candidate = PathBytes::new();
            for path in &paths {
                if let Some(bytes) = choices[n % 3] {
                    candidate.insert(path.to_string(), bytes.to_vec());
                }
                n /= 3;
            }
            out.push(candidate);
        }
        out
    }

    fn lcg(state: &mut u64) -> u64 {
        *state = state
            .wrapping_mul(6364136223846793005)
            .wrapping_add(1442695040888963407);
        *state >> 33
    }

    #[test]
    fn green_identical_worlds_have_no_difference() {
        let left = path_bytes(&[("a", "x"), ("b", "y")]);
        let right = path_bytes(&[("a", "x"), ("b", "y")]);
        assert_eq!(first_difference(&left, &right), None);
    }

    #[test]
    fn green_first_difference_is_smallest_path() {
        let left = path_bytes(&[("a", "x"), ("b", "x")]);
        let right = path_bytes(&[("a", "y"), ("b", "y")]);
        let diff = first_difference(&left, &right).unwrap();
        assert_eq!(diff.path, "a");
        assert!(diff.present_left);
        assert!(diff.present_right);
    }

    #[test]
    fn green_missing_path_reports_presence() {
        let left = path_bytes(&[("a", "x")]);
        let right = path_bytes(&[("a", "x"), ("b", "y")]);
        let diff = first_difference(&left, &right).unwrap();
        assert_eq!(diff.path, "b");
        assert!(!diff.present_left);
        assert!(diff.present_right);
    }

    #[test]
    fn green_later_byte_change_not_masked() {
        let left = path_bytes(&[("a", "x"), ("z", "old")]);
        let right = path_bytes(&[("a", "x"), ("z", "new")]);
        assert_eq!(first_difference(&left, &right).unwrap().path, "z");
    }

    #[test]
    fn red_snapshot_rejects_missing_root() {
        assert!(snapshot("definitely-not-a-trial-root").is_err());
    }

    #[test]
    fn red_snapshot_rejects_regular_file() {
        assert!(snapshot("Cargo.toml").is_err());
    }

    #[test]
    fn red_empty_vs_nonempty_is_detected() {
        let left = PathBytes::new();
        let right = path_bytes(&[("only", "x")]);
        let diff = first_difference(&left, &right).unwrap();
        assert_eq!(diff.path, "only");
        assert!(!diff.present_left);
        assert!(diff.present_right);
    }

    #[test]
    fn red_swapped_arms_keep_path_and_swap_presence() {
        let left = path_bytes(&[("a", "x"), ("c", "z")]);
        let right = path_bytes(&[("b", "y"), ("c", "w")]);
        let forward = first_difference(&left, &right).unwrap();
        let backward = first_difference(&right, &left).unwrap();
        assert_eq!(forward.path, backward.path);
        assert_eq!(forward.present_left, backward.present_right);
        assert_eq!(forward.present_right, backward.present_left);
    }

    #[test]
    fn exhaustive_small_worlds_satisfy_laws() {
        let worlds = small_path_bytes();
        assert_eq!(worlds.len(), 27);
        for left in &worlds {
            for right in &worlds {
                let diff = first_difference(left, right);
                if left == right {
                    assert!(diff.is_none());
                    continue;
                }
                let found = diff.expect("distinct worlds must report a difference");
                assert_eq!(found.present_left, left.contains_key(&found.path));
                assert_eq!(found.present_right, right.contains_key(&found.path));
                assert_ne!(left.get(&found.path), right.get(&found.path));
                for path in left.keys().chain(right.keys()) {
                    if path < &found.path {
                        assert_eq!(left.get(path), right.get(path));
                    }
                }
                let swapped = first_difference(right, left).unwrap();
                assert_eq!(swapped.path, found.path);
            }
        }
    }

    #[test]
    fn fuzz_random_worlds_satisfy_core_law() {
        let mut seed = 0x5eed_1234_5678_9abc_u64;
        let names = ["a", "b", "c", "d", "e", "z", "m/n"];
        let values = ["", "x", "y", "zz", "longer"];
        for _ in 0..2000 {
            let mut left = PathBytes::new();
            let mut right = PathBytes::new();
            for name in &names {
                if lcg(&mut seed) % 4 != 0 {
                    let value = values[(lcg(&mut seed) as usize) % values.len()];
                    left.insert(name.to_string(), value.as_bytes().to_vec());
                }
                if lcg(&mut seed) % 4 != 0 {
                    let value = values[(lcg(&mut seed) as usize) % values.len()];
                    right.insert(name.to_string(), value.as_bytes().to_vec());
                }
            }
            let diff = first_difference(&left, &right);
            assert_eq!(diff.is_none(), left == right);
            if let Some(found) = diff {
                assert_ne!(left.get(&found.path), right.get(&found.path));
                assert_eq!(found.present_left, left.contains_key(&found.path));
                assert_eq!(found.present_right, right.contains_key(&found.path));
            }
        }
    }

    #[test]
    fn multiple_candidate_arms_each_report_own_difference() {
        let base = path_bytes(&[("a", "x"), ("b", "y")]);
        let arms = [
            path_bytes(&[("a", "x"), ("b", "y")]),
            path_bytes(&[("a", "X"), ("b", "y")]),
            path_bytes(&[("a", "x"), ("b", "y"), ("c", "z")]),
            path_bytes(&[("b", "y")]),
        ];
        let reported: Vec<Option<String>> = arms
            .iter()
            .map(|arm| first_difference(&base, arm).map(|found| found.path))
            .collect();
        assert_eq!(
            reported,
            vec![
                None,
                Some("a".to_string()),
                Some("c".to_string()),
                Some("a".to_string())
            ]
        );
    }
}
