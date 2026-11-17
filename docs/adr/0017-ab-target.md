# ADR-0017 A/B 测试目标

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

> **被 [0045](0045-projection-first.md) 修正（2026-11-15）**：三禁（禁评分/胜负/自动选优）曾被外推为系统定位 → 只在本文 A/B 靶心层有效，不得外推；评分是可适配层（预设仅账单与时间）。
> A/B 现为策略性冻结，解封前置＝投影。
> ADR 是事后决定记录，正文保持原样。

状态：accepted

## 背景

依据：G1（A/B Testing First）、G2、Non-goal 1 / 4 / 5；[`../12-evaluation-criteria.md`](../detail/12-evaluation-criteria.md)；运行物 ADR-0014 / 0015 / 0016。过程证据（原 docs/06–11、ADR-0005）已从工作树删除，结论吸收于此。需要把「比什么」钉死，避免 A/B 退化成选优或能力清单竞赛。

## 决定

1. **实验对象**：同一种子子树上的两条 **scripted 工作策略**（`agent` 脚本）。策略＝有序的 `write` / `delete` / `read` 行；不是模型、不是 UI、不是新指令种类。
2. **可控条件（不变量）**：同一初始世界字节；同一 `Engine` 与注册面；单机；无外发 model。只允许换**一个**变量＝左右脚本内容。
3. **观察值**：`trial` 的首差（路径 + 两侧是否存在）与两侧 `verify matched`。可附带每臂 `checkpoint` 名以便 `restore` 复验。历史关键词／区间＝对 `log_record` **现场拼 SQL**，不堆预设查询；完整 `for timeline { grep/glob }` 待真实 A/B 场景再加。**禁止**评分、胜负、自动选优。
4. **何时必须做**：任何拟进入主干的能力面 / 依赖面 / 可见区扩张，合并前须有至少一次符合上款的两臂记录；删减面同样留痕。
5. **首轮战役 AB0（就地写 vs 写新删旧）**  
   - 种子：`note.txt` = `v1`  
   - 左：`write note.txt v2`  
   - 右：`write note.new v2` 然后 `delete note.txt`  
   - 期望：`trial` 给出首差（非选优）；两臂均可 `checkpoint`→扰动→`restore` 回到臂末世界。

## 后果

- 好处：G1 有可执行靶心；与现有 `agent` / `checkpoint` / `trial` 对齐；面不增。
- 代价：不覆盖模型策略或工具生态对比；AB0 只验证「策略可分 + 可回溯」，不宣称哪种更新文件方式更好。
- 覆盖：原 ADR-0005「能力增长先 A/B」收束为本决定第 4 条；旧文见 git 历史。
