# filesystem — Working Draft

`filesystem` is the file and directory capability. It accepts a small Linux Bash-like instruction language and compiles it into a minimal instruction set. Syntax and instruction semantics must be designed together.

## Candidate boundary

Allow simple commands, quoted arguments, bounded path globs, sequence and status operators (`;`, `&&`, `||`), pipelines, and file redirection. Only explicitly supported commands and options are accepted. General shell scripting and arbitrary host command execution are not implied.

Candidate instructions:

`read`, `list`, `write`, `edit`, `remove`, `move`, `make_dir`.

These are candidates, not a frozen API. Common commands such as `cat`, `rg`, `cp`, `mv`, and `rm` should compile to these instructions where composition remains reliable and history does not grow excessively. `rm` removes the visible filesystem binding; it does not immediately destroy data needed for reconstruction.

## Compilation and reconstruction

Compilation binds source syntax to instruction effects and dependencies. The compiler must reject unsupported syntax before executing it and expose derived paths, writes, and failures to authorization and concurrency checks.

Each committed reversible mutation has explicit `forward` and `backward` records. Together with checkpoints, they reconstruct the filesystem at an instruction boundary. This is snapshot reconstruction, not a user-facing undo stack. `execution_history` owns the records; `workspace` defines their roots.

## Unresolved

Exact commands/options, edit semantics, subtree representation, external command boundary, partial failure, and checkpoint policy. The broad Bash and vendor-tool inventory is in [`refernece/capability_inventory.md`](refernece/capability_inventory.md); captured manuals are indexed in [`refernece/README.md`](refernece/README.md).
