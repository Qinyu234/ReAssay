# Code Mode as a Compiler

[Back to Platform Architecture](../ARCHITECTURE.md) |
[Stable Contracts](../CONTRACTS.md)

Code Mode is a deterministic compiler from composite surface expressions to
pre-registered atomic `filesystem` instructions:

- **Composite-to-Atomic Compilation**: surface expressions are parsed, checked,
  and lowered into an ordered sequence of atomic stages.
- **Source-to-Atom Provenance Mapping**: compilation preserves stage source,
  operator, declared effects, principal, chain sequence, exit status, and skipped
  flag.
- **Immutable `user_id`**: every compiled stage and resulting chain record carries
  the principal bound at the execution boundary.

## Code Mode Surface Vocabulary

- Commands: `echo`, `cat`, `ls`, `grep`, `head`, `tail`, `wc`, `find`, `diff`,
  `pwd`, `touch`, `rm`, `rmdir`, `mkdir`, `cp`, `mv`, `sed`, `cd`.
- Pipeline stages: `cat`, `grep`, `sort`, `uniq`, `cut`, `head`, `tail`, `wc`.
- Operators: `;`, `&&`, `||`, `!`, `(`, `)`, `{`, `}`, `|`.

The compiler runs inside the project runtime and emits the
[pre-registered reversible operations](REVERSIBLE_FILESYSTEM.md). Evidence is
correlated with the [append-only Session](SESSION.md) and
[observability pipeline](../OBSERVABILITY_AND_EVALUATION.md).

## Current Checkout

`codemode.Compile` parses source, binds the principal, computes a digest, and
verifies a fresh parse before execution. `filesystem.Manager` enforces mount-owner
equality, serializes write-bearing programs, skips blocked groups, and rolls back
failed appends.

Exact per-atom `FsAtoms` references and Configuration capability preflight are not
yet emitted. Provenance currently carries one chain sequence per surface stage
plus declared effects, not the complete executed atom list.
