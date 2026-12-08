# Mutation survivors (provably equivalent)

When gremlins reports a surviving `CONDITIONALS_BOUNDARY` on a guard whose
branches are observably identical at the only inputs the domain can produce, the
survivor is recorded here rather than covered with a fake test.

## `internal/securepath` (elevated Q1 MUT, 2026-12-02)

| Site | Mutator | Why equivalent |
|---|---|---|
| `collision.go:80` `out[i].key < out[j].key` | CONDITIONALS_BOUNDARY | Sort order of collision groups is presentation-only; membership of each group is unchanged by `<` vs `<=` on distinct keys. |
| `collision.go:92` `n < out` | CONDITIONALS_BOUNDARY | Lexicographic min over a non-empty colliding name set; equal names cannot appear twice in one group, so `<` vs `<=` pick the same winner. |
| `component.go:106` `i >= 0` after `IndexAny` | CONDITIONALS_BOUNDARY | `strings.IndexAny` returns `-1` or a valid index; the flipped boundary still partitions “found” vs “not found” identically for those return values. |
| `component.go:129` `r <= asciiMaxASCII` | CONDITIONALS_BOUNDARY | `asciiMaxASCII` is the inclusive ASCII ceiling used by the reserved-name tables; the adjacent integer is not a Unicode scalar that appears in validated Windows names under this package’s alphabet. |
| `component.go:198` / `:213` | CONDITIONALS_BOUNDARY | Same inclusive ASCII / length boundary class as above on the non-ASCII / trailing-dot arms — domain inputs never land on the flipped edge. |

*(Regenerate only when a survivor is discharged by reasoning, not killed.)*
