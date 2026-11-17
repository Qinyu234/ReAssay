# ADR-0022 轻量 MCP：message + 拦截式 bash 状态机

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

> **被 [0045](0045-projection-first.md) 修正（2026-11-15）**：MCP 在仓内曾有五义，当前收敛为「MCP＝请求/工具面」；模型返回后处理出 session/指令的位置用既有词 `CommandCompiler`。本文的「拦截式 bash→可逆 FS」是请求面语义，仍有效，但不得再用来指代三段论第三段。
> ADR 是事后决定记录，正文保持原样。

状态：accepted

## 背景

依据：G3、Non-goal 1 / 5、ADR-0018 / 0019。MCP 只要轻量：message + 脚本→SM。用户纠正：① **用 bash 句法交互，但拦截并自实现**（对齐可逆 FS / 指令 Registry，非真 shell）；② 不要 git；③ sql/api 不是本 SM 假动词，走 External Adapter 方言。

## 决定

1. **MCP＝薄请求面**：`message` 落块；`run`＝脚本 → 拦截 SM。
2. **表面＝bash 形，语义＝FS 图状态机 + 指令替代**（详见 [`0028`](0028-fs-graph-sql-subsyntax.md)）  
   - 图：顺序边 + `if [ -e path ]; then` / `else` / `fi` 分支。  
   - 受限叶子→`substitute`→冻结 `Command` 再 `execute`（写路径）；读叶子不入指令流。  
   - **拦截拒绝**：管道、命令替换、`&&`/`||`、多语句 `;`、真 shell 逃逸；**不** exec 宿主 shell。  
   - `git` / 任意 `api` 不作本 SM 动词；`sql`＝**另一子语法**入口（0027/0028），非 FS 叶子。
3. **Capability**：`fs` 开图 SM；`sql` 开子语法（预注册库）；HTTP 仍 Adapter。
4. 不做编排/HITL/插件市场；不上重型 `rmcp`。  
5. **模型 complete 与 MCP 同形**：可执行行＝FS 图表面或 `sql …` 子语法；禁止另立 `/reassay` 方言。  
6. **`data/fs/tools/{base,append}/*.json`**：MCP Tool 形；base→append 同名覆盖；`x-reassay.bash` 代入后进同一分派（FS 图或 sql 子语法）。

## 后果

- 好处：对模型/人仍是熟悉的 bash 形；世界变更可逆可验；工具描述可与 MCP 客户端对齐。  
- 代价：只覆盖白名单子集；完整 bash 永不承诺。
