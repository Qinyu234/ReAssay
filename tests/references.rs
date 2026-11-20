//! F23：引用树是纯投影——文件字节进，两个方向出，可丢可重算。
//! 这里只钉五条验收，加上“看不懂的语法不产生边”这条底线。

use reassay::references::{forward, index, reverse};

#[test]
fn markdown_link_appears_in_both_directions() {
    let files = [("a.md", b"[x](b.md)" as &[u8]), ("b.md", b"# b" as &[u8])];
    let index = index(files);
    assert_eq!(reverse(&index, "b.md"), vec!["a.md".to_string()]);
    assert_eq!(forward(&index, "a.md"), vec!["b.md".to_string()]);
}

#[test]
fn python_import_maps_dots_to_paths() {
    let files = [
        ("x.py", b"from src.app import greet" as &[u8]),
        ("src/app.py", b"def greet(): pass" as &[u8]),
    ];
    let index = index(files);
    assert_eq!(forward(&index, "x.py"), vec!["src/app.py".to_string()]);
    assert_eq!(reverse(&index, "src/app.py"), vec!["x.py".to_string()]);
}

#[test]
fn missing_target_is_not_a_node() {
    let files = [("a.md", b"[x](missing.md)" as &[u8])];
    let index = index(files);
    assert!(reverse(&index, "missing.md").is_empty());
    assert!(!index.by_target.contains_key("missing.md"));
    assert!(forward(&index, "a.md").is_empty());
}

#[test]
fn self_reference_is_never_its_own_neighbour() {
    let files = [("a.md", b"[me](a.md)" as &[u8])];
    let index = index(files);
    assert!(reverse(&index, "a.md").is_empty());
    assert!(forward(&index, "a.md").is_empty());
}

#[test]
fn index_is_identical_across_runs_and_input_orders() {
    let files = [
        ("a.md", b"see [b](b.md) and @c.txt" as &[u8]),
        ("b.md", b"[[a]]" as &[u8]),
        ("c.txt", b"from src.app import greet" as &[u8]),
        ("src/app.py", b"def greet(): pass" as &[u8]),
    ];
    let first = index(files);
    let second = index(files);
    let mut shuffled = files;
    shuffled.reverse();
    let third = index(shuffled);
    assert_eq!(first, second);
    assert_eq!(first, third);
}

#[test]
fn schemes_and_bare_anchors_are_ignored() {
    let files = [("a.md", b"[x](https://example.com/y) [x](#anchor)" as &[u8])];
    let index = index(files);
    assert!(index.by_target.is_empty());
    assert!(forward(&index, "a.md").is_empty());
}
