# `fs_workspace.reuse` — 旁侧于 `fs_workspace.rs`

**REUSE**：内容寻址删除 / whiteout 契约摘要。  
**不 REUSE**：AgentFS 运行时、其内核/FUSE、第二对象库（0015 STOP）。

见 `whiteout.md`。实现仍本仓路径世界 + `write`/`delete` 指令对。
