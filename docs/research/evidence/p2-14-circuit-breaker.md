# P2-14 失败熔断与打断时机

检索日期：2026-11-03。来源：Azure Architecture Center 的 Circuit Breaker 与 Retry 模式文档（一手）、Saga 模式（一手，见 P2-16）、本项目的 P1-5 进程终止机制。

---

## 0. 结论

**熔断器是一个三态状态机（closed / open / half-open），配两个计数器（连续失败、连续成功）和一个定时器；打断只发生在"动作边界"，即一次动作开始前或结束后，绝不在写操作中途。**

三态与阈值的定义直接照抄 Azure 文档，这是业界最接近"可抄的形状"的一版：

- **Closed**：请求放行，维护一个近期失败计数；失败一次加一；在给定时间窗内超过阈值 → 转 Open 并启动超时定时器。
- **Open**：拒绝请求，直接返回失败；定时器到期 → 转 Half-Open。
- **Half-Open**：放行**有限数量**的请求试探；全部成功 → 转 Closed 并清零失败计数；任一失败 → 回 Open 并重启定时器。

Azure 对 Half-Open 的设计意图写得很直白：

> "The Half-Open state helps prevent a recovering service from suddenly being flooded with requests. As a service recovers, it might be able to support a limited volume of requests until the recovery is complete."

这句话对我们同样成立：模型恢复后第一步就猛冲，会把刚恢复的上下文再次打崩。

---

## 1. 三个状态的必要性

两态（开/关）在"恢复判定"上会犯错：

- 只有 Open/Closed，到期就直接放行全部请求，等于赌"问题已经好了"。
- Half-Open 把"赌"变成"试探 K 次"，K 是一个可以调的常数（Azure 未给默认值，实践取 1–5）。

我们的场景里 K=1 往往就够：一次成功就恢复，一次失败就继续熔断。因为单机工具的动作粒度大（一次文件写入、一次命令执行），不像 RPC 那样需要大样本才能判断。

---

## 2. 对应到 agent 循环：三层熔断

单机 agent 的失败分三类不同的问题，需要三个独立的熔断器，**共享同一个状态机代码**。

### 2.1 工具级熔断（per-tool）

同一个工具在短窗口内连续失败，说明这个工具当前不可用（文件被锁、命令不存在、网络代理坏了）。

```sql
tool_breaker(
  tool_name      TEXT PRIMARY KEY,
  state          TEXT NOT NULL,      -- closed | open | half_open
  fail_count     INTEGER NOT NULL,   -- 连续失败数
  success_count  INTEGER NOT NULL,   -- half_open 期间的连续成功数
  opened_tick    INTEGER,            -- 进入 open 的 tick（P0-4）
  next_probe_tick INTEGER,           -- open 到期时间
  last_error_digest BLOB
);
```

- 阈值：`fail_threshold = 3`（连续三次同一工具失败）。
- 超时：`open_timeout = 60s`，退避可倍增（60 → 120 → 240，上限 10 分钟）。
- Half-Open 放行数：`probe_limit = 1`。
- **同一错误摘要连续出现**才计数；不同错误交替出现时只记录不熔断（通常是用户给的参数错）。

### 2.2 动作级循环检测（no-progress）

模型原地打转：重复同一个 `action_id`、反复读同一文件、同一命令反复失败但每次换措辞。这是策略层面的问题。

判据（都是代理指标，需要用真实数据校准）：

| 信号 | 阈值 | 动作 |
|---|---|---|
| 同一 `(tool, target, args_digest)` 在窗口内重复 | ≥ 3 次 | 注入提示"这个动作已经做过"，禁止再次执行 |
| 连续动作没有产生新的 blob（没有新内容） | ≥ 5 次 | 熔断该会话的写权限，转只读 |
| 同一 `error_digest` 连续出现 | ≥ 3 次 | 熔断该工具（同 §2.1） |
| 待审批项挂起超过 T | T = 30 分钟 | 会话转 `paused`，等人工（P0-1） |

### 2.3 会话预算（budget）

这是"硬熔断"，与失败无关，纯粹是资源上限。

```sql
session_budget(
  session_id     TEXT PRIMARY KEY,
  max_steps      INTEGER NOT NULL DEFAULT 200,
  max_wall_ms    INTEGER NOT NULL DEFAULT 3600000,
  max_tokens     INTEGER NOT NULL,
  max_cost_usd   REAL NOT NULL DEFAULT 5.0,
  used_steps     INTEGER NOT NULL DEFAULT 0,
  used_tokens    INTEGER NOT NULL DEFAULT 0,
  used_cost_usd  REAL NOT NULL DEFAULT 0,
  tripped_reason TEXT
);
```

预算只增不减，每次动作前检查；耗尽即 `tripped`，没有续期。

---

## 3. 打断时机：三个层次，一条铁律

| 层次 | 时机 | 手段 | 可逆性 |
|---|---|---|---|
| L1 动作前 | 解析完、`Popen` 前 | 拒绝执行，返回 `circuit_open` / `budget_exhausted` | 完全可逆（什么都没做） |
| L2 审批点 | 动作已构造、未执行 | 转入 `pending`（P0-1），等待人工 | 完全可逆 |
| L3 动作中 | 已开始执行 | 终止进程树（P1-5 的 Job Object `KILL_ON_JOB_CLOSE`）；文件写入走临时文件 + 原子重命名 | **可能留下半成品**，必须有逆指令或清理 |

铁律：**L3 只对"已经进入不可原子化阶段"的动作使用，且必须保证该动作有逆指令（P1-7）或写的是临时文件。** 对一个正在追加的 append-only 日志，终止会留下半条记录；所以日志写入必须先写完整 record 到临时文件、`fsync`、再原子 rename，或者用单次 `write()` 写一个小于 4KB 的完整 record（NTFS 上通常不撕裂，所以仍需校验和 + 启动时截断半条）。

**用户手动打断**（Ctrl+C / UI 上的停止）走同一条路径：设置一个 `cancel_token`，在**每个动作边界**检查；检查点之间的动作允许跑完。这样做的目的是避免在中途破坏状态。对长动作（超过 `interrupt_grace = 2s`）才升级到 L3 终止。

---

## 4. 伪代码

```python
def before_action(ctx, action):
    b = breakers.get(action.tool)
    if b.state == "open":
        if now_tick() >= b.next_probe_tick:
            b.transition("half_open")          # 允许试探
        else:
            return Deny("circuit_open", retry_at=b.next_probe_tick)

    if ctx.budget.exhausted():
        return Deny("budget_exhausted", reason=ctx.budget.tripped_reason)

    if ctx.loop_detected(action):
        return Deny("no_progress", hint="this action was already attempted")

    if ctx.cancel_requested:
        return Deny("cancelled")               # 动作边界，安全退出

    return Allow()

def after_action(ctx, action, result):
    b = breakers[action.tool]
    if result.ok:
        if b.state == "half_open":
            b.success_count += 1
            if b.success_count >= PROBE_LIMIT:
                b.transition("closed")
        b.fail_count = 0
    else:
        if b.state == "half_open":
            b.transition("open", timeout=backoff(b))   # 一次失败即回 open
        else:
            b.fail_count += 1
            if b.fail_count >= FAIL_THRESHOLD:
                b.transition("open", timeout=BASE_TIMEOUT)
```

状态转移只写三处：`open→half_open`（定时器）、`half_open→closed`（试探成功）、`half_open→open`（试探失败）。其余状态转移都是非法的，用断言钉住。

---

## 5. 与重试的关系（别把熔断做成重试风暴）

Azure 的 Retry 文档明确警告：

> "An aggressive retry policy with minimal delay between attempts, and a large number of retries, could further degrade a busy service that's running close to or at capacity."

以及幂等前提：

> "Consider whether the operation is idempotent. If so, it's inherently safe to retry. Otherwise, retries could cause the operation to be executed more than once, with unintended side effects."

我们的规则：
- 重试只发生在**幂等动作**上（P2-11 的幂等键覆盖）。
- 重试退避必须带随机抖动，否则多个子任务会同步重试。
- 熔断**优先于**重试：熔断打开时，连第一次重试都不发。
- 不重试的情形写死在代码里：`denied`（审批拒绝）、`validation_error`、`not_found`（路径不存在）、`circuit_open`。

---

## 6. 不要抄什么

- **不要抄"按服务实例熔断"**。那是微服务里每个下游实例一套的模型；我们只有一个本地执行器，按工具熔断即可，按 PID 熔断没有意义。
- **不要抄"Open 到期就全量放行"**。必须有 Half-Open 试探，否则恢复瞬间的流量会二次打崩。
- **不要抄"失败计数窗口"的复杂滑动实现**。连续失败计数（带一个"不同错误不计数"的过滤）就够；滑动窗口需要时间序列存储，收益不匹配。
- **不要在写操作中途打断**。这是 L3 铁律；宁可让动作跑完再报错，也不要在 append 中途 kill。
- **不要把预算耗尽做成"警告后继续"**。预算的意义是硬边界，软化的后果是永远撞不到边界。

---

## 7. 没有共识 / 需自定的部分

brief 已经点明："01 §8 第 2、3 条未定，且都标着'需要真实使用数据'。只有代理指标。" 以下是诚实的空白：

- **阈值全部是代理值**：`fail_threshold=3`、`open_timeout=60s`、无进展 5 次这些数字来自经验，没有一手来源支持。必须用 P2-13 的评测框架跑真实任务后校准；在拿到数据前，它们只应作为默认值并明确标注为"未校准"。
- **K（Half-Open 放行数）**：Azure 不给默认值，各实现从 1 到 5 都有，无共识。
- **取消的"宽限期"**：`interrupt_grace=2s` 是随手取的；真正需要的是实测"一个动作从收到取消到自然结束"的分布。
- **预算的三个维度是否能互换算**：token 超了但步骤没超，是否允许继续？没有通用做法；建议**任一维度耗尽即停**，因为预算的定位是护栏。
- **熔断后的恢复是否要人工确认**：自动化系统默认自动恢复（Half-Open）；本地工具涉及文件写入时，建议 `tripped_reason` 中包含不可逆动作的失败时，`open→half_open` 需要人工确认。这一点没有先例可抄。

---

## 8. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| Azure Architecture Center · Circuit Breaker pattern | Closed 状态"maintains a count of the number of recent failures"、"exceeds a specified threshold within a given time period" → Open 并启动定时器；Half-Open"request from the application is routed to the operation"、全部成功→Closed 并"failure counter is reset"、任一失败→回 Open 并重启定时器；"The Half-Open state helps prevent a recovering service from suddenly being flooded with requests" | https://learn.microsoft.com/en-us/azure/architecture/patterns/circuit-breaker |
| Azure Architecture Center · Retry pattern | "Consider whether the operation is idempotent. If so, it's inherently safe to retry. Otherwise, retries could cause the operation to be executed more than once, with unintended side effects"；激进重试策略"could further degrade a busy service" | https://learn.microsoft.com/en-us/azure/architecture/patterns/retry |
| Saga pattern（见 P2-16） | 补偿动作可能失败，需要重试或人工介入的终态 | https://microservices.io/patterns/data/saga.html |

---

## 9. 判据自检

brief 对 P2-14 的现状描述是"01 §8 第 2、3 条未定，且都标着'需要真实使用数据'。只有代理指标。"

- 状态机形状：§0 与 §4，三态 + 两个计数器 + 一个定时器，转移只有三条合法边。
- 三层熔断：§2，工具级 / 循环检测 / 预算，各自有表结构与阈值。
- 打断时机：§3 的三层表 + L3 铁律，回答了"什么时候能打断"。
- 重试与熔断的关系：§5，熔断优先、只对幂等动作重试、四类不重试。
- 诚实标注：§7 明确"阈值全部是代理值、无一手来源、需要真实数据校准"，没有把经验数字包装成结论。
