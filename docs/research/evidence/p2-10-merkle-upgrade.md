# P2-10 事实链是否升级 Merkle 日志

检索日期：2026-11-03。来源：RFC 9162（Certificate Transparency v2）、DSSE protocol 规范、Git 对象模型（`git hash-object` 文档），全部一手。

---

## 0. 结论

**现在不升级。** 单机场景下，日志和审计者住在同一台机器上，哈希链已经给出"改一条就断链"的保证；Merkle 树买到的额外能力是 **O(log n) 的包含证明**，用来让"不持有日志的第三方"验证"某条事实确实被写入了某个已知根"。我们暂时没有这个第三方。

**该升级的触发条件写死在下面 §3**：一旦要把证据交给外部（另一台机器、审计人、CI）而对方只拿到一条记录，就必须升级，且照 RFC 9162 的形状升级，别自创。

---

## 1. 两种结构的代价

### 1.1 哈希链（现状，P0-3 已定）

每条 forward 存 `prev_digest`，`digest = H(canonical(fields) || prev_digest)`。

- 追加：**O(1)**，一次哈希。
- 存储：每条一个 32B 摘要，零额外结构。
- 验证单条：要读到它为止的所有前驱（或信任一次 checkpoint），**O(n)** 次哈希。
- 验证"这批记录没被改"：重算到最新，**O(n)**。
- 你能证明的命题：*"这条记录接在我上次看到的根之后"*，前提是对方记得旧根。
- 你**无法**证明的命题：*"这条记录在日志里，而我知道最新根但不重算"*。

### 1.2 Merkle 树（RFC 9162）

RFC 9162 §2.1.1 的 MTH 定义（原文公式，照抄即可）：

```
MTH({})      = HASH()
MTH({d[0]})  = HASH(0x00 || d[0])                       // 叶子域分离
MTH(D_n)     = HASH(0x01 || MTH(D[0:k]) || MTH(D[k:n])) // 内部节点域分离
k = 小于 n 的最大 2 的幂
```

- 追加：**O(log n)** 次哈希更新内部节点，或按 RFC 的稀疏/缓存做法每次重算 O(log n) 个。
- 存储：内部节点 n-1 个（或按 checkpoint 分批，只存每批的子树根）。
- 包含证明：**O(log n)** 个兄弟节点的摘要，大小约 `log2(n) * 32` B。
- 一致性证明：两个树头之间，O(log n)。
- 域分离的 `0x00` / `0x01` 前缀**必须照抄**，它防的是"把叶子当内部节点"的第二原像攻击。

数量级感受（按 1M 条记录算）：

| | 哈希链 | Merkle |
|---|---|---|
| 单条包含证明 | 最坏 ~32MB（全部摘要） | ~20 个节点 = 640B |
| 追加成本 | 1 次哈希 | ~20 次哈希 |
| 增量存储 | 32B/条 | 32B/条 + 内部节点（可用分批 checkpoint 摊薄到接近 0） |

---

## 2. 我们真正需要证明什么

把 brief 的判据拆开：

1. "离线审计单个事实"——审计者拿着**一条** forward 行，问"它是否真的发生过、之后没被改"。
   - 现状能答：给这条的 digest + 当时的 checkpoint 根，审计者重算本条的 digest 并确认它在链上位置即可。**但"在链上位置"要 O(n) 才能从根验到。**
   - 若审计者还持有该条之后某条记录的 digest（比如收据上打印的），比对 `prev_digest` 就能判定"这条没被替换"，仍是 O(1)。
2. "不需要信任上帝视角"——审计者不接受"服务器说它在"。哈希链把信任降级为"信任你上次看到的根"；Merkle 把信任降级为"信任一个签名的树头"。**两者都还需要一个可信锚点**，区别只是锚点大小（32B 根 vs 32B 根）和验证成本。

所以判据的答案是：**当前的哈希链已经满足"不信任上帝视角"，只是验证成本是 O(n)；Merkle 方案把这一成本降到 O(log n)。** 在 n 到万级、验证发生在同一台机器上时，O(n) 是毫秒级。

---

## 3. 升级的触发条件（写死，别靠感觉）

满足任一条即升级：

- 证据要离开本机，且对方拿到的记录数 < 全部日志的 1%。→ 需要包含证明。
- 日志规模 > 10^7 条，或单次校验耗时 > 1s（阈值取实测值）。
- 有第二个写入方（多进程/多设备），需要合并两个日志并证明"我的没漏"。→ 需要一致性证明。
- 合规方明确要求"可验证日志"（verifiable log / transparency log）。

升级时按 RFC 9162 落地，最小实现：

```
leaf[i]      = SHA256(0x00 || canonical(forward_i))     # canonical 见 P0-3
node         = SHA256(0x01 || left || right)
tree_head    = { tree_size, root_hash, timestamp, signature }
inclusion    = 兄弟节点摘要路径，从叶子到根
consistency  = 旧树头 → 新树头的证明路径
```

**分批可降低常数**：把每 1024 条 forward 的 MTH 作为一个叶子，日志 Merkle 只对"batch 根"建树。单条记录的证明 = batch 内 10 个兄弟 + 树上 log2(n/1024) 个兄弟，仍然 O(log n)，但内部节点总数降到 n/1024。

**与 P0-3 的 root digest 是两回事**：P0-3 的 `after_root` 是**文件树**的 Merkle（path+blob+mode 排序后拼），回答"工作区状态是什么"；这里是**日志**的 Merkle，回答"这条事实在历史里的位置"。两者不要混用同一个根。

---

## 4. 具体形状（若现在就要做最小版）

不建全树，只建**checkpoint 链 + 可分叉验证**：

```sql
-- 每 N 条（N=1024）写一条 checkpoint
checkpoint(
  seq_lo, seq_hi,          -- 覆盖的 forward 区间
  batch_root,              -- 该批 forward 的 MTH，按 RFC 9162 公式
  prev_checkpoint_digest,  -- 指向上一 checkpoint，形成链
  created_tick,
  signature                -- 可选，Ed25519，本地密钥
)
```

- 单条验证：定位所属 checkpoint → 用 batch 内路径证明 `forward_i` 到 `batch_root` → 用 checkpoint 链确认 `batch_root` 未被改。成本 O(log N_batch)，与本批大小相关，与总日志无关。
- 审计收据上打印 `(seq, digest, batch_root, checkpoint_digest)`，对方离线即可验。
- 这条路线用 20 行哈希代码换来"外部可验"，且不影响现有 append 路径。

---

## 5. 不要抄什么

- **不要抄 CT 的分布式基础设施**：多个 log operator、gossip、SCT（signed certificate timestamp）分发、monitor 生态。那是为"互不信任的 CA 与浏览器"设计的，我们只有一个写入方。
- **不要抄 Trillian 的存储层**：它把 Merkle 树铺进 MySQL/对象存储，为的是水平扩展。单机 SQLite 直接存 batch_root 就够。
- **不要自创 Merkle 变体**（比如省掉 `0x00`/`0x01` 域分离、用排序后的叶子）。域名分离是防第二原像的必要条件。
- **不要把文件树 Merkle 和日志 Merkle 合成一个根**。合成后无法单独回答"状态是什么"或"这条在历史哪里"。
- **不要为了 Merkle 而放弃 append-only 的物理日志**。P0-3 已定"一条不删"，Merkle 作为叠加的索引存在。

---

## 6. 没有共识 / 需自定的部分

- **单机工具是否需要可验证日志**：业界没有先例可援引。Git 用哈希链（Merkle DAG，按内容寻址），etcd 用链式哈希 + Raft 日志截断，两者都没有对外的 transparency log。我们是"带审计的本地 agent"，落在中间的空白地带。
- **checkpoint 间隔 N**：没有标准。RFC 6962/9162 不规定；实际系统取 2 的幂以便计算。建议先取 1024，用实测校验耗时调。
- **是否签名**：CT 的 STH 必须签名，因为跨组织。单机场景签名只防"本机其他进程伪造日志"，若威胁模型不含这个，可以不签；若要防，Ed25519 的密钥与 P1-9 的令牌体系分开管理。

---

## 7. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| RFC 9162 §2.1.1 | MTH 定义：`MTH({d[0]}) = HASH(0x00 \|\| d[0])`，`MTH(D_n) = HASH(0x01 \|\| MTH(D[0:k]) \|\| MTH(D[k:n]))`，`k` 为小于 n 的最大 2 的幂 | https://www.rfc-editor.org/rfc/rfc9162.html |
| RFC 9162 §2.1.3 | "A Merkle inclusion proof for a leaf in a Merkle Tree is the shortest list of additional nodes in the Merkle Tree required to compute the Merkle Tree Hash for that tree" | 同上 |
| RFC 9162 §2.1.4 | 一致性证明：证明两个 STH 之间日志只追加 | 同上 |
| DSSE protocol | 信封结构 `{payloadType, payload, signatures}`，签名前对 `PAE(payloadType, payload)` 做签名，域名分离防跨协议重放 | https://github.com/secure-systems-lab/dsse/blob/master/protocol.md |
| Git `git-hash-object` | 内容按 `"blob <len>\0" + content` 哈希，与路径无关（P0-3 的 blob 寻址依据） | https://git-scm.com/docs/git-hash-object |

---

## 8. 判据自检

brief 要求：给"日志升级 Merkle 的代价 vs 收益"，并回答"离线审计单个事实"是否需要 Merkle。

- 代价 vs 收益：§1 的对比表，追加 O(1)→O(log n)，单条证明 32MB→640B（1M 条量级）。
- 是否需要：§0 与 §2 —— **现在不需要**，因为验证发生在同机、哈希链已满足"不信任上帝视角"；需要的是"外部只拿一条"的场景。
- 触发条件：§3 的四条，可判定、可实测。
- 升级形状：§4 的 checkpoint 表 + RFC 9162 公式，20 行哈希代码量级。
- 明确"不要抄"：§5 五条。
