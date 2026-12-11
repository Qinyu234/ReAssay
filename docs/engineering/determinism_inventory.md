# Determinism and round-trip test inventory

Every test whose name or body claims stable output, repeated output,
content-addressed identity, a hash, or a round trip is listed here. The required
convention is:

1. A determinism claim runs the complete operation **twice** (or more) under
   identical inputs.
2. The comparison is over the **full output** (debug bytes, serialized bytes, an
   entire struct, or the whole result), not a single field, `is_ok`, or a
   truncated prefix.
3. A round-trip claim compares the **entire** value that comes back, not one
   selected field.

`node tools/scan.mjs --only determinism` reports determinism-claim tests that
have only one run. Fuzz targets are listed separately because the fuzz gate, not
the unit-test scanner, runs them.

| Test | Claim | Two full runs? | Compared output |
|---|---|---|---|
| `crates/store/src/tests.rs::store_debug_is_stable` | stable debug | yes | full debug bytes, pinned |
| `crates/trace/src/lib.rs::empty_dir_has_a_stable_hash` | stable projection | yes | full `Projection` debug bytes |
| `crates/trace/src/lib.rs::same_bytes_produce_the_same_tree_id` | same bytes → same tree | yes | full `Projection` debug bytes |
| `crates/trace/src/lib.rs::tree_id_is_order_independent` | order-independent id | two orderings | canonical sorted JSON for both orderings, and each `tree_id` tied to `sha256` of that JSON |
| `crates/pyflow/src/lib.rs::same_source_compiles_to_the_same_hash` | deterministic compile | 100 runs | full `Ir` + hash |
| `crates/workflow/src/lib.rs::define_is_content_addressed` | content address | yes | full `Spec` debug + `workflow_id` |
| `crates/store/src/tests.rs::traces_round_trip_in_order` | round trip | n/a | full `TraceRow` list |
| `crates/store/src/tests.rs::workspace_and_mounts_round_trip` | round trip | n/a | full `MountRow` |
| `crates/store/src/tests.rs::mount_snapshot_round_trips_bytes` | byte round trip | n/a | full `MountRow` |
| `crates/store/src/tests.rs::trace_id_round_trips_bytes` | byte round trip | n/a | full `TraceRow` |
| `crates/store/src/tests.rs::repeated_content_rows_are_stored_once` | idempotent store | yes (insert twice) | full `(tree_id, entries_json)` and `(blob_id, raw_size, stored_size)` rows |
| `crates/fsatoms/src/tests/write.rs::mkdir_and_rmdir_round_trip` | filesystem round trip | yes (create/remove) | full filesystem state |
| `crates/fsatoms/src/tests/write.rs::compensation_restores_the_tree_hash` | restore hash | yes (before/after) | full tree snapshot (path, bytes, exec) + tree hash |
| `crates/fsatoms/src/tests/atoms.rs::hash_matches_known_digest` | known hash | n/a | pinned digest |
| `crates/rpc/src/tests/write.rs::grant_and_release_round_trip` | grant round trip | n/a | grant state across both calls |
| `crates/provider/src/lib.rs::chat_round_trips_against_a_stub` | decode round trip | n/a | full `ChatReply` |
| `crates/path/src/lib.rs::parent_and_file_name_agree` | path round trip | n/a | parent + file name |
| `crates/path/src/lib.rs::fuzz_parse_never_panics_and_never_escapes` | parse invariants | per input | containment invariants |
| `fuzz/fuzz_targets/pyflow_compile.rs` | deterministic compile | yes | full `Result<Ir, PyflowError>` + hash |
| `fuzz/fuzz_targets/endpoint_parse.rs` | parse invariants | per input | accepted-URL invariants |
| `fuzz/fuzz_targets/path_containment.rs` | parse invariants | per input | containment invariants |

## Exclusions

- `oversized_files_are_counted_without_reading_or_hashing` mentions hashing only
  to assert it does **not** happen; it is not a determinism claim.
- `hash_is_nonzero_and_distinct_per_source` claims uniqueness, not repeatability;
  the repeatability claim lives in `same_source_compiles_to_the_same_hash`.
- `same_expected_reclaim_is_allowed` is an authority policy test; the `same_`
  prefix does not claim deterministic output.
- `trace_read_pages_forward_without_repeating_a_row` claims keyset pagination
  (no duplicate row across pages), not deterministic output.
- Helper functions (`tree_hash`, `hash_entry`, `hash`) are not tests.
