#![no_main]

use libfuzzer_sys::fuzz_target;
use reassay_provider::Endpoint;

fuzz_target!(|data: &[u8]| {
    let Ok(raw) = std::str::from_utf8(data) else {
        return;
    };
    if let Ok(endpoint) = Endpoint::parse(raw) {
        assert!(raw.starts_with("http://"), "accepted non-http input: {raw:?}");
        assert!(!endpoint.host.is_empty(), "accepted empty host: {raw:?}");
        assert!(
            !endpoint.path_prefix.ends_with('/'),
            "path prefix kept a trailing slash: {raw:?}"
        );
    }
});
