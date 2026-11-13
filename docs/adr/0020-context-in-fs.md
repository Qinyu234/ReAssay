# ADR-0020 上下文在 FS：消息块与完成双同步

状态：accepted

## 背景

G2/G3、Non-goal 5；0018/0019。Context 住 FS；块可交换；完成时指令执行与写块双同步。Session 日志可选 append-only；全局复原脊梁仍是 Monitor 流（0025）。

## 决定

1. Context＝子树消息块（经 Engine）；无旁路 DB。  
2. 块：显式角色（user/assistant/system/tool）；交换最小单位。  
3. **Compiler 回传策略＝context 文件**：`OrderKind::Fixed` → `Sequential`（顺着）；`OrderKind::Free` → `Bundle`（按 path 结构化抱起）。单对话字节裁剪仍在核心；多 session/prefix 比价见 `crates/reassay-model`（[`0021`](../02-priority.md) 已冻结）。  
4. **双同步**：A 解析`/reassay`→鉴权→Engine；B 写块；皆成功才算 round。  
5. Session 可选；`session create` 时建议删母侧紧邻尾部用户块。  
6. 块＝instruction 物化，非第二真相。

## 后果

可 diff/分支/AB。禁只把 transcript 留在提供商侧；禁只执行不写块或只写块不鉴权。
