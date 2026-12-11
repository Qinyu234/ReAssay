# Teeth demonstrations per suite

Each workspace test suite gets one deliberate source mutation that must make it
fail, the observed failure, a restore, and a restored pass. A suite without a
recorded demonstration is not done.

Status: suite enumeration complete; one demonstration recorded (reassay-fsatoms).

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
| `reassay-fsatoms` lib | `cargo test -p reassay-fsatoms --lib` | documented below |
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

### reassay-fsatoms lib

```text
suite: reassay-fsatoms lib
mutation: in `glob_match`, `name_idx = star + 1` replaced by `name_idx = star * 1`
file:line: crates/fsatoms/src/atoms.rs (backtracking fallback in glob_match)
command: cargo test -p reassay-fsatoms glob_match
observed_failure: exit 101; panicked at atoms.rs: `glob_match must make progress`;
  2 failed: glob_match_matches_a_naive_reference_on_short_inputs,
  glob_match_terminates_on_backtracking_inputs
restore: reverted the line to `name_idx = star + 1`
restored_command: cargo test -p reassay-fsatoms glob_match
restored_result: pass (3 passed; 0 failed)
```

No other suite is claimed as having teeth until its record is present.
