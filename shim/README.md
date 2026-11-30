# ReAssay Five-Language Shim Index (`reassay_shim`)

- [`python/reassay_shim.py`](python/reassay_shim.py) — Python 3 zero-dependency stdlib shim (`socket` + `json`), exposing `cat`, `ls`, `grep`, `diff`, `sed`, `rm`, `rm_restore`, `mv`, `mkdir`, `rmdir`, `bash`, `exec_blocked`, and quarantined `curl` (default-denied unless Two-Room grant is active).
- [`ts/reassay_shim.ts`](ts/reassay_shim.ts) — TypeScript / Node.js zero-dependency shim (`node:net`), exposing the async POSIX Bash-named contract client and blocked process escape guard.
- [`rust/reassay_shim.rs`](rust/reassay_shim.rs) — Rust zero-crate `std`-only shim (`std::net::TcpStream`), compiling standalone on local Windows and Linux hosts.
- [`go/reassay_shim.go`](go/reassay_shim.go) — Go zero-dependency stdlib package (`reassayshim` using `net` + `encoding/json`).
- [`java/ReassayShim.java`](java/ReassayShim.java) — Java zero-dependency stdlib class (`reassay.shim.ReassayShim` using `java.net.Socket`).
