# 05b 选择、预算、冲突

更新 2026-11-14。总纲 [`05`](05-memory-architecture.md)。设计，未实现。

## 1 评分（可复算，不含墙钟）

```
R = 2^-((now_seq - fact_seq)/15000)   # 半衰 30 天；fact_seq=max(evidence)
S = pin 1.0 | 决策/偏好 0.7 | 观察 0.4
H = (use+1)/(inject+2)                # 拉普拉斯；先验 0.5
T = 1.0 锚点命中 | 0.5 无 scope/anchor | 0.0 锚点缺失或 scope 不存在
C = 1.0 无冲突 | 0.3 contested | 0.0 orphan
score   = (0.4R + 0.4S + 0.2H) × T × C
density = score / max(bytes,1)
```

- R 用 `fact_seq` 不用文件 `rev`：否则改一次 `status` 就把陈旧笔记刷成「新」。
- 权重：R、S 各 0.4——两家都按「新近＋摘要」注入（Anthropic 会话启动注入顶层，Codex 只注入摘要）；H 需 ≥5 次注入才偏离先验，且只是代理（假设：read 代表用上），故 0.2。
- T、C 走乘法而非加法：它们是正确性门，不能让「很新但已过期」靠 recency 混进注入。
- 排序键 `(density desc, fact_seq desc, id asc)`；同一链前缀 → 同一注入集（0025）。

## 2 急注入算法

1. 候选＝`status!=stale`、T>0、evidence 全在链上。
2. pin 先装，≤25% 预算；超额则按 density。
3. 贪心装入：整条优先；剩余不足该条且 ≥50% 时截到行边界，否则跳过。
4. 总量 ≤`min(6144 B, 20%·budget)`；**先从 `budget` 扣除**再调 `context::compile`——`drop_most_expensive_exchangeable` 只删非 system 块，system 不会被裁。
5. 每条渲染头行：`[mem <id> rev=<seq> status=<s> score=<4位>]`。

注入每次 `compile` 重算，不维护会话内缓存：状态只从世界＋链来。

## 3 淘汰顺序

1. T=0／orphan；2. contested；3. density 最低；4. 同分则 `fact_seq` 旧者先走；5. 仍同则 id 字典序大者先走。pin 不受淘汰，但受 25% 份额约束。

## 4 检索

不引 embedding，`grep` 是唯一入口。排序：

| 序 | 依据 |
|---|---|
| 1 | 命中 `c:<8位>` 精确 |
| 2 | `key`／`tags` 精确命中 |
| 3 | `scope`／`anchor` 命中 |
| 4 | 同一笔记内命中行数降序 |
| 5 | density 降序 |

按笔记分组，取 ≤3 条、≤8192 B：先 `grep` 定位，再 `head`/`tail` 取整篇；头行带 `status`，stale 也返回但标 `[stale]`。

## 5 预算数学：4 KB 与厂商数字

| 量 | 值 | 理由 |
|---|---|---|
| 单条笔记 | 4096 B | 0040：一次 `cat`、一次 diff、一条 `undo`；不是 token 算术 |
| 急注入 | 6144 B | ≈24% Anthropic 25 KB；≈60% Codex 2500 tok（4 B/token≈10000 B） |
| 单次检索 | 8192 B | 两条满额笔记，一次读完 |
| 首页渲染 | ≤200 行 | Anthropic「first 200 lines or 25 KB」 |

不取 25 KB：笔记均值按 1 KB 算那是 25 条，既超出「longer instruction files reduce adherence」（Anthropic 同文），也塞不进小预算调用。不取 2500 tok：本仓 `budget` 由调用方给，固定 10 KB 会挤掉对话。故用**比例＋绝对上限**双约束。

## 6 冲突与陈旧

| 类 | 判据 | 处置 | 谁裁决 |
|---|---|---|---|
| 世界冲突 | `scope` 不存在，或 `anchor` 在 scope 内 grep 不到 | status→stale，移出急注入，检索仍可见 | harness 判定；模型重读世界 |
| 事实互斥 | 同 `key`、正文 `c:` 集不同 | 双方→contested；急注入只取 density 高者＋一行 `? contest: <id>` | **用户**（`memory decide`）；模型只提案 |
| 出处失效 | `evidence` seq 不存在，或其 instruction 已被 inverse 撤回 | status→stale，记 `op=downgrade` | 后台 dream 重写或 `rm` |

- **世界权威**：冲突终审是重读世界；记忆不能推翻 `cat`。
- 降级＝新 write 指令重写头部 `status`，旧字节留链可 `undo`；不得绕链就地改。
- 无 scope 的偏好类记 T=0.5：无法用世界核验，只能用 S/H 竞争，不占急注入首位。
