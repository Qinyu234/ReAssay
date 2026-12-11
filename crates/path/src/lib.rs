//! Canonical relative path validation.
//!
//! A `RelPath` is the only path type that crosses the boundary into a filesystem root.
//! It is validated once at the boundary and trusted inside.

use std::fmt;

/// Maximum bytes in one path segment.
pub const MAX_SEGMENT_BYTES: usize = 255;
/// Maximum bytes in a whole path.
pub const MAX_PATH_BYTES: usize = 4096;

/// Every way a candidate path can be rejected.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum PathError {
    Empty,
    TooLong,
    Absolute,
    EmptySegment,
    ParentSegment,
    DotSegment,
    Nul,
    Backslash,
    Colon,
    TrailingSpace,
    TrailingDot,
    ReservedName,
}

impl PathError {
    /// Stable machine-readable code used on the wire.
    pub fn code(self) -> &'static str {
        "invalid_path"
    }
}

impl fmt::Display for PathError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(PATH_MESSAGES[*self as usize])
    }
}

impl std::error::Error for PathError {}

const PATH_MESSAGES: [&str; 12] = [
    "The path is empty. Enter a file or folder path inside the workspace.",
    "The path is too long. Shorten the folder or file name and try again.",
    "An absolute path is not allowed. Use a relative path inside the mounted folder.",
    "The path has an empty folder name (a double slash). Remove it and try again.",
    "The path uses '..' to go upward, which is not allowed. Stay inside the mounted folder.",
    "A standalone '.' segment is not needed. Use the path directly.",
    "The path contains a null character, which is not allowed.",
    "Backslashes are not allowed. Use '/' as the separator.",
    "A colon is not allowed in this path. Check the segment spelling.",
    "The path ends with a space. Trim it and try again.",
    "The path ends with a dot. Remove it and try again.",
    "That name is reserved by the system. Choose another folder or file name.",
];

const RESERVED_NAMES: [&str; 22] = [
    "con", "prn", "aux", "nul", "com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8",
    "com9", "lpt1", "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9",
];

fn has_drive_prefix(raw: &str) -> bool {
    let bytes = raw.as_bytes();
    if bytes.len() < 2 || !bytes[0].is_ascii_alphabetic() || bytes[1] != b':' {
        return false;
    }
    matches!(bytes.get(2), None | Some(b'/' | b'\\'))
}

fn is_reserved(segment: &str) -> bool {
    let stem = segment.split('.').next().unwrap_or(segment);
    let lowered = stem.to_ascii_lowercase();
    RESERVED_NAMES.contains(&lowered.as_str())
}

/// A validated path relative to one root. Never absolute, never escapes its root.
#[derive(Debug, Clone, PartialEq, Eq, Hash, PartialOrd, Ord)]
pub struct RelPath(String);

impl RelPath {
    /// The root itself. Not accepted from user input; produced internally.
    pub fn root() -> Self {
        RelPath(String::new())
    }

    /// True for the root path.
    pub fn is_root(&self) -> bool {
        self.0.is_empty()
    }

    /// Validate a candidate path.
    pub fn parse(raw: &str) -> Result<Self, PathError> {
        if raw.is_empty() {
            return Err(PathError::Empty);
        }
        if raw.len() > MAX_PATH_BYTES {
            return Err(PathError::TooLong);
        }
        if raw.starts_with('/') || raw.starts_with('\\') || has_drive_prefix(raw) {
            return Err(PathError::Absolute);
        }
        if raw.contains('\0') {
            return Err(PathError::Nul);
        }
        if raw.contains('\\') {
            return Err(PathError::Backslash);
        }
        if raw.contains(':') {
            return Err(PathError::Colon);
        }
        for segment in raw.split('/') {
            validate_segment(segment)?;
        }
        Ok(RelPath(raw.to_string()))
    }

    /// The path as validated text, always `/` separated.
    pub fn as_str(&self) -> &str {
        &self.0
    }

    /// Segments in order. Empty at the root.
    pub fn segments(&self) -> impl Iterator<Item = &str> {
        self.0.split('/').filter(|segment| !segment.is_empty())
    }

    /// Number of segments.
    pub fn depth(&self) -> usize {
        self.segments().count()
    }

    /// Last segment. Empty at the root.
    pub fn file_name(&self) -> &str {
        self.0.rsplit('/').next().unwrap_or("")
    }

    /// Parent path, `None` at the root.
    pub fn parent(&self) -> Option<RelPath> {
        self.0
            .rsplit_once('/')
            .map(|(head, _)| RelPath(head.to_string()))
    }

    /// Append one relative child path and revalidate the result.
    pub fn join(&self, child: &str) -> Result<RelPath, PathError> {
        if child.starts_with('/') || child.starts_with('\\') || has_drive_prefix(child) {
            return Err(PathError::Absolute);
        }
        if self.is_root() {
            return RelPath::parse(child);
        }
        RelPath::parse(&format!("{}/{}", self.0, child))
    }

    /// True when `self` equals `ancestor` or lies beneath it.
    pub fn is_within(&self, ancestor: &RelPath) -> bool {
        if ancestor.is_root() || self == ancestor {
            return true;
        }
        self.0.starts_with(&format!("{}/", ancestor.0))
    }

    /// Remove `ancestor` from the front, returning the remainder.
    pub fn strip_prefix(&self, ancestor: &RelPath) -> Option<RelPath> {
        if ancestor.is_root() {
            return Some(self.clone());
        }
        if self == ancestor {
            return None;
        }
        self.0
            .strip_prefix(&format!("{}/", ancestor.0))
            .map(|rest| RelPath(rest.to_string()))
    }

    /// Build from already-validated segments.
    pub fn from_segments(segments: &[&str]) -> Result<RelPath, PathError> {
        if segments.is_empty() {
            return Err(PathError::Empty);
        }
        RelPath::parse(&segments.join("/"))
    }
}

fn validate_segment(segment: &str) -> Result<(), PathError> {
    if segment.is_empty() {
        return Err(PathError::EmptySegment);
    }
    if segment == "." {
        return Err(PathError::DotSegment);
    }
    if segment == ".." {
        return Err(PathError::ParentSegment);
    }
    if segment.len() > MAX_SEGMENT_BYTES {
        return Err(PathError::TooLong);
    }
    if segment.ends_with(' ') {
        return Err(PathError::TrailingSpace);
    }
    if segment.ends_with('.') {
        return Err(PathError::TrailingDot);
    }
    if is_reserved(segment) {
        return Err(PathError::ReservedName);
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn accepts_ordinary_paths() {
        for raw in ["a", "a/b", "src/main.rs", "a b/c.txt", ".gitignore"] {
            assert!(RelPath::parse(raw).is_ok(), "{raw} should be accepted");
        }
    }

    #[test]
    fn rejects_every_error_class() {
        let cases = [
            ("", PathError::Empty),
            ("/abs", PathError::Absolute),
            (r"C:\x", PathError::Absolute),
            ("a//b", PathError::EmptySegment),
            ("a/", PathError::EmptySegment),
            ("a/../b", PathError::ParentSegment),
            ("a/./b", PathError::DotSegment),
            ("a\0b", PathError::Nul),
            (r"a\b", PathError::Backslash),
            ("a:b", PathError::Colon),
            ("a /b", PathError::TrailingSpace),
            ("a./b", PathError::TrailingDot),
            ("CON", PathError::ReservedName),
            ("dir/nul.txt", PathError::ReservedName),
        ];
        for (raw, expected) in cases {
            assert_eq!(RelPath::parse(raw).unwrap_err(), expected, "case {raw:?}");
        }
    }

    #[test]
    fn rejects_overlong_inputs() {
        let long_segment = "a".repeat(MAX_SEGMENT_BYTES + 1);
        assert_eq!(
            RelPath::parse(&long_segment).unwrap_err(),
            PathError::TooLong
        );
        let mut deep = String::from("a");
        while deep.len() <= MAX_PATH_BYTES {
            deep.push_str("/aaaaaaaa");
        }
        assert_eq!(RelPath::parse(&deep).unwrap_err(), PathError::TooLong);
    }

    #[test]
    fn join_stays_contained() {
        let base = RelPath::parse("src").unwrap();
        assert_eq!(base.join("main.rs").unwrap().as_str(), "src/main.rs");
        let escapes = [
            ("../x", PathError::ParentSegment),
            ("/etc/passwd", PathError::Absolute),
            ("a/../../b", PathError::ParentSegment),
            ("..\\..\\x", PathError::Backslash),
        ];
        for (escape, expected) in escapes {
            assert_eq!(
                base.join(escape).unwrap_err(),
                expected,
                "{escape} must not escape"
            );
        }
    }

    #[test]
    fn containment_is_prefix_on_segments() {
        let a = RelPath::parse("a").unwrap();
        let ab = RelPath::parse("ab").unwrap();
        let a_b = RelPath::parse("a/b").unwrap();
        assert!(a.is_within(&a));
        assert!(a_b.is_within(&a));
        assert!(!ab.is_within(&a), "sibling prefix must not count");
        assert!(!a.is_within(&a_b));
    }

    #[test]
    fn parent_and_file_name_agree() {
        let p = RelPath::parse("a/b/c.txt").unwrap();
        assert_eq!(p.file_name(), "c.txt");
        assert_eq!(p.parent().unwrap().as_str(), "a/b");
        assert_eq!(RelPath::parse("a").unwrap().parent(), None);
    }

    #[test]
    fn every_variant_has_a_friendly_message() {
        let cases = [
            (PathError::Empty, "empty"),
            (PathError::TooLong, "too long"),
            (PathError::Absolute, "absolute"),
            (PathError::EmptySegment, "double slash"),
            (PathError::ParentSegment, ".."),
            (PathError::DotSegment, "'.'"),
            (PathError::Nul, "null character"),
            (PathError::Backslash, "Backslashes"),
            (PathError::Colon, "colon"),
            (PathError::TrailingSpace, "space"),
            (PathError::TrailingDot, "dot"),
            (PathError::ReservedName, "reserved"),
        ];
        for (variant, keyword) in cases {
            let message = variant.to_string();
            assert!(message.contains(keyword), "{message}");
            assert!(!message.contains("invalid_path:"), "{message}");
            assert_eq!(variant.code(), "invalid_path");
        }
    }

    #[test]
    fn bare_drive_is_treated_as_absolute() {
        assert_eq!(RelPath::parse("C:").unwrap_err(), PathError::Absolute);
        assert_eq!(RelPath::parse("C:/x").unwrap_err(), PathError::Absolute);
        assert_eq!(RelPath::parse("a:b").unwrap_err(), PathError::Colon);
    }

    #[test]
    fn path_length_boundary_is_exact() {
        let mut parts: Vec<String> = (0..15).map(|_| "a".repeat(255)).collect();
        parts.push("a".repeat(127));
        parts.push("a".repeat(128));
        let exact = parts.join("/");
        assert_eq!(exact.len(), MAX_PATH_BYTES);
        assert!(
            RelPath::parse(&exact).is_ok(),
            "exactly MAX_PATH_BYTES fits"
        );

        let mut longer_parts = parts.clone();
        if let Some(last) = longer_parts.last_mut() {
            last.push('a');
        }
        let longer = longer_parts.join("/");
        assert_eq!(longer.len(), MAX_PATH_BYTES + 1);
        assert_eq!(RelPath::parse(&longer).unwrap_err(), PathError::TooLong);
    }

    #[test]
    fn segment_length_boundary_is_exact() {
        let exact = "a".repeat(MAX_SEGMENT_BYTES);
        assert!(
            RelPath::parse(&exact).is_ok(),
            "a full segment fits: {:?}",
            RelPath::parse(&exact).unwrap_err()
        );
        let longer = "a".repeat(MAX_SEGMENT_BYTES + 1);
        assert_eq!(RelPath::parse(&longer).unwrap_err(), PathError::TooLong);
    }

    #[test]
    fn segments_depth_and_root_are_exact() {
        let path = RelPath::parse("a/b/c").unwrap();
        assert_eq!(path.segments().collect::<Vec<_>>(), vec!["a", "b", "c"]);
        assert_eq!(path.depth(), 3);
        assert!(!path.is_root());

        let root = RelPath::root();
        assert!(root.is_root());
        assert_eq!(root.depth(), 0);
        assert_eq!(root.segments().count(), 0);
        assert_eq!(root.join("x").unwrap().as_str(), "x");
    }

    #[test]
    fn strip_prefix_removes_only_a_real_prefix() {
        let base = RelPath::parse("a/b").unwrap();
        let child = RelPath::parse("a/b/c").unwrap();
        assert_eq!(child.strip_prefix(&base).unwrap().as_str(), "c");
        assert!(base.strip_prefix(&base).is_none());
        assert!(RelPath::parse("a/bc")
            .unwrap()
            .strip_prefix(&base)
            .is_none());
        assert_eq!(child.strip_prefix(&RelPath::root()).unwrap(), child);
    }

    fn xorshift(state: &mut u64) -> u64 {
        let mut x = *state;
        x ^= x << 13;
        x ^= x >> 7;
        x ^= x << 17;
        *state = x;
        x
    }

    #[test]
    fn fuzz_parse_never_panics_and_never_escapes() {
        let alphabet = b"ab./\\: \0*?CON1";
        let mut state = 0x2545_F491_4F6C_DD1D_u64;
        for _ in 0..1_000_000 {
            let len = (xorshift(&mut state) % 24) as usize;
            let mut raw = String::with_capacity(len);
            for _ in 0..len {
                let idx = (xorshift(&mut state) as usize) % alphabet.len();
                raw.push(alphabet[idx] as char);
            }
            match RelPath::parse(&raw) {
                Ok(p) => assert_parsed_invariants(&p),
                Err(e) => assert_eq!(e.code(), "invalid_path"),
            }
        }
    }

    fn assert_parsed_invariants(p: &RelPath) {
        assert!(!p.as_str().starts_with('/'));
        assert!(!p.as_str().contains('\\'));
        assert!(!p.segments().any(str::is_empty));
        assert!(!p.segments().any(|s| s == ".." || s == "."));
        assert!(!p.as_str().contains(':'));
        assert_eq!(p.depth(), p.segments().count());
        if p.depth() == 1 {
            assert!(p.parent().is_none(), "a single segment has no parent");
            assert_eq!(p.file_name(), p.as_str());
        }
        if p.depth() > 1 {
            let rebuilt = p
                .parent()
                .expect("multi-segment has a parent")
                .join(p.file_name())
                .expect("rejoin");
            assert_eq!(&rebuilt, p, "parent + file_name must round-trip");
        }
        for other in ["x", "x/y", "."] {
            if let Ok(child) = p.join(other) {
                assert!(child.is_within(p), "{child:?} escaped {p:?}");
            }
        }
    }
}
