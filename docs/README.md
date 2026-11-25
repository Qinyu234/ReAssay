# ReAssay: Project Description

## Starting Point

Many well-designed products are closed source. Among open-source options, DeepSeek Harness has felt like a painful experience to use, while Pi feels too minimal. I find OpenCode and T3 Code well-tested and usable as products, but I do not yet know how useful they are in practice. I think the Lang projects may be suitable, but I do not yet know what implementation pitfalls they have.

I want to explore an architecture below the coding harness. I want stability comparable to an operating system, but I am not building an operating system.

## Engineering Abstractions

My engineering abstractions are **File (system)**, **Session**, and **Configuration**. This starting point comes from observing abstractions that already exist and are stable:

- A file system is the basic abstraction for files.
- A session is the basic abstraction for a model conversation.
- A configuration is the basic abstraction for changing and selecting extensions. Without it, how would we define checkpoints for those choices?

## User Abstractions

- A **Workspace** is commonly a file system. Sometimes, however, we work through an application such as a browser or Blender. These applications ultimately use files, but treating files as the interface is not always the best way to work.
- A **Project** is how we arrange workspaces. This matters especially when a workspace must be remote or when software needs to be reused. It makes little sense to prevent people from reusing a workspace or an application.
- **Experiments** are controversial, but I believe they are the best way to adapt to the continuing evolution of agents.

A Workspace does not have to belong to a Project. A Project commonly has a Workspace, but does not have to have an Experiment. An Experiment commonly belongs to a Project.

## Preferences

- Low memory use.
- Stable interfaces and room for optimization.
- Support for multiple users, devices, agents, and projects.
- Extensibility while keeping existing promises.
- A limited set of clear configuration traits that models can understand and use reliably.
- Observability and experiments based on industry practice. My Langfuse-like requirements are mainly about following industry practice; experiments are part of that goal.
- For frontend design, select an existing product and reuse its design. If there is a suitable professional design, use it directly.

## Technology Choice: Open

I do not know Go well yet. Garbage collection is acceptable to me; I do not reject Go for having a garbage collector. I want to understand the language and its trade-offs before deciding whether it is a good fit.

Garbage collection and memory safety are different properties. Go's garbage collector manages memory lifetime for ordinary Go values. The `unsafe` package and CGO allow lower-level operations and need separate care. I do not need to avoid Go solely because those escape hatches exist, but their use should be understood and limited where practical.

Memory use is also a separate question. Compare candidates on a representative workload for idle and peak memory, startup time, concurrency, integration with existing agents and libraries, deployment and updates, and the effort required to keep interfaces stable.

References: [Go specification: `unsafe`](https://go.dev/ref/spec#Package_unsafe), [Go `cgo` documentation](https://go.dev/cmd/cgo/).
