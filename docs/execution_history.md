# execution_history — Working Draft

`execution_history` stores compiled instruction effects and supports reconstructing a readable `workspace` snapshot at a selected point. It is the instruction-level history, not model message history or general telemetry.

## Records and order

Each committed reversible mutation has explicit `forward` and `backward` records. A backward record is constructed with the prior state needed for reconstruction; it is not guessed from the current filesystem. Irreversible actions have no fabricated inverse.

One central HLC orders actual committed events. SQL stores the sequence relationships that link source spans, compiled instructions, and commits; SQL timestamps do not establish a second time order. Actual execution order stays intact. Any future logical-history adjustment is a separate, explicit view and cannot rewrite actual records.

## Snapshot reconstruction

A snapshot identifies its workspace roots and instruction boundary. Checkpoints can shorten reconstruction; forward and backward records rebuild later or earlier states. If required history is unavailable, return that condition rather than guessing.

`filesystem` owns syntax and compilation. `trace` links calls and events to these records. `context` owns model inputs and outputs.

## Unresolved

Checkpoint frequency, retention, payload storage, handling of external host edits, SQL mapping, and the representation of any history-adjusted view.
