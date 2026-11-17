# ADR-0033 Kernel 分区与注册件

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：accepted

## 背景

0030–0031。用户图 + compiler 预替换：

```
Kernel
  Registry / Auth / HLC
  Event / Reversibility
  Validation / Time Travel
         |
  +------+------+
  |             |
Protected    External
 FS · SQL   Emitter · Listener
 + rust/go/py/ts compilers（文件/SQL 指令预替换→FS/SQL）
 Full         Event Only
```

与 0031 对齐：FS/SQL＝受保护**基元**；语言 compiler＝预替换**适配器**，不另起世界语义。

## 决定

1. **Kernel**：工作区状态变化的统一控制与验证。Log append-only，≠FS。  
2. **Protected**：**FS、SQL**（entity **基元**）+ **`compiler.{rust,go,py,ts}`**（适配器）；契约 **Full**。  
3. **Compiler 预替换**（`kernel/compilers.rs::pre_substitute`）：  
   - 四语均：源文件 → `Write`（+可选 SQL 子语法）；不 exec 真 shell。  
   - **仅 Rust**：另附 `rustc` / `./NAME`。  
   - **Go / Py / Ts**：现状只落源；若需跑，由 External event 记账（调用方），不假装有宿主编译动词。  
4. **External**：**Emitter、Listener**；契约 **Event Only**。  
5. **注册件**：`register_protected` / `register_external`；`gate_instruction` / `emit_event`。  
6. **Agent 框架**：预搭建 entity（基元之上组合）；默认完全权限、可改——不另起内核。≠ 两臂脚本面。  
7. **≠ 流水线 compiler**：context/model/command（0029）是另一套词；见 [`../01-prd.md`](../detail/01-prd.md) 术语表。

## 验收（Kernel 基础）

1. 任务后可用 **forward/backward** 做指令级重构（`assert_instruction_rebuild`）。  
2. 篡改 forward 或 backward 后复原/回放必须失败（`tamper_instruction` + `assert_restore_fails_after_tamper`）。  
3. 按 instruction **seq** 拉取并复制工作区（`copy_workspace_at`）。

## 后果

- 落点：`src/kernel/{registry,compilers,timetravel,event,validation,…}` · `src/account`。  
- Euler_6＝幂和猜想 k=6；limit＝4032 倍延拓 + 步内动态模筛；profile 落 `user/accounts/<id>/profile/`（非保护区）。  
- 渲染层：整层删除（[`0038`](0038-delete-render-layer.md)）；排期 [`../../ROADMAP.md`](../../ROADMAP.md)。  
- 流水线编译器草稿仍可仅占 Bus 端点。
