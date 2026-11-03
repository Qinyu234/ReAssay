# P2-11 幂等键与去重

检索日期：2026-11-03。来源：Stripe 官方文档 Idempotent requests（一手）、IETF draft-ietf-httpapi-idempotency-key-header（二手参考），以及 RFC 9562（UUIDv7）。

---

## 0. 结论

**幂等键是"客户端声明的重试意图"，去重表存的是"这次请求的指纹 + 当时的结果"。同键同指纹 → 原样返回旧结果；同键异指纹 → 报错；同键且原请求还在跑 → 报错要求重试。**

三个细节照抄 Stripe，因为它们是被生产验证过的：

1. **键由客户端生成**，服务端只校验不解释。建议高熵随机串（UUIDv4 或等价），**≤255 字符**，**不要用敏感数据**（邮箱、身份证号）当键。
2. **服务端要比对参数**："The idempotency layer compares incoming parameters to those of the original request and **errors if they're not the same** to prevent accidental misuse."
3. **只在开始执行之后才保存结果**："we save results only after the execution of an endpoint begins. If incoming parameters fail validation, or the request conflicts with another request that's executing concurrently, **we don't save the idempotent result** because no API endpoint initiates the execution. You can retry these requests."

第 3 条是最容易做错的地方：校验失败和并发冲突不落库，于是重试是安全的；如果把它们也存成"结果"，客户端就永远卡在第一次的失败上。

---

## 1. 我们的键与 Stripe 的差异

| 维度 | Stripe | 我们 |
|---|---|---|
| 键来源 | 客户端 UUIDv4 | 客户端可传；不传则由服务端生成 |
| 键的语义 | 纯随机，无业务含义 | 不传时用 `action_id`（P0-3 的 ULID/UUIDv7），天然有序 |
| 保留期 | v1：≥24 小时后可 prune，prune 后同键=新请求 | **保留期可配置，到期不删行、只写 `released` 事件**（append-only 约束） |
| 参数比对 | 是，不一致报错 | 是，比对 `request_digest` |
| 失败结果 | 执行开始后的失败也保存 | 同 |

**为什么不删行**：项目约束是"状态只追加不删"。Stripe 的 prune 语义用"释放事件"表达即可：`released_tick` 之后同键的请求被视为新请求，但历史仍在，审计能查到"这个键被用过两次"。

保留期建议 7 天（可配置）。Stripe 的 24h 是为公网重试窗口设计的；本地工具的"人点重试"窗口更长，7 天覆盖跨周末的排查。

---

## 2. 表结构

```sql
idempotency (
  key             TEXT PRIMARY KEY,   -- 客户端提供或服务端生成，≤255
  request_digest  BLOB NOT NULL,      -- canonical(request) 的 SHA-256
  action_id       TEXT NOT NULL,      -- 首次执行产生的动作 id
  status          TEXT NOT NULL,      -- in_flight | completed | failed | released
  response_digest BLOB,               -- completed/failed 时填，指向结果 blob
  response_kind   TEXT,               -- ok | error | denied
  created_tick    INTEGER NOT NULL,
  updated_tick    INTEGER NOT NULL,
  released_tick   INTEGER,
  released_reason TEXT
);
CREATE INDEX idem_tick ON idempotency(updated_tick);
```

- `status='in_flight'` 是并发保护的核心：插入用 `INSERT ... ON CONFLICT DO NOTHING`，插入成功者获得执行权。
- `response_digest` 指向内容寻址的 blob（P0-3），所以响应体不进这张表，表保持定长。
- `error/denied` 也要存，因为 P0-1 的审批拒绝是一条合法结果，重试应当拿到同一个拒绝。

---

## 3. 决策表（照抄这张，实现最不容易错）

| 键状态 | request_digest | 已过 released_tick | 动作 |
|---|---|---|---|
| 不存在 | — | — | 插入 `in_flight`，执行 |
| in_flight | 相同 | 否 | **409 `idempotent_in_flight`**，要求客户端重试（Stripe 的行为） |
| in_flight | 不同 | 否 | **409 `idempotent_conflict`** |
| completed/failed | 相同 | 否 | **200/原状态码 + 原响应**（`Idempotent-Replayed: true`） |
| completed/failed | 不同 | 否 | **409 `idempotent_conflict`**，附 `original_action_id` 供排查 |
| released | 任意 | 是 | 视为新请求，覆盖写 `in_flight`，旧记录不改（保留历史） |
| 任意 | 参数校验失败 | — | **不落库**，直接返回校验错误 |

两个 409 要区分：`in_flight` 是"等一会再来"，`conflict` 是"你搞错了键"。合并成一个会让客户端无法自动重试。

---

## 4. 指纹怎么算

```
request_digest = SHA-256(canonical_json({
  action_kind,
  target_paths,        -- 规范化后的绝对路径，排序
  argv,                -- 数组，保留顺序
  input_blob_digests,  -- 内容寻址引用
  preconditions        -- 例如 before_root（P0-3）
}))
```

要点：
- 用 P0-3 的 canonical 编码，保证"同一条命令"在任何进程里算出同一个指纹。
- 时间戳、请求 id、trace id **不进指纹**，否则重试永远不匹配。
- 指纹算之前先做路径规范化（去 `..`、大小写策略按卷），否则 `a/../b` 和 `b` 会被当成两条命令。

---

## 5. 与动作日志的关系

幂等表是**执行前的闸门**，forward 日志是**执行后的事实**。两者用 `action_id` 关联：

```
幂等命中 → 直接取 response_digest，不产生新 forward
幂等未命中 → 执行 → 写 forward → 回填 idempotency.response_digest（同事务）
```

回填必须与 forward 写入在同一个事务里（SQLite `BEGIN IMMEDIATE`），否则崩溃会留下"动作做了但幂等表还是 in_flight"，重试时被判并发冲突，客户端只能等超时。加一个后台清扫：`in_flight` 且 `updated_tick` 超过 5 分钟 → 落到 `failed` 并注明 `orphaned`，让重试能推进。这个清扫本身要记一条事件。

---

## 6. 不要抄什么

- **不要抄"用业务主键当幂等键"**。Stripe 明确说别用敏感数据；业务主键还会让"同一笔业务的两次不同操作"被误合并。
- **不要抄 GET/DELETE 上的幂等头**。这两个方法本身幂等，加上去只增加状态；Stripe 的幂等层只覆盖写操作。
- **不要抄"失败也一律缓存"的变体**。校验失败/并发冲突必须不落库（§0 第 3 条），否则客户端失去重试能力。
- **不要抄 UUIDv4 作为唯一方案**。我们已经有了单调 tick 与 UUIDv7（P0-4），服务端生成键时直接复用，省掉一次随机数；客户端键仍接受任意高熵串。
- **不要把幂等键的保留期做成"到期删行"**。项目约束是只追加；用 `released_tick` 表达失效。

---

## 7. 没有共识 / 需自定的部分

- **保留期长度**：Stripe 24h、各网关从 1h 到 7 天都有，没有统一标准。建议 7 天并可配置，用真实"用户重试点"数据调。
- **`in_flight` 的孤儿判定窗口**：Stripe 用"请求冲突"而不给具体超时。5 分钟是我们按本地动作最长执行时间（P1-5 的 timeout）取的，需要与 P1-5 的默认超时对齐。
- **幂等键与审批的关系**：审批可能挂起数小时，此时 `in_flight` 是否超时？建议**审批挂起期间不超时**，用 `approval_id` 关联，`updated_tick` 在每次状态变化时刷新。这点业界没有明确做法。

---

## 8. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| Stripe · Idempotent requests | 键由客户端生成；建议 V4 UUID 或高熵串；≤255 字符；避免敏感数据；v1 在 ≥24h 后可 prune，prune 后同键=新请求；比对参数不一致即报错；只在端点开始执行后保存结果；校验失败或并发冲突时不保存 | https://docs.stripe.com/api/idempotent_requests |
| Stripe · Error codes（idempotency） | 重试语义与 `409` 的行为说明 | https://docs.stripe.com/error-low-level#idempotency |
| RFC 9562 | UUIDv7 结构（48 位毫秒时间 + 版本 + 随机），用于服务端生成有序键 | https://www.rfc-editor.org/rfc/rfc9562.html |
| IETF draft-ietf-httpapi-idempotency-key-header | 幂等键头的通用化提案（状态：草案），可参考字段命名 | https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/ |

---

## 9. 判据自检

brief 要求：给幂等键的表结构 + 去重逻辑，含"同键不同参数怎么办"。

- 表结构：§2，六个状态字段，响应体走 blob 引用。
- 去重逻辑：§3 的决策表，覆盖七种组合。
- 同键不同参数：**409 `idempotent_conflict`**，附原 `action_id`；依据是 Stripe 的 "errors if they're not the same"。
- 附带回答的两个易错点：校验失败/并发冲突不落库（§0 第 3 条），孤儿 `in_flight` 的清扫（§5）。
- 明确"不要抄"：§6 五条。
