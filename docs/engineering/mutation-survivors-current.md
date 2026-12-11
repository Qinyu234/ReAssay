# Mutation survivors (current)

Status: incomplete. The source changed after these runs, so a final full run is
required before any gate can be called passing.

## reassay-fsatoms (WSL, full run before the glob bound fix)

Observed: **198 mutants** enumerated.

- Missed: `crates/fsatoms/src/atoms.rs:40:5: replace is_exec -> bool with true`
- Timeout: `crates/fsatoms/src/atoms.rs:268:29: replace + with * in glob_match`

Classification:

- `is_exec` non-Unix branch: equivalent on Unix because the `#[cfg(not(unix))]`
  function is not compiled there. On Windows the branch is active and
  `non_unix_stat_reports_exec_false` asserts `false`. No test was weakened.
- `glob_match` timeout: non-termination under the mutation. Fixed by a progress
  bound inside `glob_match` (`debug_assert!(steps <= step_limit)`) plus a bounded
  watchdog test. Targeted mutation re-run of the affected loop sites:
  **10 mutants tested, 10 caught, 0 missed, 0 timeout**.

## reassay-store and reassay-trace

Not re-run after the added determinism tests. Pending.

## Full workspace

Not run to completion. Pending.
