# ReAssay Optional Loopback RPC Shims (`reassay_shim`)

> **Role Note**: Phase 1 does **not** use AST rewriting as a security sandbox. The files below are optional, zero-dependency loopback JSON-RPC helper clients for scripts invoking the ReAssay Gateway under a turn-scoped `principal_token`. *(Prototype notice: `rust` and `java` clients currently contain simplified string-scan response parsing that must be replaced with a proper JSON parser before production use.)*

- [`python/reassay_shim.py`](python/reassay_shim.py) — Python 3 stdlib RPC helper (`socket` + `json`).
- [`ts/reassay_shim.ts`](ts/reassay_shim.ts) — TypeScript / Node.js stdlib RPC helper (`node:net`).
- [`rust/reassay_shim.rs`](rust/reassay_shim.rs) — Rust `std`-only RPC helper (`std::net::TcpStream`).
- [`go/reassay_shim.go`](go/reassay_shim.go) — Go stdlib RPC helper (`net` + `encoding/json`).
- [`java/ReassayShim.java`](java/ReassayShim.java) — Java stdlib RPC helper (`java.net.Socket`).
