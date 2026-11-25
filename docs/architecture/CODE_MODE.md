# Code Mode as a Compiler

[Back to Platform Architecture](../ARCHITECTURE.md) | [Stable Contracts](../CONTRACTS.md)

Code Mode acts as a deterministic compiler from composite surface expressions (such as pipelines `A | B`, compound scripts, or structured tool invocations) down to the pre-registered atomic `filesystem` instructions:

- **Composite-to-Atomic Compilation**: Surface expressions are parsed, statically checked against capability boundaries, and lowered into an ordered sequence of atomic instructions.
- **Source-to-Atom Provenance Mapping**: Compilation preserves an explicit Source-to-Atom provenance mapping table linking each surface stage or sub-expression (`Stage`, call ID, group ID) to its resulting chain sequence numbers (`Seq`), exit statuses, and touched paths.
- **Immutable `user_id`**: Every compiled operation and resulting chain record carries an immutable principal identity (`user_id` / actor) established at the authentication boundary, ensuring that neither surface scripts nor delegated skills can forge or strip attribution.

## Code Mode Surface Vocabulary

The compiler accepts a closed surface vocabulary and lowers every construct into the pre-registered atomic instructions.

- Commands: `echo`, `cat`, `ls`, `grep`, `head`, `tail`, `wc`, `find`, `diff`, `pwd`, `touch`, `rm`, `rmdir`, `mkdir`, `cp`, `mv`, `sed`, `cd`.
- Pipeline stages: `cat`, `grep`, `sort`, `uniq`, `cut`, `head`, `tail`, `wc`.
- Operators: `;`, `&&`, `||`, `!`, `(`, `)`, `{`, `}`, and `|`.

The compiler runs in [`projectserver`](../ARCHITECTURE.md#two-process-separation) and emits the [pre-registered reversible `filesystem` operations](REVERSIBLE_FILESYSTEM.md). Their evidence is correlated with the [append-only Session](SESSION.md) and [observability pipeline](../OBSERVABILITY_AND_EVALUATION.md).
