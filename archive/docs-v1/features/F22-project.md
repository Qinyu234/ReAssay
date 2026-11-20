# F22 Project

| 依赖 | 相关 |
|---|---|
| F21、F01 | [`views.md`](../views.md) |

## 能力 · Capability

A project = workspace root + name + owner. At creation two things happen together: a protected
`project.json` is written into the workspace (name, owner, creation time), and a `decision project/1`
is recorded on the chain. So "what project this directory is, and who created it" can be both read
from the world and recomputed from the chain.

When opening a directory, if `project.json` is there it is a project; if not, it is not (no guessing
from an external list).

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: create → `project.json` exists, its content holds the name and the owner, and the chain has `project/1`.
- **Negative ②**: create a project with the same name twice under the same root → refused, no second record written.
- **Negative ③**: a blank name → refused.
- **Positive ④**: delete `project.json` and open again → reports "not a project", rather than inventing one from a cache.

需求：[R22](../requirements/features.md)
