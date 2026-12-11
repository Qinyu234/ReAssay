# Teeth demonstrations per suite

Each workspace test suite gets one deliberate source mutation that must make it
fail, the observed failure, a restore, and a restored pass. A suite without a
recorded demonstration is not done.

Status: 15 of 15 suites recorded; awaiting independent review.

## Suite enumeration

Source of truth: 14 workspace members in `Cargo.toml`, the only integration test
target `crates/reassayd/tests/process.rs`, and the per-file test inventory in
`docs/engineering/test_size_report.md`. `test-support` is a path dependency, not
a workspace member, so it has no suite of its own.

| Suite | Proving command | Teeth demonstration |
|---|---|---|
| `reassay-authority` lib | `cargo test -p reassay-authority --lib` | documented below |
| `reassay-context` lib | `cargo test -p reassay-context --lib` | documented below |
| `reassay-experiment` lib | `cargo test -p reassay-experiment --lib` | documented below |
| `reassay-fsatoms` lib | `cargo test -p reassay-fsatoms --lib` | documented below |
| `reassay-hlc` lib | `cargo test -p reassay-hlc --lib` | documented below |
| `reassay-path` lib | `cargo test -p reassay-path --lib` | documented below |
| `reassay-provider` lib | `cargo test -p reassay-provider --lib` | documented below |
| `reassay-pyflow` lib | `cargo test -p reassay-pyflow --lib` | documented below |
| `reassayd` bin | `cargo test -p reassayd --bin reassayd` | documented below |
| `reassayd` process integration | `cargo test -p reassayd --test process` | documented below |
| `reassay-rpc` lib | `cargo test -p reassay-rpc --lib` | documented below |
| `reassay-store` lib | `cargo test -p reassay-store --lib` | documented below |
| `reassay-trace` lib | `cargo test -p reassay-trace --lib` | documented below |
| `reassay-workflow` lib | `cargo test -p reassay-workflow --lib` | documented below |
| `reassay-workspace` lib | `cargo test -p reassay-workspace --lib` | documented below |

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

### reassay-path lib

```text
suite: reassay-path lib
mutation: in `validate_segment`, `if segment == ".."` replaced by `if segment == "."`
file:line: crates/path/src/lib.rs (parent-segment validation)
command: cargo test -p reassay-path --lib
observed_failure: exit 101; 11 passed, 2 failed; rejects_every_error_class:
  case "a/../b" left TrailingDot, right ParentSegment; join_stays_contained also failed
restore: git checkout -- crates/path/src/lib.rs
restored_command: cargo test -p reassay-path --lib
restored_result: pass (13 passed; 0 failed)
```

### reassay-hlc lib

```text
suite: reassay-hlc lib
mutation: in `Hlc::tick`, `now_ms > self.wall_ms` replaced by `now_ms >= self.wall_ms`
file:line: crates/hlc/src/lib.rs (tick clock branch)
command: cargo test -p reassay-hlc --lib
observed_failure: exit 101; 5 passed, 2 failed;
  tick_is_strictly_increasing_with_a_frozen_clock and tick_survives_a_backwards_clock
restore: git checkout -- crates/hlc/src/lib.rs
restored_command: cargo test -p reassay-hlc --lib
restored_result: pass (7 passed; 0 failed)
```

### reassay-authority lib

```text
suite: reassay-authority lib
mutation: in the child-grant check, `!scope.is_within(parent)` replaced by `scope.is_within(parent)`
file:line: crates/authority/src/lib.rs (parent containment)
command: cargo test -p reassay-authority --lib
observed_failure: exit 101; 9 passed, 1 failed; child_grant_must_fit_the_parent
restore: git checkout -- crates/authority/src/lib.rs
restored_command: cargo test -p reassay-authority --lib
restored_result: pass (10 passed; 0 failed)
```

### reassay-context lib

```text
suite: reassay-context lib
mutation: in `Context::append`, `expected_seq != next` replaced by `expected_seq == next`
file:line: crates/context/src/lib.rs (sequence check)
command: cargo test -p reassay-context --lib
observed_failure: exit 101; 1 passed, 6 failed (including sequence_mismatch_fails_closed_without_adding,
  append_records_in_sequence_order, read_respects_range_and_limit)
restore: git checkout -- crates/context/src/lib.rs
restored_command: cargo test -p reassay-context --lib
restored_result: pass (7 passed; 0 failed)
```

### reassay-experiment lib

```text
suite: reassay-experiment lib
mutation: duplicate-cell check `cell.cell_id == cell_id` replaced by `!=`
file:line: crates/experiment/src/lib.rs (cell append validation)
command: cargo test -p reassay-experiment --lib
observed_failure: exit 101; 6 passed, 3 failed;
  compare_counts_ok_failed_and_pending, failed_cells_are_retained_and_flagged,
  read_filters_by_assignment
restore: git checkout -- crates/experiment/src/lib.rs
restored_command: cargo test -p reassay-experiment --lib
restored_result: pass (9 passed; 0 failed)
```

### reassay-provider lib

```text
suite: reassay-provider lib
mutation: in endpoint parsing, `host.is_empty()` replaced by `!host.is_empty()`
file:line: crates/provider/src/endpoint.rs (host validation)
command: cargo test -p reassay-provider --lib
observed_failure: exit 101; 4 passed, 10 failed (endpoint_parses_host_and_port,
  endpoint_rejects_https_and_garbage, chat_round_trips_against_a_stub,
  defaults_are_fixed, empty_reply_body_is_malformed, non_200_is_a_status_error, ...)
restore: git checkout -- crates/provider/src/endpoint.rs
restored_command: cargo test -p reassay-provider --lib
restored_result: pass (14 passed; 0 failed)
```

### reassay-pyflow lib

```text
suite: reassay-pyflow lib
mutation: loop-budget check `node.kind == NodeKind::Loop` replaced by `!=`
file:line: crates/pyflow/src/lib.rs (loop budget validation)
command: cargo test -p reassay-pyflow --lib
observed_failure: exit 101; 8 passed, 3 failed; connected_graph_has_chained_edges,
  hash_is_nonzero_and_distinct_per_source, same_source_compiles_to_the_same_hash
restore: git checkout -- crates/pyflow/src/lib.rs
restored_command: cargo test -p reassay-pyflow --lib
restored_result: pass (11 passed; 0 failed)
```

### reassay-workflow lib

```text
suite: reassay-workflow lib
mutation: seal check `self.cancelled || self.archived` replaced by `&&`
file:line: crates/workflow/src/lib.rs (append seal)
command: cargo test -p reassay-workflow --lib
observed_failure: exit 101; 8 passed, 2 failed;
  cancel_stops_new_steps, sealed_run_rejects_new_events
restore: git checkout -- crates/workflow/src/lib.rs
restored_command: cargo test -p reassay-workflow --lib
restored_result: pass (10 passed; 0 failed)
```

### reassay-workspace lib

```text
suite: reassay-workspace lib
mutation: unmount result `self.mounts.len() != before` replaced by `==`
file:line: crates/workspace/src/lib.rs (unmount return)
command: cargo test -p reassay-workspace --lib
observed_failure: exit 101; 11 passed, 1 failed; remove_reports_whether_it_removed
restore: git checkout -- crates/workspace/src/lib.rs
restored_command: cargo test -p reassay-workspace --lib
restored_result: pass (12 passed; 0 failed)
```

### reassay-store lib

```text
suite: reassay-store lib
mutation: insert_blob `VALUES (?1, ?2, ?2)` replaced by `VALUES (?1, ?2, ?1)`
file:line: crates/store/src/snapshots.rs (stored_size column)
command: cargo test -p reassay-store --lib
observed_failure: exit 101; 18 passed, 1 failed; repeated_content_rows_are_stored_once
restore: git checkout -- crates/store/src/snapshots.rs
restored_command: cargo test -p reassay-store --lib
restored_result: pass (19 passed; 0 failed)
```

### reassay-trace lib

```text
suite: reassay-trace lib
mutation: sort key `entry.kind == "dir"` replaced by `!=`
file:line: crates/trace/src/lib.rs (sort_key)
command: cargo test -p reassay-trace --lib
observed_failure: exit 101; 13 passed, 1 failed; directory_sorts_as_if_it_had_a_trailing_slash
restore: git checkout -- crates/trace/src/lib.rs
restored_command: cargo test -p reassay-trace --lib
restored_result: pass (14 passed; 0 failed)
```

### reassay-rpc lib

```text
suite: reassay-rpc lib
mutation: `param_relpath` root shortcut `raw.is_empty()` replaced by `!raw.is_empty()`
file:line: crates/rpc/src/params.rs (root path shortcut)
command: cargo test -p reassay-rpc --lib
observed_failure: exit 101; 37 passed, 15 failed (write suite: every_write_atom_is_denied_for_a_model_principal,
  extra_atoms_apply_over_a_mounted_root, grant_and_release_round_trip, model_write_is_denied_before_touching_the_mount,
  takeover_write_revokes_the_prior_holder, write_atoms_apply_over_a_mounted_root, ...)
restore: git checkout -- crates/rpc/src/params.rs
restored_command: cargo test -p reassay-rpc --lib
restored_result: pass (52 passed; 0 failed)
```

### reassayd bin

```text
suite: reassayd bin
mutation: token check `if token.is_empty()` replaced by `if !token.is_empty()`
file:line: crates/reassayd/src/main.rs (parse_options_from)
command: cargo test -p reassayd --bin reassayd
observed_failure: exit 101; 4 passed, 2 failed; accepts_root_port_and_token, token_is_required
restore: git checkout -- crates/reassayd/src/main.rs
restored_command: cargo test -p reassayd --bin reassayd
restored_result: pass (6 passed; 0 failed)
```

### reassayd process integration

```text
suite: reassayd process integration
mutation: startup banner prints `options.port` instead of `listener.local_addr()?`
file:line: crates/reassayd/src/main.rs (serve startup)
command: cargo test -p reassayd --test process
observed_failure: exit 101; 2 passed, 3 failed;
  a_real_process_serves_an_instruction_and_refuses_a_stranger,
  defaults_to_current_directory_with_the_env_token,
  the_token_may_come_from_the_environment;
  banner assertion: got "reassayd listening on http://0"
restore: git checkout -- crates/reassayd/src/main.rs
restored_command: cargo test -p reassayd --test process
restored_result: pass (5 passed; 0 failed)
```

No other suite is claimed as having teeth until its record is present.
