# F30 A re-written path comes back

| 依赖 | 相关 |
|---|---|
| F02 | [`03-fs-command-map.md`](../detail/03-fs-command-map.md) |

## 能力 · Capability

Deletion does not erase bytes: `rm` moves the file into the hidden set, so the
world holds only `(path, bytes)` that are visible and the inverse can move the
bytes back. That mechanism has one edge that is easy to miss — **the path is the
identity, not the bytes**. Write `a.txt`, revert the write, write `a.txt` again,
and the world has one visible `a.txt` holding the new bytes; the bytes parked in
the hidden set belong to the file that is gone.

If the marker left by the revert survives the new write, the two views of the
world disagree in the worst possible way: the projection folds the chain and
lists `a.txt`, the disk holds it, `read` says `path is not visible`, and
`verify` reports `matched=false` — all without an error, because no layer is
wrong on its own. So the rule is stated where the write happens: **a write
clears the marker first**, and the write is the moment the new file starts
existing.

The cost is explicit, not hidden: once the marker is gone, `fs.rm_undo` on that
path reports `no hidden marker for restore` instead of silently restoring bytes
that no longer belong to anything. Reverting a delete and re-creating the path
are two different histories; the chain keeps both, and the second one wins.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: `write a.txt` → `undo` → `write a.txt` leaves `a.txt` visible
  to `read` and to `list`, with the second write's bytes.
- **Positive ②**: the same sequence leaves `verify` reporting `matched=true` —
  the chain and the world agree.
- **Negative ③**: skip the marker removal in `write_bytes` → ① and ② both go red.
- **Negative ④**: with the marker removed, `undo` of the *first* delete reports
  `no hidden marker for restore` instead of quietly restoring the old bytes.

需求：[R30](../requirements/features.md)
