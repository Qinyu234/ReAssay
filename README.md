# ReAssay

Local-first agentic + workflow orchestration and evaluation.

## Stack

- **Core**: Rust
- **Human UI**: TypeScript
- **Workflow source**: restricted Python subset, compiled to immutable graph IR
- **Script source**: restricted Python subset, executed from validated AST/IR
- **Shims**: Rust, Python 3, Java, TypeScript, Go

Python is an authoring and scripting surface only. The Rust core owns filesystem, workspace, HLC, snapshots, authority, concurrency, workflow IR, and experiment records. TypeScript is UI-only.

## Docs

- [docs/README.md](docs/README.md) — object set, cross-cutting docs, and pages
- [docs/workflow.md](docs/workflow.md) — codeized, versioned workflows
- [docs/experiment.md](docs/experiment.md) — experiment instance, run, collection, and analysis
- [docs/reference/workflow_cases.md](docs/reference/workflow_cases.md) — LangGraph, n8n, and Temporal cases
