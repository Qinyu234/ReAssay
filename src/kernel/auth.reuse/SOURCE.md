# `auth.reuse` — 旁侧于 `kernel/auth.rs`

**REUSE**：授权谓词落点——条目上的 `actorId` / `objectId` / `authorityChain` + **注入式** resolver。  
**不 REUSE**：对方产品的审批 UI、硬编码 action 词表。

契约原文在旁侧 `../record.reuse/evidence-ledger.ts`（`AuthorityResolver`、`AuditEntry.authorityChain`）。  
本目录只留字段摘录，避免重复大文件。

我们落点：`AuthTemplate` + 子模块 `AuthParams`；denial 入 `Monitor`；危险五步见 ADR-0034。
