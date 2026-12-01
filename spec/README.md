# Formal Specification Notes

The TLA+ files in this directory are exploratory models of earlier design proposals. They are not the current ReAssay specification, and their presence does not establish that a property has been model-checked or proved.

The current concept boundaries are in [`../docs/README.md`](../docs/README.md). In particular, use `context` for model message history and `execution_history` for instruction-level workspace reconstruction. Terms such as `Tape`, `Session`, and `Backtracking` in these earlier proposals are historical vocabulary.

TLC may help examine a precisely stated invariant, but formal checking is an investigation tool; it does not replace empirical agent and concurrency evaluation.
