# ADR-0022 轻量 MCP：message + 拦截式 bash 状态机

状态：accepted

## 背景

依据：G3、Non-goal 1 / 5、ADR-0018 / 0019。MCP 只要轻量：message + 脚本→SM。用户纠正：① **用 bash 句法交互，但拦截并自实现**（对齐可逆 FS / 指令 Registry，非真 shell）；② 不要 git；③ sql/api 不是本 SM 假动词，走 External Adapter 方言。

## 决定

1. **MCP＝薄请求面**：`message` 落块；`run`＝脚本 → 拦截 SM。
2. **表面＝bash 子集，语义＝本仓可逆 FS**  
   - 映射例：`echo … >`/`>>`→write/append；`cat`→read；`rm`→delete；`cp`/`mv`；`ls`；`touch`；`if [ -e path ]; then` … `else` … `fi`。  
   - 可逆扩展（无干净 bash 1:1）：`edit` / `insert` / `restore`。  
   - **拦截拒绝**：管道、命令替换、`&&`/`||`、多语句 `;`、真 shell 逃逸（`bash`/`python`/`curl`…）；**不** exec 宿主 shell。  
   - 禁止：`sql` / `git` / `api` 作本 SM 动词。
3. **Capability** 第一版只开 `fs`。SQL/HTTP 日后 Adapter 自有方言，入 `event`，重放拒副作用。
4. 不做编排/HITL/插件市场；不上重型 `rmcp`。

## 后果

- 好处：对模型/人仍是熟悉的 bash 形；世界变更可逆可验。  
- 代价：只覆盖白名单子集；完整 bash 永不承诺。
