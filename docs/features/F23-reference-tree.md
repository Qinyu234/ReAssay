# F23 Reference tree

| 依赖 | 相关 |
|---|---|
| F05、F01 | [`views.md`](../views.md) §2 |

## 能力 · Capability

Besides the file tree, the left side of Edit also has a **reference tree**: who references the
current file (reverse), and what it references (forward). The edges come from the file contents
themselves — markdown links, `[[wiki]]`, `@path` mentions, and `import` / `from … import` /
`require` / `use` in code. The index is a pure function: a set of `(path, bytes)` goes in, both
directions come out, nothing is written to disk, and the world is not changed.

It is a projection, not truth: delete the index and it can be recomputed at any time; things the
index cannot see (dynamically assembled paths) are simply not reported, and the page says so rather
than guessing one.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: write an md link to `b.md` inside `a.md` → the reverse list of `b.md` contains `a.md`, and the forward list of `a.md` contains `b.md`.
- **Positive ②**: `from src.app import greet` in `x.py` → recognises `src/app.py` (dots turned into a path).
- **Negative ③**: a link to a non-existent path → does not enter the reverse table (no node invented).
- **Negative ④**: a self-reference within the same file → does not list itself in its own reverse table.
- **Positive ⑤**: indexing twice yields byte-for-byte identical results (a pure function, independent of traversal order).

需求：[R23](../requirements/features.md)
