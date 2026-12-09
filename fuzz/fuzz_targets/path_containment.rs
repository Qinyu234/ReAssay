#![no_main]

use libfuzzer_sys::fuzz_target;
use reassay_path::RelPath;

fuzz_target!(|data: &[u8]| {
    let Ok(raw) = std::str::from_utf8(data) else {
        return;
    };
    let Ok(path) = RelPath::parse(raw) else {
        return;
    };

    // Containment invariants: a validated path can never escape its root.
    assert!(!path.as_str().starts_with('/'));
    assert!(!path.as_str().starts_with('\\'));
    assert!(!path.as_str().contains('\\'));
    assert!(!path.as_str().contains(':'));
    assert!(!path.segments().any(|segment| segment.is_empty()));
    assert!(!path.segments().any(|segment| segment == "." || segment == ".."));
    assert_eq!(path.depth(), path.segments().count());

    // Parent + file_name must round-trip on a multi-segment path.
    if path.depth() > 1 {
        let parent = path.parent().expect("multi-segment path has a parent");
        let rebuilt = parent
            .join(path.file_name())
            .expect("parent and file_name rejoin");
        assert_eq!(rebuilt, path, "parent plus file_name must round-trip");
    }
});
