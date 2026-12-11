#![no_main]

use libfuzzer_sys::fuzz_target;
use reassay_pyflow::compile;

fuzz_target!(|data: &[u8]| {
    let Ok(source) = std::str::from_utf8(data) else {
        return;
    };

    let first = compile(source);
    let second = compile(source);
    assert_eq!(first, second, "compilation must be deterministic");
    if let (Ok(a), Ok(b)) = (&first, &second) {
        assert_eq!(reassay_pyflow::hash(a), reassay_pyflow::hash(b));
    }
});
