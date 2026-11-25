# ReAssay

ReAssay 探索 coding harness 下层的可逆执行与会话平台架构。它不是新的终端 UI 套壳，也不是操作系统，而是通过严格受控的原子指令集、Code Mode 编译器、只追加（Append-only）会话以及双进程隔离架构，为上层 Agent 提供可逆、可审计、对前缀 KV 缓存友好的底层支撑。

## 核心架构

1. **预注册的可逆 `filesystem` 原子操作（17 个原语）**：
   - 不依赖 Git，也不引入抽象的“World”哲学概念，而是直接在文件系统层提供 17 个预注册的可逆指令原语（15 个 `fs.*` 文件系统原子操作与 2 个 `ext.*` 外部效应标记）。
   - 每条写操作在落盘前都构造代数逆元对 `Pair{Do, Undo}`，并写入带前后哈希链（`PrevHash` -> `Hash`）的追加日志链中，支持精确的单步与分组撤销/重做；只读操作不写入变更链。

2. **作为编译器的 Code Mode（复合表达式到原子指令）**：
   - Code Mode 是将表面复合表达式（如管道 `A | B` 或复合命令）编译为底层预注册 `filesystem` 原子指令的编译器。
   - 编译与执行过程保留显式的 **Source-to-Atom 溯源映射表**（将表面阶段 `Stage` 与调用 ID 映射到底层哈希链序号 `Seq` 与原子结果），并强制绑定不可篡改的 **`user_id`** 身份归属。

3. **只追加 `Session` 与供应商前缀 KV 缓存亲和**：
   - `Session` 与工作区文件变更解耦，严格只追加，核心原语为 `create`、`append`、`kill`、`read`、`search`、`send`。
   - 文件回滚不会篡改或截断会话历史；结合静态 Persona 前缀，保证发送给模型供应商的上下文前缀单调递增，最大化命中供应商前缀 KV 缓存（Prefix KV Cache）。

4. **双进程分离（`modelserver` 与 `projectserver`）**：
   - **`modelserver`**：读取 `Session`，拼接固定的静态 Persona 前缀，向模型供应商发起请求（含并发席位控制、幂等回执与用量账本），并将模型回复追加写回 `Session`；绝不触碰本地工作区文件或执行命令。
   - **`projectserver`**：持有 Configuration 权限锁（锁定模型、Persona、Skill、可用 Tool 与预算摘要），运行 Code Mode 编译器，并统一协调汇入会话尾部的三条动态流：**User Send**（用户发送）、**Skill Return**（技能/子任务返回）与 **Tool Return**（工具执行返回）。

## 设计文档

- [Platform Architecture](docs/ARCHITECTURE.md)：双进程分离、预注册可逆 `filesystem` 原子操作、Code Mode 编译器与只追加 `Session` 架构。
- [Stable Contracts](docs/CONTRACTS.md)：`Session` 六大操作合同、Source-to-Atom 溯源映射表与 `user_id` 约束、Configuration 权限锁与三条动态流合同。
- [Observability and Evaluation](docs/OBSERVABILITY_AND_EVALUATION.md)：哈希链、会话日志与 OpenTelemetry 追踪的三重证据对齐，以及多语言可逆验证用例。
