# ADR-0020 Context in the FS: message blocks and completion double-sync

Status: accepted

## Context

G2/G3, Non-goal 5; 0018/0019. Context lives in the FS; blocks are exchangeable; at completion, instruction execution and block writing are double-synced. The session log is optionally append-only; the global reconstruction backbone is still the Monitor stream (0025).

## Decision

1. Context = subtree message blocks (through the Engine); no bypass DB.  
2. Blocks: explicit roles (user/assistant/system/tool); the minimal exchange unit.  
3. **Compiler return strategy = context file**: `OrderKind::Fixed` → `Sequential` (follow along); `OrderKind::Free` → `Bundle` (structured pickup by path). Single-conversation byte truncation stays in the core; multi-session/prefix pricing see `crates/reassay-model` ([`0021`](../02-priority.md) is already frozen).  
4. **Double sync**: A parses `/reassay`→authorization→Engine; B writes the block; a round counts only when both succeed.  
5. Session is optional; on `session create` it is recommended to delete the user block immediately adjacent to the tail on the parent side.  
6. A block = a materialized instruction, not a second truth.

## Consequences

Can diff/branch/AB. Forbidden: leaving the transcript only on the provider side; executing without writing the block, or writing the block without authorization.
