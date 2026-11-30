# ReAssay Optional Loopback RPC Shims (`reassay_shim`) — Legacy Phase-0 Stubs

> **CRITICAL HANDOFF WARNING (Do Not Treat as Canonical Specification)**
> - These files are **early Phase-0 prototype stubs** predating the `File` vs. `Workspace` (`Filesystem`) ISA split and the removal of `sed` from the storage kernel.
> - **Do NOT copy `sed(...)` or the simplified string-scan JSON parsers in Rust/Java into Phase-1 production code.**
> - The sole source of truth for Gateway RPC envelopes, `File` ISA, `Workspace` `Filesystem` ISA, and `Preset`-level edit adapters is [`../docs/schema_and_contracts.md`](../docs/schema_and_contracts.md), [`../docs/file.md`](../docs/file.md), and [`../docs/tape.md`](../docs/tape.md).
> - Phase 1 does **not** use multi-language AST rewriting as a security sandbox.

- [`python/reassay_shim.py`](python/reassay_shim.py) — Python 3 stdlib RPC stub (`socket` + `json`).
- [`ts/reassay_shim.ts`](ts/reassay_shim.ts) — TypeScript / Node.js stdlib RPC stub (`node:net`).
- [`rust/reassay_shim.rs`](rust/reassay_shim.rs) — Rust `std`-only RPC stub (`std::net::TcpStream`).
- [`go/reassay_shim.go`](go/reassay_shim.go) — Go stdlib RPC stub (`net` + `encoding/json`).
- [`java/ReassayShim.java`](java/ReassayShim.java) — Java stdlib RPC stub (`java.net.Socket`).
