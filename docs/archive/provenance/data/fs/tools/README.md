# data/fs/tools — MCP tool descriptions (inside the FS tree)

- `base/`: preset tools (committed)
- `append/`: local/experimental additions or same-name overrides (some files may be gitignored)

Load order: `base` → `append` (the later one overrides on the same name). After substitution, `x-reassay.bash` goes through the FS graph SM or the `sql` sub-grammar.

```bash
cargo run -p reassay-model -- tools-list
cargo run -p reassay-model -- tools-call <root> fs_write '{"path":"a.txt","content":"hi"}'
```
