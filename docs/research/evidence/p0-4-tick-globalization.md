# P0-4 拍号全局化（HLC / ULID / UUIDv7）

检索日期：2026-11-03。来源：RFC 9562（UUIDv7）、ULID 规范、CockroachDB HLC 源码、RFC 5905（NTP）、Python 3.11/3.13 文档，全部一手。

---

## 0. 结论

**拍号存成 `(wall_ms, logical)` 二元组，落库、单调、随写事务分配；对外渲染成 UUIDv7（12 位计数器）。**

四条支撑事实：

1. RFC 9562 §6.1 明确要求实现处理"the system clock to move backward due to either manual adjustment or corrections from a time synchronization protocol"，
   也就是说**时钟回退是规范预期内的正常事件**，应用必须自己定义行为。
2. NTP 在偏差超过 step threshold（默认 `STEPT` = 125 ms，RFC 5905）时**直接把时钟拨过去**，
   一次拨动就可能让 `time.time()` 倒退上百毫秒。这是"回退必然发生"的一手依据。
3. 目标环境是 Python 3.11 + Windows：Python 文档写明 `time.time()` 在 **3.13** 才改用 `GetSystemTimePreciseAsFileTime()`（<1 µs），
   3.11 用的是 `GetSystemTimeAsFileTime`，粗粒度。**同一毫秒内多次写入是常态**，计数器是硬需求。
4. HLC 的实现逻辑就是我们要的那十行：物理时钟前进则 `(now, 0)`，否则 `(last.wall, last.logical+1)`
   （CockroachDB `NowAsClockTimestamp`：`if timestamp.WallTime >= physicalClock { Logical++ } else { WallTime = physicalClock; Logical = 0 }`）。

---

## 1. 为什么要"全局"

现状里拍号来自单次会话内的计数，多个入口（CLI、GUI、后台任务）各自产生拍号就会撞号，
且无法回答"这两条记录谁先发生"。全局化的目标只有三条：

- **全序**：任意两条记录可比，且顺序稳定（重放时得到同一顺序）
- **接近真实时间**：人能读懂 `12:41:02`，且跨重启仍然递增
- **可验证**：能从记录本身检查单调性，不需要信任写入方

（因果序由 `prev` 哈希链和 `action_id` 承担；拍号只负责时间序。两者的关系见 §6。）

---

## 2. 数据形状

```sql
-- state/meta.db
CREATE TABLE clock (
  id          INTEGER PRIMARY KEY CHECK (id = 1),  -- 单行
  wall_ms     INTEGER NOT NULL,   -- 上次分配的最大物理毫秒
  logical     INTEGER NOT NULL,   -- 同一 wall_ms 内的计数
  tick_id     TEXT    NOT NULL,   -- 上次分配的 UUIDv7 字符串
  updated_at  TEXT    NOT NULL
);

-- forward.jsonl 里每行带：
--   tick: { "wall_ms": 1762256462310, "logical": 7, "id": "019a2c..." }
```

约束：`(wall_ms, logical)` 严格单调递增；`logical` 只在 `wall_ms` 不变时增长，`wall_ms` 增长时归零。

---

## 3. 分配器（单机版 HLC）

```python
TOL_MS      = 2_000        # 容忍的时钟回退（覆盖 NTP 步进）
HARD_STOP_MS = 300_000     # 超过则拒绝写入，等待人工确认

def next_tick(now_ms: int) -> tuple[int, int]:
    wall_ms, logical = read_clock()              # 同一事务内
    if now_ms > wall_ms:
        new = (now_ms, 0)
    else:
        new = (wall_ms, logical + 1)             # 物理钟没前进：逻辑钟走

    regress = new[0] - now_ms
    if regress > HARD_STOP_MS:
        raise ClockRegressed(regress)            # 不写、不回拨、等人处理
    if regress > TOL_MS:
        log_warning("clock regressed %d ms", regress)

    write_clock(new)                             # 与 forward append 同事务
    return new
```

要点：

- **读取、比较、写回必须在同一个事务里**（SQLite `BEGIN IMMEDIATE`），否则两个进程会拿到同一个拍号。
  SQLite 的写者本来就串行化，这是单机环境下最便宜的全序保证。
- **高水位只增不减**：`clock.wall_ms` 一旦被推到某个值，即使系统钟回退也不下降。
  代价是时钟回退期间新记录的 `wall_ms` 会"超前"于真实时间——这比"拍号倒流"可接受得多。
- `HARD_STOP_MS` 的意义是防止一次严重回退（例如手动改表、虚拟机恢复快照）把高水位永久钉在错误值上。
  这是**主动失败**，符合系统"每个动作显式"的原则。
- 若确实要在时钟错乱时继续，走一条显式指令（例如 `clock.advance{to}`），它本身进日志、有逆指令，把放宽这件事留成可审计的一次动作。

---

## 4. 三位候选的取舍

| | 结构 | 单调性保证 | 适合我们吗 |
|---|---|---|---|
| **UUIDv7**（RFC 9562） | 48 位 ms + 4 位版本 + 12 位 rand_a + 62 位 rand_b | 规范 §6.2 给出三种做法：Method 1 固定位计数器（计数器紧接时间戳）、Method 2 单调随机、Method 3 更高时钟精度；并明确"在单节点上确保时间戳先递增即可" | **采用**。标准文本稳定，计数器方案有明文规定 |
| **ULID** | 48 位 ms + 80 位随机，Crockford Base32 | 规范写明"**Within the same millisecond, sort order is not guaranteed**"，需显式用 `monotonicFactory()`；溢出时抛错 | 可用，但同毫秒排序要额外约定 |
| **纯 HLC（wall+logical 裸结构）** | 两个整数 | 强，且多节点因果 | 逻辑照抄，存储照抄；无需它的多节点部分 |

**结论：把 HLC 的 `(wall, logical)` 当存储与判断依据，把 UUIDv7 当对外标识符。**
两者不冲突：`wall_ms` 直接填进 48 位时间戳，`logical` 填进 12 位 rand_a（Method 1），其余位随机。

```python
def to_uuid_v7(wall_ms: int, logical: int) -> str:
    rand_a = logical & 0xFFF                  # 12 位计数器
    rand_b = secrets.randbits(62)
    v = (wall_ms & ((1 << 48) - 1)) << 80
    v |= 0x7 << 76                            # 版本 7
    v |= rand_a << 64
    v |= 0b10 << 62                           # RFC 4122 变体
    v |= rand_b
    return str(uuid.UUID(int=v))
```

计数器容量与溢出：12 位 = 每毫秒 4096 个。超过时把 `wall_ms + 1, logical = 0`（推进拍号），
仍然单调，且偏离真实时间最多 1 ms。这个上限在本地工具里不会被触及（4096 次写/毫秒）。

---

## 5. 时间源

| 用途 | 用什么 | 理由 |
|---|---|---|
| 拍号物理分量 | `time.time_ns() // 1_000_000` | 需要"人能读懂的时间"，可以回退，回退由分配器兜住 |
| 超时、重试退避 | `time.monotonic()` | 重启归零，**不能**用于拍号 |
| 顺序判断 | 只用 `(wall_ms, logical)` + `seq` | 不直接比较 `time.time()` 的浮点值 |

`time.time()` 在 Windows/Python 3.11 上粒度粗，这是**计数器存在的理由**，也是"不要假设两次调用得到不同时间值"的理由。

---

## 6. 拍号与 seq、action_id 的分工

| 字段 | 唯一性 | 单调性 | 作用 |
|---|---|---|---|
| `tick` | 唯一（`unique(wall_ms, logical)`） | 严格递增 | 时间序、跨进程统一、审计可读 |
| `seq` | 唯一 | 严格递增 | 哈希链顺序（P0-3），重放的物理顺序 |
| `action_id` | 唯一 | 无 | 幂等键，重试去重 |
| `prev` | — | — | 因果链，验证未被篡改 |

一批动作共享一个拍号是允许的（`tick` 相同，`seq` 不同）；排序规则固定为 `(wall_ms, logical, seq)`。
这一条必须写进 §6 的读接口，否则调用方会各自发明排序。

---

## 7. 可执行校验

```python
def verify_tick_order(records):
    prev = (0, 0)
    for r in records:                       # 已按 seq 排序
        cur = (r.tick.wall_ms, r.tick.logical)
        assert cur > prev, f"non-monotonic tick at seq={r.seq}: {prev} -> {cur}"
        assert uuid_version(r.tick.id) == 7
        assert decode_wall_ms(r.tick.id) == r.tick.wall_ms
        prev = cur
```

三条独立断言：拍号单调、`id` 是 v7、`id` 内嵌时间与存储值一致。
第三条能抓出"渲染函数写错"这一整类 bug。

---

## 8. 不要抄什么

- **UUIDv1 / v6 的 `node` 字段**：写 MAC 地址，等于把硬件标识写进每一条记录（RFC 9562 §5.6 也讨论了这个隐私问题）。
- **UUIDv1 / v6 的 `clock_seq`**：14 位、仅在时钟回退时变，容量远小于我们需要的每毫秒计数。
- **CockroachDB 的 `MaxOffset` 租约与 `ToleratedOffset` 自终止**：那是多节点线性一致读的前提，单机没有节点间偏移，
  自终止（`logger.Fatalf`）对一个本地工具来说代价过大，我们要的是"拒绝本次写入 + 给出处理指令"。
- **ULID 的普通生成器**：规范明说同毫秒不保证顺序，必须用 `monotonicFactory`；
  直接照抄示例会得到一个"看起来有序、实际可能乱序"的 ID。
- **ULID 溢出即抛异常的行为**：我们在溢出时推进 `wall_ms`，让写入继续；抛错会把"高频写入"变成"服务不可用"。
- **用 `time.monotonic()` 当拍号**：重启归零，直接破坏全序。

---

## 9. 没有共识 / 需自定的部分

- **HLC 还是 UUIDv7**：分布式系统选 HLC 是为了因果与有界偏移；单机单写者只需要"物理时间 + 计数器"。
  两者在单机上的行为等价，差别只在是否保留跨节点能力。我们的做法是存 HLC 形状、用 UUIDv7 编码，代价接近零。
- **回退容忍阈值没有标准**：NTP 的 125 ms 是**时钟disciplining**的步进阈值，不能直接当应用容忍度。
  应用侧该容忍多少、超了怎么办，RFC 9562 只说"implementations need to determine how to handle such cases"。
  本文给的 2 s / 5 min 是工程取值，必须有配置文件与日志，不能散落在代码里。
- **"高水位超前"是否可接受**：没有权威结论。本文选"可接受"，因为它保住了全序；
  代价是这段时间的 `wall_ms` 会超前真实时间，所以 UI 必须显示"时钟异常"状态，避免用户误读时间线。

---

## 10. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| RFC 9562 · UUIDv7 | §6.1 时钟回退必须由实现决定行为；§6.2 Method 1 固定位计数器紧接时间戳、Method 2 单调随机、单节点"确保时间戳先递增"；48 位 Unix 毫秒 | https://www.rfc-editor.org/rfc/rfc9562.txt |
| ULID 规范 | 48 位 ms + 80 位随机；"Within the same millisecond, sort order is not guaranteed"；`monotonicFactory` 同毫秒 LSB 加一（带进位）；>2^80 抛错 | https://github.com/ulid/spec |
| CockroachDB `pkg/util/hlc/hlc.go` | `NowAsClockTimestamp`：墙钟不前进则 `Logical++`，前进则重置为 0；`maxOffset`；回退超过 `maxOffset/10` 记 warning；前跳超容忍度 `Fatalf` | https://github.com/cockroachdb/cockroach/blob/master/pkg/util/hlc/hlc.go |
| RFC 5905 · NTPv4 | `STEPT` 默认 125 ms；偏差超过即 step 时钟，并重置所有 peer 关联 | https://www.rfc-editor.org/rfc/rfc5905.txt |
| Python 3 文档 · `time` | "Changed in version 3.13: On Windows, calls `GetSystemTimePreciseAsFileTime()` instead of `GetSystemTimeAsFileTime()`" | https://docs.python.org/3/library/time.html |
| Microsoft Learn · `GetSystemTimePreciseAsFileTime` | "highest possible level of precision (<1us)" | https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getsystemtimepreciseasfiletime |

---

## 11. 判据自检

brief 要求：`state/meta.db` 里该存什么、怎么保证单调、时钟回退怎么办；HLC、ULID、UUIDv7 三者的取舍。

- 存什么：§2，`clock` 表单行 `(wall_ms, logical, tick_id, updated_at)`，forward 每行带同一三元组。
- 怎么保证单调：§3 分配器 + §3 的"读改写同事务" + §5 不用 `monotonic()` 做拍号 + §7 的校验断言。
- 时钟回退：§3 高水位只增、2 s 容忍、5 min 硬停、显式 `clock.advance` 指令；依据是 RFC 9562 §6.1 与 RFC 5905 的 125 ms step。
- 三者取舍：§4 表格与结论（HLC 形状 + UUIDv7 编码），并列出各自不该抄的部分（§8）。
