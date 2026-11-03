# 检索清单：还要查什么（2026-11-03）

**这份不是证据，是问题清单。**（2026-11-03：16 条已全部检索回来，见 [evidence/](evidence/README.md)；决定也记在那里。） 每条写清"卡在哪、要什么形状、够了的判据"；查回来的东西按
[README](README.md) 的规矩标**一手 / 二手 / 未验证**与日期，再进各自的证据文件。

---

## 怎么用

- **整份贴**给另一个窗口也行；想让回答更聚焦就按 P0 → P1 → P2 逐条贴。
- 每条末尾的「搜索词」是英文，可直接粘。
- 给回答者的要求（也请写进提示词）：

```text
背景：单机 Windows、本地回环、Python 3.11、尽量零第三方依赖；所有状态只追加不删；
内容按 hash 寻址（git blob 风格）；每个动作都要求有逆指令；权限是"数据"（grant 行）。
请对每个问题给：
1) 一句话结论；
2) 可直接抄的具体形状（表结构 / REST 路由 / 状态机 / 伪代码），不要只给概念；
3) 链接与日期，并标"一手（官方文档/规范/源码）"或"二手（文章/博客）"；
4) 明确"不要抄什么"（我们不需要的部分）；
5) 如果业界没有共识，直接说没有，不要编一个折中方案。
```

---

# P0 —— 卡住下一步的四件

## 1. 待批准队列（approval / human-in-the-loop）

**现状**：没有授权就 `denied`，然后结束。模型想写一个没授权的路径，只能失败 → 人来改
`grants.jsonl` → 重试。缺的是"请求挂起、人点允许/拒绝、结果再回来"这条路。

**要什么**：一套**状态机**——`pending → approved → 已执行` / `denied` / `expired`，谁批准
（必须绑定到 subject，不能是"谁调用谁批准"）、批准后**重放原指令**（不是重写一条新的）、
超时与撤销、审计字段（谁、何时、依据哪条 policy）。

**搜索词**
```text
human-in-the-loop approval workflow API design
polkit authorization agent details
OPA decision log approval pattern
Temporal human approval signal pattern
LangGraph interrupt human approval
GitHub Actions environment required reviewers
Kubernetes SubjectAccessReview authorization webhook
break-glass access approval audit
```

**抄 / 不抄**：抄状态机与审计字段；不抄 OAuth 同意页（要浏览器跳转、回调地址），
也不抄企业 SSO。

**够了的判据**：能画出"被拒 → 生成 approval 请求 → 人允许 → 重放原指令 → 成功"的完整
状态机，且拒绝、超时、撤回都有终态，不留下悬空请求。

---

## 2. U-3：对"只追加、内容寻址、永不删除"的库做全文检索

**现状**：`api.py` 里 `search` 出现 0 次。快照是内容寻址的（每个版本一个 blob），
要回答的不只是"哪份文件包含这个词"，还有"**这条内容在哪一拍出现过**"。

**要什么**：索引放哪（新文件？现有状态目录？）、增量策略（只有新 blob 才索引）、
查询语法、结果坐标（blob → 快照 → 拍）、规模与耗时量级。

**搜索词**
```text
full text search over content addressed storage
SQLite FTS5 external content table
zoekt code search architecture shards
git pickaxe -S implementation
Tantivy inverted index incremental indexing
sourcegraph zoekt design
search engine for git history commits
```

**抄 / 不抄**：抄倒排索引与增量；不抄分布式/分片（单机不需要）。

**够了的判据**：能给出表结构 + 增量触发点 + 一次查询的复杂度，并说明"同一内容多次出现"如何只存一份。

---

## 3. 从 forward 表重建工作区（replay + 快照压缩）

**现状**：`Gateway.open` 现在**每写一次都落快照**（代码里注明是临时选择）。原因是
"从 forward/reverse 两张表重放重建"还没写。快照应当是例外，不是常态（01 §6.2）。

**要什么**：只追加的指令日志 + 周期快照，如何重建当前状态；重放到某一拍怎么截断；
**怎么校验重建结果与直接执行一致**（digest 对比？）；日志损坏时的降级。

**搜索词**
```text
event sourcing replay snapshot compaction
Kafka log compaction tombstones semantics
Temporal event history replay determinism
Raft snapshot install log truncation
write-ahead log checkpoint recovery
Martin Fowler event sourcing snapshots
SQLite WAL checkpoint recovery
build materialized state from append only log
```

**够了的判据**：能说明我们的 `forward.jsonl` 需要补哪些列（现在有指令原文、能力、目标、
前后快照），以及"重建 == 原状态"的可执行校验。

---

## 4. 拍号全局化（tick is global）

**现状**：`Tick.index` 是**每个状态目录自己数的**，所以 A 目录的"第 3 拍"和 B 目录的
"第 3 拍"是两个时刻。用户要求"tick 理论上是全局的"。改它要动 `Tick.index` 语义，
H6 规定只能"人类提交 + 测试"，所以等一个选型。

**要什么**：全局可比较、**人类可读**、不需要共享文件（多进程下也成立）的方案；tiebreaker；
与现有 `index` / `started_at` 的迁移路径；为什么不用纯时间戳。

**搜索词**
```text
hybrid logical clock implementation
Lamport timestamp vs hybrid logical clock
ULID vs Snowflake vs UUIDv7 ordering
monotonic clock vs wall clock ordering distributed systems
PostgreSQL sequence global ordering
git commit timestamp ordering pitfall
```

**够了的判据**：一个明确推荐 + 迁移步骤 + 反例（我们现在"每个日志自己数"为什么错）。

---

# P1 —— 近期要接

## 5. 执行类工具的最小 bash 路径（`run_exec`）

**现状**：执行类**零工具**。已有形状（01 §6.3）：模型给的是**声明**，永不到达 OS；
一套前缀解析器；只跑注册表里的 argv；`shell=False`。缺的是具体选型与输出处理。

**要什么**：bash 文法解析库（能否直接借 AST）、allowlist 判定的位置（解析后/执行前）、
输出如何过机密带、与 Windows AppContainer 的接入点。

**搜索词**
```text
mvdan sh bash parser Go AST
tree-sitter bash grammar
shell command allowlist AST validation
Codex CLI sandbox read-only workspace-write danger-full-access
Claude Code permission modes tool allow list
Windows AppContainer CreateProcess security capabilities python ctypes
```

**够了的判据**：能说明"我们自研解析器"是否值得，以及一条 `pytest sub/` 的读权限归属怎么判。

---

## 6. 机密在**间接读取**上的挡法

**现状**：单文件读入口已挡（H5）。但 `grep -r`、报错堆栈、组合命令的输出会绕过。
"在输出层挡"还是"在执行层挡"没比较过（01 §8 第 11 条）。

**搜索词**
```text
secret redaction of tool output LLM agents
gitleaks trufflehog secret scanning
DLP output filtering design
prevent secret leakage in logs best practice
```

**够了的判据**：两种挡法的代价对比 + 一条推荐 + 明确"哪一面挡不住"（我们已经在
`secrets.UNBLOCKABLE_SURFACES` 里列了三条）。

---

## 7. 人类编辑操作 → 指令 + 逆操作

**现状**：编辑页把人动作（选区替换 / 删行 / 插行）编译成指令文本，撤销 = **把逆指令再发一遍**。
想确认这是不是成熟做法，以及有没有可直接借的 invert 语义。

**搜索词**
```text
CodeMirror 6 ChangeSet invert
Yjs UndoManager inverse operations
ProseMirror step invert
operational transformation undo redo
command pattern inverse undo editor
```

**够了的判据**：我们的"整行粒度"和 change-set 的"字符粒度"差在哪、要不要补、补了逆指令会不会变长。

---

## 8. 授权管理的成熟形状（API + UI）

**现状**：刚做完 `/v1/grants`、`/v1/tokens`、`/authority` 页，形状参考了 Lakekeeper 的
grants 与 GitHub PAT。想再核对一遍：表结构、REST 命名、UI 信息架构。

**搜索词**
```text
OpenFGA authorization API write tuples
SpiceDB permissions API schema
Casbin admin API
Permify authorization service
Lakekeeper grants API design
Google Zanzibar paper authorization model
```

**够了的判据**：我们的 `Grant` 字段（subject/capability/version/paths/issued_by/expires/max_cost/snapshot）
与它们差什么——特别是"**资源**"这一维：我们是路径前缀，它们多是对象 id。

---

## 9. 令牌存储与轮换

**现状**：`tokens.jsonl` 存 sha256，明文只在签发时返回一次，`rt_` 前缀，撤销追加事件。
想核对：高熵随机串用 sha256 是否足够（对比 bcrypt/argon2）、长度与熵、轮换与过期策略、
日志脱敏。

**搜索词**
```text
API key hashing sha256 vs bcrypt high entropy secrets
OWASP secrets management cheat sheet
personal access token design hashed at rest
token rotation best practice
```

**够了的判据**：一句"高熵串不需要慢哈希"的一手依据 + 令牌长度的下限建议。

---

# P2 —— 验证与边界（有了更好，不挡路）

## 10. 事实链要不要升级成 Merkle 日志

**现状**：事实是**哈希链**（每条带前一条的 digest）。要不要 Merkle 树（能出包含证明）？
已有 DSSE / in-toto / SLSA 的装配骨架。

**搜索词**
```text
Merkle tree audit log Trillian
certificate transparency log design
in-toto attestation layout
DSSE envelope spec
Tessera transparency log
```

**够了的判据**：哈希链 vs Merkle 的代价差，以及"离线审计单个事实"是否真的需要证明。

---

## 11. 幂等键与去重

**现状**：`action_id` 来自 `idempotency_key`，重复提交走 `DuplicateAction`。想核对
成熟做法（键的存放、过期、返回什么）。

**搜索词**
```text
Stripe idempotency keys design
exactly once semantics idempotency key
idempotent request deduplication store
```

---

## 12. 打包与分发

**现状**：`pyproject` 版本 0.0.1、license 未定；网页是 `web/dist` 入库；桌面壳是 Electron/Tauri 之一。

**搜索词**
```text
PyInstaller vs Nuitka 2025 python desktop
uv standalone python distribution
Tauri sidecar python process
Windows MSIX package python application
esbuild bundle static web app
```

---

## 13. 评测形态（H4 纪律）

**现状**：01 §8 第 1 条"评测的具体形态"仍空；H4 要求同一次优化里不能改判据。
不设计通用 Eval，只做"能对比"的最小实验。

**搜索词**
```text
LLM evaluation harness design
prompt versioning experiment tracking
MLflow vs DVC experiment management
LangSmith evaluation datasets
pre-registration experiment design
confidence interval comparison Monte Carlo
```

**够了的判据**：能给出"同一批输入、两个版本、给一个区间"的最小数据结构。

---

## 14. 失败熔断与打断时机

**现状**：01 §8 第 2、3 条未定，且都标着"需要真实使用数据"。只有代理指标。

**搜索词**
```text
agent loop failure detection circuit breaker
human interrupt agent execution
budget based stopping criteria
LLM agent cost control
```

---

## 15. Windows 文件监控：现有实现对照

**现状**：已有 `monitor.py`（ReadDirectoryChangesW + USN）。想核对公认的坑与增量读法。

**搜索词**
```text
ReadDirectoryChangesW buffer overflow missed events
USN journal incremental read
FileSystemWatcher vs USN reliability
```

---

## 16. 回滚语义的对照（验证我们的 reverse 表）

**现状**：回滚 = **逆序重放逆指令**，不是状态回退。想确认这跟 Saga / undo log 的差别，
以及"撤销的撤销"这种形状业界怎么处理。

**搜索词**
```text
Saga pattern compensating transactions
database undo log rollback semantics
git revert vs reset semantics
event sourcing rollback compensation
compensation action vs state restore
```

**够了的判据**：一句话说清"补偿动作"与"恢复快照"各自保证什么，以及我们为什么选前者。

---

# 已经查过、不用再查

| 已经定的 | 依据 |
|---|---|
| 令牌明文只显示一次 + 存哈希 + 前缀 + 撤销追加 | GitHub PAT 形状，已落 `access.py`（2026-11-03） |
| 授权表 = subject × capability × 路径前缀 × 有效期 | Lakekeeper grants + 自家 `Grant`，已落 `GrantLog` |
| 逆指令由工具在执行时构造，写进 reverse 表 | 自家设计，已有往返测试钉住（`test_kernel_inverse.py`） |
| 删除 = 墓碑（看不见 + 锁住） | 用户 2026-11-01 决定，已有 8 条测试 |
| 目录是投影，不是条目 | 06 §3.6，已落 `paths.py` |
| 心跳"两次一组、每次看起跳" | 01 §6.1，已落 `tick.py` |
| AppContainer 能起进程、Low IL 拒绝 | 本机实测，见 `windows-mechanisms.md` |

---

## 优先级一句话

**P0 第 1 条（待批准队列）是唯一"不做就谈不上产品"的**：现在权限能判、能管，
但被拒之后没有下一步。其余 P0 是"不做就会一直欠着"的账。
