# P2-15 Windows 文件监控：现有实现对照

检索日期：2026-11-03。来源：Microsoft Learn `ReadDirectoryChangesW` 与 `USN Journal`（Change Journal Records）文档、.NET `FileSystemWatcher.InternalBufferSize` 文档，全部一手。

---

## 0. 结论

**监控的定位是提示；事实只来自读内容算出的摘要。** 两条官方文档各给了一条硬约束，合起来决定了架构：

1. `ReadDirectoryChangesW`：**缓冲区溢出时仍返回 TRUE**，但整块内容被丢弃、`lpBytesReturned = 0`。
   > "If the buffer overflows, ReadDirectoryChangesW will still return true, but the entire contents of the buffer are discarded and the lpBytesReturned parameter will be zero, which indicates that your buffer was too small to hold all of the changes that occurred."

   注意那句 "still return true"：只看返回值会以为成功了，然后**静默丢掉一批事件**。

2. USN 变更日志：**只记"发生过变更 + 原因"，不足以还原内容**，且**同一文件的多处变更会被合并**。
   > "The change journal logs only the fact of a change to a file and the reason for the change... It does not record enough information to allow reversing the change. In addition, multiple changes to the same file may result in only one reason flag being added to the current record."

   还有一条更要命的：
   > "several write operations with no intervening close and reopen operations result in only one change record with the reason flag USN_REASON_DATA_OVERWRITE set."

**所以增量读的正确姿势是：事件只用来触发"对受影响路径重新计算内容摘要"，中间态一律视为不可观测。** 我们的状态本来就按内容哈希寻址（P0-3 的 blob），这条正好吻合：不需要从事件重建内容，只需要内容算出后比对摘要。

---

## 1. `ReadDirectoryChangesW` 的三个坑

### 1.1 缓冲区生命周期

> "The buffer is associated with the directory handle until it is closed and its size does not change during its lifetime."

- 缓冲区在**第一次调用时分配**，之后不能改大小，除非关掉句柄重开。
- 因此"发现溢出就加大缓冲区"必须伴随**重开句柄**，而重开期间的事件会丢。正确做法是：溢出 → 重开 + 全量重扫。

### 1.2 溢出语义（上面已引）

处理方式只有一种可靠：**溢出后放弃这一批事件，改为对监控根做一次全量扫描并重算摘要**。任何"尽量从部分事件恢复"的尝试都会得到一个自洽但错误的状态。

### 1.3 同步/异步与线程

- 同步模式下 `ReadDirectoryChangesW` 会阻塞到有事件；异步模式用 `OVERLAPPED` + 完成端口。
- 单线程同步等待会让整个进程无法响应取消；建议用一个专用线程 + 可关闭的句柄（`CancelIoEx` 打断阻塞）。

---

## 2. USN 变更日志的四个坑

### 2.1 记录会被删

> "New records are appended to the end of the stream. The NTFS file system may delete old records to conserve space. If needed records have been deleted, the indexing service recovers by re-indexing the volume, as it does when no change journal exists."

- 日志大小可由管理员配置；磁盘压力大时旧记录被回收。
- 官方给出的恢复策略就是**重扫卷**——这正是我们应该采用的兜底。

### 2.2 变更被合并

官方例子（照抄，这是理解合并语义最好的材料）：

```
操作顺序：写入 → 设置时间戳 → 再次写入 → 截断 → 关闭
结果：前四步只产生 1 条记录（USN_REASON_DATA_OVERWRITE | BASIC_INFO_CHANGE | DATA_TRUNCATION），
      关闭时再产生 1 条记录（上述标志 | USN_REASON_CLOSE）
```

含义：
- **中间态完全不可观测**。第三次写入时"NTFS file system does not write a new record"。
- 顺序信息丢失：最终记录的多个 reason flag **不表示先后**。
- 我们因此**不能**把 USN 记录映射成"动作流"，只能映射成"这些路径脏了"。

### 2.3 需要 (JournalID, NextUSN) 双游标

- 每个卷的日志有一个 Journal ID；日志被删除重建后 ID 改变，旧 USN 失效。
- 持久化 `(volume, journal_id, next_usn)`；启动时校验 journal_id，不一致 → **全量重扫**。
- `next_usn` 只在成功处理完一批后推进，且要**先写状态后推进**（否则崩溃会漏批）。

### 2.4 权限

- 读 USN 需要卷句柄，通常需要管理员权限；`FSCTL_READ_USN_JOURNAL` 对普通用户不可用。
- 这决定了 USN 只能是"增强通道"，主通道仍是 `ReadDirectoryChangesW`（普通权限可用）。

---

## 3. `FileSystemWatcher` 与 USN 的可靠性对比

| 维度 | ReadDirectoryChangesW / FileSystemWatcher | USN 变更日志 |
|---|---|---|
| 进程退出期间的变化 | **丢失**（事件不持久化） | **保留**（只要记录没被删） |
| 缓冲区溢出 | 丢整批（见 §1.2） | 不适用（按 USN 范围读，读不完就分批） |
| 权限 | 普通用户 | 通常需要管理员 |
| 内容 | 只有路径与动作类型 | 只有路径、原因、USN；**不含内容** |
| 合并 | 不合并，但可能丢 | **合并**，中间态不可见（§2.2） |
| 顺序 | 大致有序 | 同文件内**无顺序保证** |

.NET 的 `FileSystemWatcher` 在文档层面暴露了同样的失效模式：

> "If there are many changes in a short time, the buffer can overflow. This causes the component to lose track of changes in the directory, and it will only provide blanket notification."

并且它的缓冲区上限是 64KB、下限 4KB，且是**不可换页内存**：

> "You can set the buffer to 4 KB or larger, but it must not exceed 64 KB... increasing buffer size is expensive, because it comes from non-paged memory that cannot be swapped out to disk."

结论：`FileSystemWatcher` 省去了自己管句柄与 `OVERLAPPED` 的麻烦，但**溢出时同样只能全量重扫**；把它当作"事件生成器"。

---

## 4. 落地形状

### 4.1 三通道

```
通道 A（主）：ReadDirectoryChangesW，普通权限，实时、可能丢
通道 B（补）：USN Journal，管理员权限，进程停机期间可补读、可能被回收
通道 C（兜底）：定时全量重扫 + 启动时全量重扫
```

三条通道的输出**统一成同一个事件**：`path 脏了`。后续一律走"读内容 → 算摘要 → 与上次比对 → 产生事实"。

```python
@dataclass
class DirtyHint:
    path: str
    source: str      # "rdcw" | "usn" | "rescan"
    raw_reason: int  # 仅用于日志，不参与判定
    batch_id: str    # 同一批提示共享，便于去重
```

### 4.2 游标状态

```sql
watch_state (
  root          TEXT PRIMARY KEY,   -- 监控根（realpath 规范化后）
  volume        TEXT NOT NULL,
  journal_id    INTEGER,            -- USN 通道用；NULL 表示未启用
  next_usn      INTEGER,            -- 已处理到的 USN
  last_scan_tick INTEGER NOT NULL,  -- 上次全量扫描
  overflow_count INTEGER NOT NULL DEFAULT 0,
  last_overflow_tick INTEGER
);
```

启动流程：

```
1. 打开卷句柄，读 Journal ID
2. 若 watch_state.journal_id 存在且 != 当前 → 全量重扫，写新 journal_id，next_usn=当前
3. 否则从 next_usn 读一批（限制条数与字节数），转成 DirtyHint
4. 处理完一批，写 next_usn（先写后提交摘要，崩溃时宁可重读）
5. 启动 RDCW 线程，进入实时模式
6. 任一批处理耗时超阈值 / overflow 计数增长 → 触发全量重扫
```

### 4.3 去抖

同一个文件在 200ms 内被写 50 次，会产生大量重复摘要计算。去抖策略：

- 按 `path` 聚合，**最后一次事件后静默 150ms** 才处理（经典 debounce）。
- 长写（文件持续增长）要设**最大等待**（如 2s），否则永远等不到静默。
- 去抖只影响"何时算摘要"，不影响"是否算"；退出前必须 flush 所有待处理路径。

---

## 5. 与"每个动作都有逆指令"的关系

监控与事实链是两条独立的路：

- **监控**回答"工作区现在是什么样"，可能有延迟、可能漏（靠重扫兜底）。
- **动作日志**回答"谁做了什么"，由执行器同步写入，不依赖监控。
- 两者在校验点对账：`after_root`（P0-3）与监控算出的摘要应当一致；不一致说明有**绕过执行器的外部修改**，这正是监控存在的价值——发现"没走我们的路"的变更。

**这条对账是必须的**：如果只信动作日志，用户用记事本改文件就完全不可见；如果只信监控，就失去了因果与逆指令。

---

## 6. 不要抄什么

- **不要抄"从 USN 记录重建内容"**。文档明说 "does not record enough information to allow reversing the change"；做这件事只能靠额外维护影子副本，成本远高于"读内容算哈希"。
- **不要抄"溢出后调大缓冲区继续"**。缓冲区大小在句柄生命周期内固定（§1.1），调大必须重开，期间丢事件；正确动作是全量重扫。
- **不要抄"把 USN reason flag 当动作类型"**。合并后的 flag 无顺序（§2.2），据此推断"先写后截断"是错的。
- **不要抄"只靠 FileSystemWatcher 保证不丢"**。它的文档自己就承认会 "lose track of changes"；必须有重扫兜底。
- **不要抄"用时间戳判断是否变化"**。时间戳精度与时钟回拨都会骗人；唯一可信的判据是内容摘要。

---

## 7. 没有共识 / 需自定的部分

- **去抖参数**：150ms 静默 / 2s 上限是经验值，没有官方推荐；需要用真实编辑行为（IDE 保存、`git checkout` 批量写）调。
- **全量重扫的频率**：定时重扫的间隔没有标准；建议默认关闭定时重扫，只在"溢出 / journal 失效 / 启动"时触发，避免大目录下的持续 I/O。
- **是否启用 USN 通道**：需要管理员权限，而本地工具通常以普通用户运行。建议做成可选：检测到有权限就启用，否则只用 RDCW + 重扫。
- **大目录的扫描成本**：没有通用解；可参考 git 的 index 思路（只 stat 变化的目录 mtime），但这会把"监控"变成"另一套索引系统"，超出当前范围。
- **网络盘 / 非 NTFS**：`ReadDirectoryChangesW` 在 SMB 上语义不同、USN 不存在。建议明确只支持本地 NTFS，其余路径退化为定时重扫。

---

## 8. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| Microsoft Learn · ReadDirectoryChangesW | "The buffer is associated with the directory handle until it is closed and its size does not change during its lifetime"；溢出时 "will still return true, but the entire contents of the buffer are discarded and the lpBytesReturned parameter will be zero" | https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-readdirectorychangesw |
| Microsoft Learn · Change Journal Records | "logs only the fact of a change to a file and the reason for the change... does not record enough information to allow reversing the change"；多次写"result in only one change record"；"The NTFS file system may delete old records to conserve space"；无日志时"recovers by re-indexing the volume" | https://learn.microsoft.com/en-us/windows/win32/fileio/change-journal-records |
| Microsoft Learn · FileSystemWatcher.InternalBufferSize | 4KB–64KB 限制；"non-paged memory that cannot be swapped out to disk"；溢出时 "lose track of changes in the directory, and it will only provide blanket notification" | https://learn.microsoft.com/en-us/dotnet/api/system.io.filesystemwatcher.internalbuffersize |

---

## 9. 判据自检

brief 的要求是"核对公认的坑与增量读法"。

- 坑：§1（三个）、§2（四个），每条都有官方原文。
- 增量读法：§4.1 的三通道 + §4.2 的 `(journal_id, next_usn)` 游标 + 启动流程，可实施。
- 可靠性对比：§3 的表格，回答"FileSystemWatcher vs USN"。
- 与现有设计的关系：§5 明确"监控是提示、动作日志是事实、两者在 `after_root` 对账"。
- 明确"不要抄"：§6 五条，其中三条直接来自文档的否定性陈述。
