# Reproducible counterexamples

Each recorded case includes time, event sequence, violated obligation id, boundary, reproducing command, and observed output. Cases are appended only after observing the failure; they are not hypothetical test examples.

## CE-2026-12-10-001 `component_missing` match guard

- **time:** 2026-12-10T14:31:21+08:00
- **obligation_id:** `fsatoms.guard_components.component_missing.match_routes_non_not_found_errors`
- **boundary:** `crates/fsatoms/src/write.rs::guard_components`, `Err(error) if component_missing(&error)` match arm
- **violated obligation:** `Err` values whose kind is not `std::io::ErrorKind::NotFound` must return `FsError::Io`, not break scanning as absence.
- **minimization_or_reduction:** Reduced to the single mutant `replace match guard component_missing(&error) with true` and the minimal fixture `file` (regular file) plus `file/child`; no other atom or error path is involved.
- **event_sequence:**
  1. Run scoped Cargo Mutants on `crates/fsatoms/src/write.rs`.
  2. Mutation `replace match guard component_missing(&error) with true`.
  3. Observe `MISSED`.
  4. Add `non_not_found_component_errors_are_not_treated_as_absence`, constructing real `NotADirectory`, calling `guard_components`, and checking `FsError::Io.source.kind() == NotADirectory`.
  5. Re-run scoped mutation including `guard_components`, `component_missing`, `reject_base_symlink`.
  6. Observe `14 tested; 14 caught`.
- **reproducing_command_original_detection:**
  ```powershell
  cargo mutants -p reassay-fsatoms -f crates/fsatoms/src/write.rs -F "component_missing"
  ```
- **reproducing_command_after_test:**
  ```powershell
  cargo mutants -p reassay-fsatoms -f crates/fsatoms/src/write.rs -F "guard_components|component_missing|reject_base_symlink"
  ```
- **observed_output_original:**
  ```text
  MISSED replace match guard component_missing(&error) with true in guard_components
  1 missed; 13 caught
  ```
- **observed_output_after:**
  ```text
  14 mutants tested: 14 caught
  ```
- **counterexample_source:** real error path with existing regular file + `file/child`; no synthetic result fabrication.
- **status:** closed for this mutant; full workspace mutation remains non-passing for other recorded survivors.

## CE-2026-12-10-002 full-workspace mutation survivors

- **time:** 2026-12-10 (date recorded with the saved output; exact clock time was not retained)
- **obligation_id:** `workspace.mutation.every_missed_mutant_must_have_a_failing_test`
- **boundary:** whole workspace, `cargo mutants --workspace`; survivors concentrated in `crates/fsatoms/src/{atoms,write,diff}.rs` (for example `is_exec`, `guard_components`, `glob_match`, `diff_text`).
- **violated obligation:** a mutation that changes observable behaviour must be caught by at least one test; each `MISSED` line below violates it.
- **event_sequence:**
  1. Run `cargo mutants --workspace` on the tree at the 2026-12-10 snapshot.
  2. Save the complete output as `docs/engineering/mutation-survivors-snapshot.md`.
  3. Aggregate: `760 tested; 568 caught; 78 missed; 13 timeouts; 101 unviable`.
  4. Record each surviving mutant with file, line, and mutation operator in the snapshot.
  5. Close individual cases only after a real test is added and the scoped re-run catches the mutant (see CE-2026-12-10-001).
- **reproducing_command:**
  ```powershell
  cargo mutants --workspace
  ```
- **observed_output:**
  ```text
  760 mutants tested: 568 caught, 78 missed, 13 timeouts, 101 unviable
  MISSED crates/fsatoms/src/atoms.rs:39:5: replace is_exec -> bool with true in is_exec
  MISSED crates/fsatoms/src/write.rs:16:5: replace guard_components -> Result<(), FsError> with Ok(()) in guard_components
  TIMEOUT crates/fsatoms/src/atoms.rs:285:29: replace + with * in glob_match
  ```
- **minimization_or_reduction:** Aggregate run reduced per package and per mutant; the full list is preserved verbatim, and individual closed cases are reproduced with a scoped `-f`/`-F` command.
- **counterexample_source:** saved `cargo mutants --workspace` output, not reconstructed from memory.
- **status:** open; current reconciliation and a fresh full run are tracked separately.
