# P0-3 从 forward 表重建工作区（replay + 快照压缩）

检索日期：2026-11-03。来源：Fowler 事件溯源、Kafka 日志压缩、Temporal 重放、SQLite WAL、etcd/Raft 快照，全部一手。

---

## 0. 结论

**指令日志是唯一真源，快照是"重放起点"的索引，两者都用内容寻址存放；压缩做在"重放入口前移"这一层，物理日志一条不删。**

三条决定性事实：

1. Fowler 的原始表述：状态"purely derivable from the event log, you can cache it anywhere you like"，
   并且"started at the beginning of the day from an overnight snapshot ... replays the events from the overnight store"。
   快照的合法身份是**缓存**，事实地位只属于指令日志。
2. etcd 的快照顺序是"**先落快照，再截断旧条目**"（"server first persists snapshot data onto disk, and then truncates old entries"）。
   顺序写反就会出现"日志已截断、快照没落盘"的空窗。
3. Temporal 的重放**用"重新生成的命令"与已有事件历史比对**来确认一致性（"During a Replay the Commands that are generated are checked against an existing Event History"）。
   这正是我们"重建 == 原状态"的校验模型：重放要能重新算出同一串摘要并逐条比对。

---

## 1. 现状问题

`Gateway.open` 现在每次写都落快照，代码里注明是临时选择。根因是缺"从 forward/reverse 重放重建"。

`forward.jsonl` 现在有：指令原文、能力、目标、前后快照。
**"前后快照"里存的若真是完整状态，那就是把日志变成了状态副本**——体积随拍数线性膨胀，且与"内容寻址只存一份"冲突。

---

## 2. forward 表要补的列

```jsonc
{
  "seq": 4211,                          // 单调递增，唯一
  "prev": "blake3:9f1c...",             // 前一条记录的摘要，构成哈希链
  "tick": 812,                          // 全局拍号（依赖 P0-4）
  "action_id": "act_01JB8Y...",         // 幂等键
  "command_digest": "blake3:4d2a...",   // 规范化指令原文
  "capability": "fs.write",
  "targets": ["src/app.py"],
  "inverse_digest": "blake3:77e0...",   // 逆指令原文摘要（指令，非状态）
  "result": "ok",                        // ok | failed | denied | pending_approval
  "approval_id": null,
  "policy_snapshot": "blake3:aa01...",
  "before_root": "blake3:1002...",      // 工作区整体摘要（见 §3），仅摘要
  "after_root":  "blake3:1c93...",      // 执行后整体摘要
  "ts": "2026-11-03T12:41:02.310Z"
}
```

关键改动：把"前后快照"换成 **`before_root` / `after_root` 两个摘要**。状态本身不写进日志，日志只记录"状态该长什么样"的证据。

---

## 3. 整体摘要（root digest）的定义

工作区是"路径 → blob"的映射，摘要就是对这份映射做 Merkle 化的哈希：

```
root = blake3(
  concat( for each (path, blob_digest, mode) in sorted(paths):
            path + "\0" + blob_digest + "\0" + mode + "\n" )
)
```

性质正是我们需要的：

- 内容相同 → 摘要相同（重放正确性的可判定依据）
- 单文件变化 → 摘要变化，且可通过二分定位
- 摘要不携带内容，可安全写进日志的每一行

---

## 4. 快照 = 一份 manifest（只记路径与摘要）

```jsonc
// snapshots/snap_01JB90...json（本身作为 blob 存储，内容寻址）
{
  "snapshot_id": "snap_01JB90...",
  "tick": 812,
  "seq_upto": 4211,                  // 重放到这里为止；下一条从 4212 开始
  "root": "blake3:1c93...",          // 必须与 forward[4211].after_root 相等
  "prev_snapshot": "snap_01JB8Z...",
  "entries": [
    ["src/app.py", "blake3:4d2a...", 420],
    ["README.md",  "blake3:0011...", 420]
  ],
  "created_at": "2026-11-03T12:45:00Z",
  "created_by": "owner"
}
```

体积量级：每个文件约 80 字节，1 万个文件 ≈ 800 KB，gzip 后通常 100 KB 量级；
文件内容已经在 blob store 里，manifest 里不出现正文。这是快照能"多发"的前提。

---

## 5. 压缩：只前移重放入口，不删物理记录

这是与 Kafka 的关键分歧。

Kafka 的 log compaction 会**物理删除**同 key 的旧记录，只保留每个 key 的最新值，
并用 tombstone 表达删除（"A message with a key and a null payload will be treated as a delete"），
且 tombstone 本身也有独立保留期（`delete.retention.ms`，默认 24 小时）。
它的前提是"消费方只需要每个 key 的最终状态"。

我们的前提不同：**历史拍本身要能审计**，"第 3 拍那个文件长什么样"是产品能力。
所以：

- **物理层：一条不删。** 与"只追加"一致，也保住 `--find-object` 式的"这条内容在哪一拍"（见 P0-2）。
- **逻辑层：重放从最近快照开始。** `replay(from_seq = snapshot.seq_upto + 1)`。
  日志越老、越少被重放，等价于压缩，但没有任何信息损失。
- **体积控制靠三件事**：blob 去重（内容寻址天然）、manifest 稀疏（按需保留）、日志分段归档（可选 gzip）。
- 若日后确实要物理清理，必须满足 etcd 的顺序：**先确认所有读者都已越过该段，再删**。
  SQLite 的 checkpoint 给了现成语义：checkpoint "must stop when it reaches a page in the WAL that is past the end mark of any current reader"，
  且"remembers how far it got and will resume"。我们的对应约束是：**不删任何还被某个审计读者引用的段**。

---

## 6. 重放伪代码（无副作用）

```python
def replay(store, from_seq: int, upto_seq: int | None = None, expected_root=None):
    state = {}                                   # path -> (blob_digest, mode)
    for rec in store.iter_forward(from_seq, upto_seq):
        if rec.result != "ok":
            continue                             # denied / failed 不改变状态
        cmd = store.load_blob(rec.command_digest)
        state = apply_declared(state, cmd)       # 纯函数：只改内存映射
        if root_of(state) != rec.after_root:     # 逐条校验（Temporal 的同构做法）
            raise Divergence(rec.seq, expected=rec.after_root, got=root_of(state))
    return state
```

重放**只读**：不写 forward、不写 blob、不改工作区文件。所有副作用留在真正执行那一步。

到某一拍截断：`replay(from_seq=snap.seq_upto+1, upto_seq=tick_seq)`，`tick_seq` 由 `occurrence`/`tick` 索引反查（P0-2 已有该索引）。

---

## 7. "重建 == 原状态"的可执行校验

三层，全部可脚本化：

| 层 | 做法 | 失败含义 |
|---|---|---|
| 逐条 | 重放到第 i 条后 `root_of(state) == rec.after_root` | 该条指令带有副作用，或实现漂移 |
| 整体 | 重放到 head 后 root == 最后一条 `after_root` | 有未被记录的状态变更 |
| 抽样 | 随机取 k 个 tick，从最近快照重放到该 tick，比对 root | 快照与日志不一致 |

失败时的定位：逐条校验天然给出**第一条分叉的 seq**；再用"最后一条一致的 after_root"回退，
从该点的快照/日志重建，避免整库重来。这比"全量比对"便宜得多。

---

## 8. 损坏时的降级

| 情况 | 降级行为 |
|---|---|
| 日志中间某行 JSON 解析失败 | 停止在该行之前，报告"最后一致 seq/tick"，工作区进入只读，允许导出 |
| 某条 `after_root` 不匹配 | 不回滚、不覆盖；隔离该条并标记 `diverged`，从上一快照重建到分叉前 |
| 最新快照损坏 | 回退到 `prev_snapshot`，多重放一段日志；manifest 有链，可逐级回退 |
| 快照链全断、日志完好 | 从 seq=0 全量重放（慢但可行；这是"日志是真源"的价值） |
| 日志与快照都坏 | blob store 仍可读，进入"按 digest 浏览"的降级模式，path 映射不可恢复 |

快照必须带 `prev_snapshot` 形成链，这是降级的前提；Fowler 的"新快照可随时并行生成、不影响运行"意味着链可以变长，不必等旧快照过期。

---

## 9. 触发策略（没有标准，按重建时间定）

| 来源 | 策略 |
|---|---|
| Fowler | 文中举例是"夜间快照"，白天从快照起重放 |
| etcd | `--snapshot-count` 默认 10 万条已应用条目（v3.2 起由 1 万改为 10 万） |
| Kafka | 按日志段后台重写，可限速，不阻塞读 |
| SQLite WAL | 默认 1000 页自动 checkpoint |

业界做法从"每天一次"到"每 10 万条"横跨两个数量级，说明**触发点应按重放成本反推**。
建议：`min(每 1000 条 forward, 每 100 拍)` 取先到者，并加一条硬指标——**从最近快照全量重放应 < 2 s**；
超过就加密，低于 0.2 s 就稀疏化。这个指标可以直接测（`replay` 是纯函数，可随意跑）。

---

## 10. 不要抄什么

- **Kafka 的物理 compaction 与 tombstone 清理**：它以"只保留每 key 最终值"为前提，会销毁历史拍。
- **Kafka 的 offset 语义**：压缩后 offset 不连续、仍保持有效位置（"offsets remain valid positions in the log"）。
  我们的 `seq` 是哈希链的一环，必须连续可验证，不能有空洞。
- **etcd 的 Raft 日志截断**：它是复制协议的一部分（慢跟随者落后时被强制装快照覆盖本地状态）。
  单机没有跟随者，截断带来的收益为零、风险为负。
- **Temporal 的 Workflow Cache / Sticky Execution**：进程内 LRU 缓存 + 粘性队列，绑定到它的 Worker 生命周期。
  我们每次重放都很便宜（纯内存应用），不需要缓存层。

---

## 11. 没有共识 / 需自定的部分

- **快照粒度没有通用答案**：Fowler 按天、etcd 按条数、Kafka 按段、SQLite 按页数。共识只到"快照是派生物"。
  我们按"重建时间上限"定，这是唯一与"单机、本地、随时可重建"匹配的判据。
- **"压缩"一词在业界指物理删除**（Kafka）或"日志截断"（Raft/etcd）。我们借用它的**目的**（控制重放成本与体积），
  实现上是"入口前移 + 物理保留"，需要在自己的文档里明确改名，避免读者按 Kafka 语义理解。
- **哈希链 vs Merkle 树**对逐条校验的差别见 P2-10；本条的 root digest 只是"每拍一个摘要"，不构树。

---

## 12. 一手来源

| 来源 | 关键内容 | 链接 | 备注 |
|---|---|---|---|
| Fowler, Event Sourcing | 状态"purely derivable from the event log, you can cache it anywhere"；"started at the beginning of the day from an overnight snapshot"；新快照可并行生成 | https://martinfowler.com/eaaDev/EventSourcing.html | 一手（作者原文，非二手转述） |
| Kafka 设计文档 · Log Compaction | 每 key 保留最后值；tombstone 表达删除且有 `delete.retention.ms`（默认 24h）；offset 永不变且保持有效；压缩不重排；后台重写段、可限速 | https://github.com/apache/kafka/blob/trunk/docs/design/design.md | 一手（官方设计文档） |
| Temporal · Workflow Execution | "During a Replay the Commands that are generated are checked against an existing Event History"；Workflow Cache / Sticky Execution 命中则免重放、被驱逐则重放 | https://docs.temporal.io/workflow-execution | 一手 |
| SQLite · WAL | checkpoint 从 WAL 搬回主库；"must stop ... past the end mark of any current reader"；记录进度可续；全量搬完且无读者时回绕 WAL | https://sqlite.org/wal.html | 一手 |
| etcd · Maintenance | "server first persists snapshot data onto disk, and then truncates old entries"；`--snapshot-count` 默认 10 万（v3.2 起） | https://etcd.io/docs/v3.5/op-guide/maintenance/ | 一手；快照先落盘再截断的顺序依据 |
| Raft 论文 §5.3（Log compaction） | 快照 + `InstallSnapshot` RPC；落后于压缩点的跟随者被快照覆盖 | https://raft.github.io/ | 一手；本文只引用其截断语义，未直引原文 |

---

## 13. 判据自检

brief 要求：能说明 `forward.jsonl` 需要补哪些列（现在有指令原文、能力、目标、前后快照），以及"重建 == 原状态"的可执行校验。

- 补列：§2，核心是把"前后快照"换成 `before_root`/`after_root`，并补 `seq`/`prev`/`tick`/`action_id`/`command_digest`/`inverse_digest`/`result`/`approval_id`/`policy_snapshot`/`ts`。
- 校验：§7 三层（逐条 / 整体 / 抽样），全部可用一个 `verify_replay.py` 跑；失败可定位到第一条分叉 seq。
- 额外给出：快照 manifest 结构（§4）、压缩的物理/逻辑分层（§5）、损坏降级表（§8）、触发策略（§9）。
