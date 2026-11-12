# ADR-0033 Kernel 分区与注册件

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

## 决定

1. **Kernel**：工作区状态变化的统一控制与验证。Log append-only，≠FS。  
2. **Protected**：**FS、SQL** + **`compiler.{rust,go,py,ts}`**；契约 **Full**。  
3. **Compiler**：调用时 **预替换** 为 FS 写（rust 另含 `rustc`/`runbin`）及可选 SQL 子语法；不 exec 真 shell。  
4. **External**：**Emitter、Listener**；契约 **Event Only**。  
5. **注册件**：`register_protected` / `register_external`；`gate_instruction` / `emit_event`。

## 验收（Kernel 基础）

1. 任务后可用 **forward/backward** 做指令级重构（`assert_instruction_rebuild`）。  
2. 篡改 forward 或 backward 后复原/回放必须失败（`tamper_instruction` + `assert_restore_fails_after_tamper`）。  
3. 按 instruction **seq** 拉取并复制工作区（`copy_workspace_at`）。

## 后果

- 落点：`src/kernel/{registry,compilers,timetravel,event,validation,…}` · `src/account`。  
- 流水线编译器草稿仍可仅占 Bus 端点。
