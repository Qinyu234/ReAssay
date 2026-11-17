# 0044 注册＝声明角色

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

> **被 [0045](0045-projection-first.md) 修正（2026-11-15）**：`Role`/`Rights` 从「权限来源」降级 → 仅为「入口身份检查」（防伪造来源）；真正的权限＝`can(op,V)`，「组件属于什么、注册条件是什么」不必回答。
> `write_world` 运行时零消费、`source_id` 硬编码的现状不改（属实现层）。
> ADR 是事后决定记录，正文保持原样。
> **被 [0049](0049-grammar-and-proof.md) 补充（2026-11-15）**：严格注册的边界在 `driver 契约`（谁能被加载、能产哪些 kind、白名单、前像从哪来、是否引入塌缩源），`can(op,V)` 管「这一次操作能不能做」；两者都不把 `Role/Rights` 抬回权限来源。`crates/reassay-model/src/mcp_tools.rs` 的 JSON 加载 + 同名覆盖**不得算 kernel 注册**。

- 状态：接受
- 日期：2026-11-14
- 相关：[`0030`](0030-kernel-meta-registry.md) · [`0033`](0033-kernel-zones-registry.md) · [`05-entities`](../detail/05-entities.md)

## 问题

「注册」在代码里指至少两件无关的事，而且两边都没有定义**被注册的是什么**：

- `instruction::Registry` 实质是 11 个 kind 字符串的白名单；
- `kernel::MetaRegistry` 是 `ModuleReg` 数据行，唯一作用是 `allows_instruction(id)` 一个布尔。

同时 `Zone` / `ModuleClass` / `ContractPolicy` 三套枚举都在描述「谁能做什么」，彼此蕴含却可以自由组合；`caps` 想填什么填什么。于是出现 `compiler.*` 标成 Protected + Full（意为可发指令、必须可逆），而没有任何代码路径用它们做准入——**注册进去的是名字，不是能力**。

## 决定

1. **能注册的只有四种角色**：`Kernel`（自身，唯一）、`Primitive`（能写世界）、`Adapter`（把外部动作换成原语操作）、`Endpoint`（只能发事件）。
2. **角色唯一决定权利**：`Rights { write_world, emit_instruction, emit_event }` 由 `Role::rights()` 推导，**不允许自由搭配**。
3. **注册产物是一条声明**（`Service`），入口只做三项校验：id 唯一、`caps` 必须属于该角色白名单、`Kernel` 只能有一个。校验失败即拒，不静默丢弃。
4. **写 `instruction` 的门＝`role.rights().emit_instruction`**，不再是任何「契约」字符串。
5. **暂不引入 trait**：内核现在没有需要「调用注册者」的地方——原语走 `Engine`，适配器走 `pre_substitute`，端点只发事件。等同一角色出现两种实现且行为不同（T0b 的 git / cargo 两个适配器）再引入。抽象先行被 [`00-goal`](../00-goal.md) 的 Non-goals 第 5 条禁止。

## 删掉的东西

- `instruction::REGISTERED` 那 14 行装饰表：**没有任何运行时作用**（`standard()` 自己硬编码 kind 列表），且含 `stat`/`ls`/`sed`/`rm_restore` 四个永远不可能被 admit 的死行；
- `validate_registry()`：返回值被 `let _ = ... .expect(...)` 丢弃；
- `Zone` / `ModuleClass` / `ContractPolicy` 三个枚举，由 `Role` 取代；
- `instruction::Registry` 改名为 `KindSet`——它就是一个 kind 白名单，名字要说实话。

## 推论

- 新增角色必须同时给出**写权**与**能力白名单**；说不清就别注册。
- T0b 的外部工具（git / cargo）注册为 `Adapter`：`write_world = false`。它们的效果经影子合并成 `fs.*` 指令，仍由 `Primitive`（fs）执行——**适配器永远拿不到写权**。
