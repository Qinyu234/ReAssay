# ReAssay

ReAssay 探索 coding harness 下层的可逆执行与会话平台架构。
它不是新的终端 UI 套壳，也不是操作系统，而是通过严格受控的原子指令集、
Code Mode 编译器、只追加（Append-only）会话以及双进程目标架构，
为上层 Agent 提供可逆、可审计、对前缀 KV 缓存友好的底层支撑。

## 当前状态

当前仓库已恢复全仓 `go test ./...` 与注释/中文检查通过。
工程标准 Linter 尚未清零：仍存在历史文件超长、函数复杂度过高和测试未拆分等问题。

目标架构与当前代码的主要差距：

- `modelserver` 的严格 Session DTO 与会话级幂等已接通，但身份归属尚未接通。
- `mcpserver` 仍直接写 Session 存储；尚未形成只有 `modelserver` 写 Session 的单写者边界。
- 尚无独立 `projectserver` 命令；项目运行时暂时由 `mcpserver` 承担。
- Source-to-Atom 目前记录阶段序号与声明效应，尚未输出完整原子执行引用。
- 五语言 Benchmark 已替换为 Rust、TypeScript、Go、Python、Java，
  但尚未接入 Code Mode 与撤销回环验证。
- 桌面端是只读原型，通过系统 Chromium/Edge app mode 运行。

## 核心架构

1. **预注册的可逆 `filesystem` 原子操作（17 个原语）**：
   - 不依赖 Git，直接在文件系统层提供 17 个预注册指令原语
     （15 个 `fs.*` 与 2 个 `ext.*` 外部效应标记）。
   - 写操作在落盘前构造代数逆元对 `Pair{Do, Undo}`，
     并写入前后哈希链连接的追加日志；支持单步与分组撤销。
     当前没有独立的重做 API。

2. **作为编译器的 Code Mode**：
   - 将复合表达式编译为有序原子阶段，保留 Source-to-Atom 溯源，
     并绑定执行边界提供的 `user_id`。
   - 每次执行重新解析并校验摘要；写程序串行执行，跳过被阻断的复合组。

3. **只追加 `Session`**：
   - 核心原语为 `create`、`append`、`kill`、`read`、`search`、`send`。
   - 文件回滚不修改 Session 历史；静态 Persona 前缀与尾部动态事件
     共同支持供应商前缀 KV 缓存。

4. **双进程目标分离**：
   - **`modelserver`**：拥有 Session 持久化与供应商调用，
     不触碰工作区文件或执行命令。
   - **`projectserver`**：拥有 Configuration 权限锁、Code Mode 执行
     与三条动态流。该独立进程尚未落地。

## 设计文档

- [Platform Architecture](docs/ARCHITECTURE.md)：目标双进程架构与当前代码映射。
- [Stable Contracts](docs/CONTRACTS.md)：Session、编译器、Configuration 与证据边界。
- [Observability and Evaluation](docs/OBSERVABILITY_AND_EVALUATION.md)：
  证据对齐与五语言 Benchmark。
