#![no_main]

use libfuzzer_sys::fuzz_target;
use reassay_pyflow::compile;

fuzz_target!(|data: &[u8]| {
    let Ok(source) = std::str::from_utf8(data) else {
        return;
    };

    // Invariant: no panic on arbitrary bytes; a rejected source is an Err, not a crash.
    let first = compile(source);
    let second = compile(source);
    // Determinism: the same source compiles to the same IR twice.
    assert_eq!(first.is_ok(), second.is_ok());
    if let (Ok(a), Ok(b)) = (first, second) {
        assert_eq!(reassay_pyflow::hash(&a), reassay_pyflow::hash(&b));
    }
});
