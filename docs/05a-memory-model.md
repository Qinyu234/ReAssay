# 05a 数据模型与生命周期

更新 2026-11-14。总纲 [`05`](05-memory-architecture.md)。设计，未实现。

## 1 布局

```
memory/
  notes/<topic>/<id>.md    # 事实，≤4096 B
  wiki/<topic>.md          # 综合，≤4096 B，可重生成（第二片）
  index.tsv                # 派生缓存（第二片）
  skills/<name>.md         # 程序层，≤2048 B，需用户明示
  archive/<yyyy-mm>/<id>.md
```

`notes/` 是唯一事实层；wiki 不得引入新事实；index 可整份重建。

## 2 笔记格式

```
id: handoff-protocol
kind: note
status: active          # active|contested|stale；archived 即不在 notes/
scope: src/machine.rs   # 0..1；无 scope＝假设类
anchor: fn run_planned  # scope 内必须仍 grep 得到的字面量
evidence: 1234,1246     # 链 seq，升序；事实来源
supersedes: 1180        # 可选，被替代笔记的 rev
key: proto.handoff      # 可选槽位；同 key 异文＝冲突
created: 2026-11-14T00:44Z   # 只供人读，不参与评分
---
- [c:9f2a1c04] 交接走 plan 表，不用裸 run。
- [c:1b77de20] 压缩在 keep_recent=1 时重写摘要。
```

- 首个 `---` 前是头部，`key: value` 逐行；未知 key、缺 `id/kind/evidence`、正文空、>4096 B → **拒在入口**（不写链，写 `denial`）。
- `c:` ＝断言行归一化文本 sha256 前 8 位；去重与检索定位靠它。
- 不存自身 seq（写前未知）：`rev` 由链反查（路径＋内容 hash），供 `supersedes`/`undo`。

## 3 粒度（五个单位，别混）

| 单位 | 是什么 | 用途 |
|---|---|---|
| 世界文件 | `(路径,字节)` | 可逆单位 |
| 笔记 | 一个 topic＋一个 scope＋一个 key | **撤回**单位：一次 write、一条 undo |
| 断言行 | `- [c:…]` | 检索/引用/去重单位 |
| 链记录 | `seq` | 出处单位 |
| 注入块 | 一块 `Role::System` | 计价单位＝body 字节 |

**一个 note ＝ 一个 scope＋一个 key**：多 scope 就拆条，否则陈旧判定退化成「整篇过期」。

## 4 载体分工

| 载体 | 写者 | 内容 | 可重生成 |
|---|---|---|---|
| note | 模型提案＋用户确认 | 事实、偏好、结论；必带 evidence | 否 |
| wiki | 后台 dream | 多笔记综合、时间线、冲突叙述、`[[id]]` | 是 |
| index | harness | TSV：id/kind/status/fact_seq/bytes/scope/key/last_use/hits | 是 |
| skill | 用户明示 | 前置条件、步骤、命令序列 | 否 |

index 带 `src_hash`；与现场不符即 dirty，忽略并重建，**不作真相**。

## 5 生命周期

| 转移 | 谁触发 | 边界与数值 | 产物 |
|---|---|---|---|
| capture | 模型提案→用户确认 | `compact` 后；≤2 条/会话；evidence 存在且 ≤tip；anchor 可 grep | write 指令＋`memory/1 op=write` |
| consolidate | 后台 dream | idle≥6 h；证据≤10 天；候选≤256；≤2 条/次 | 新 write（旧字节留链）/生成 wiki |
| inject | harness | 每次 `compile` 前；`now_seq`＝tip；≤`min(6144,20%·budget)` | system 块＋`op=inject` |
| retrieve | 模型 | 每回合≤6 次；单次≤3 条/8192 B | 既有 `read/1`＋`op=retrieve` |
| verify | harness | 注入前查 scope＋anchor；全量在 dream 前 | `op=downgrade` |
| decay | 后台 | `now_seq-last_use>15000`（≈30 天）→ `mv` archive | mv 指令＋`op=decay` |
| forget | 用户 | `rm`（可逆）；真删只 `vacuum`＋五步 | rm 指令 / `op=forget` |

数字来源：6 h、10 天、≤2 条、256 候选、30 天取 Codex memories。capture 要用户确认，是 Anthropic「judgment up to Claude」的反面：记忆是承诺，不是日志。

## 6 写入路径（五步，全在入口失败）

1. 草稿（模型提案，≤4096 B）。
2. 校验头部与大小；`evidence` 每条 seq 在链上存在且 ≤ tip。
3. 前置检查：`scope` 存在且 `anchor` 可 `grep`。
4. 泄密扫描（05c #7），命中即 `denial`。
5. `Engine::execute(Command::write(..))` → 得 seq → `memory/1 op=write`。

任一步失败不落链，不写半条。
