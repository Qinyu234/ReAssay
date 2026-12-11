# Teeth demonstrations per suite

Each workspace test suite gets one deliberate source mutation that must make it
fail, the observed failure, a restore, and a restored pass. A suite without a
recorded demonstration is not done.

Status: suite enumeration complete; demonstrations pending.

## Suite enumeration

Source of truth: 14 workspace members in `Cargo.toml`, the only integration test
target `crates/reassayd/tests/process.rs`, and the per-file test inventory in
`docs/engineering/test_size_report.md`. `test-support` is a path dependency, not
a workspace member, so it has no suite of its own.

| Suite | Proving command | Teeth demonstration |
|---|---|---|
| `reassay-authority` lib | `cargo test -p reassay-authority --lib` | pending |
| `reassay-context` lib | `cargo test -p reassay-context --lib` | pending |
| `reassay-experiment` lib | `cargo test -p reassay-experiment --lib` | pending |
| `reassay-fsatoms` lib | `cargo test -p reassay-fsatoms --lib` | pending |
| `reassay-hlc` lib | `cargo test -p reassay-hlc --lib` | pending |
| `reassay-path` lib | `cargo test -p reassay-path --lib` | pending |
| `reassay-provider` lib | `cargo test -p reassay-provider --lib` | pending |
| `reassay-pyflow` lib | `cargo test -p reassay-pyflow --lib` | pending |
| `reassayd` bin | `cargo test -p reassayd --bin reassayd` | pending |
| `reassayd` process integration | `cargo test -p reassayd --test process` | pending |
| `reassay-rpc` lib | `cargo test -p reassay-rpc --lib` | pending |
| `reassay-store` lib | `cargo test -p reassay-store --lib` | pending |
| `reassay-trace` lib | `cargo test -p reassay-trace --lib` | pending |
| `reassay-workflow` lib | `cargo test -p reassay-workflow --lib` | pending |
| `reassay-workspace` lib | `cargo test -p reassay-workspace --lib` | pending |

## Record template

```text
suite:
mutation:
file:line:
command:
observed_failure:
restore:
restored_command:
restored_result: pass
```

## Records

None yet. No suite is claimed as having teeth until its record is present.
