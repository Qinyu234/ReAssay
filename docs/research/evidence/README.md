# evidence/ — 检索回来的一手材料（2026-11-03；2026-11-04 追加 P0-7）

**这是证据，不是结论。** 十七份里的十六份回答 [../search-brief.md](../search-brief.md) 的 P0/P1/P2；
p0-7 是 11-04 对远程 foundation 链的对照（同一体的另一种答案，用来确认我们的取舍不是闭门造车）。
每份都标了来源日期，正文里的链接是一手（官方文档 / 规范 / 源码仓 / 本机实测）。
**决定写在这份 README 里**，正文只负责"凭什么"。

> **来源等级**：十六份的自述都是**一手**（官方文档、规范、源码、本机实测）。
> 有两处要打折看：`p1-6` 作者自己注明"当前工作区不存在 `secrets.UNBLOCKABLE_SURFACES`"，
> 它是按机制推的；`p0-2` 的实测跑在 Linux 容器 + SQLite 3.40.1，Windows 上的
> Python 3.11 自带 SQLite 需要重测（见 §2）。

---

## 1. 十六份各自说了什么

| 文件 | 回答的 brief 条 | 结论一句 | 决定 |
|---|---|---|---|
| [p0-1-approval-queue.md](p0-1-approval-queue.md) | P0-1 待批准队列 | 业界没有 approval 的 RFC；K8s CSR 的"持久请求对象 + 独立批准能力 + 互斥终态 + 摘要绑定"最贴合我们 | **采用，已实现**（`kernel/approvals.py` + `/v1/approvals` + `/authority` 审批面板） |
| [p0-2-fulltext-search.md](p0-2-fulltext-search.md) | P0-2 全库内容搜索 | SQLite FTS5 **contentless** 表 + `blob_id` 整数桥 + 独立 `occurrence` 表；索引是可丢弃派生物 | **已实现**（2026-11-03：`kernel/search.py` + `/v1/search` + `/v1/search/rebuild` + `/search`；**只用 SQLite**——用户决定「先 SQLite 做全部开发，以后再迁徙」） |
| [p0-3-replay-snapshot.md](p0-3-replay-snapshot.md) | P0-3 从 forward 表重建 | 日志是唯一真源，快照是 manifest 缓存；`before_root`/`after_root` 两个摘要代替完整状态；先落快照再截断 | **已实现**（2026-11-03：写只进 forward、checkpoint 补快照链、打开时重放并比对 `snapshot_after`；顺手修掉"重开一次两张表翻一倍"的加载 bug） |
| [p0-4-tick-globalization.md](p0-4-tick-globalization.md) | P0-4 拍号全局 | 存储用 HLC `(wall_ms, logical)`，对外用 UUIDv7；时钟回退是规范预期内的事，`logical` 是硬需求 | **已实现**（2026-11-03，人类批准：`TickClock` 分配 `(wall_ms, logical)`，`tick_id` 用 UUIDv7；`index` 保留为本目录序号） |
| [p1-5-minimal-exec.md](p1-5-minimal-exec.md) | P1-5 最小 bash 路径 | 只暴露 `run(argv: list[str])`，永不过 shell；可执行文件在登记时解析成绝对路径；子进程进 Job Object；`.bat`/`.cmd` 在 Windows 必须硬拦 | 采用形状，等 `run_exec` 落地时照抄 |
| [p1-6-indirect-secret-reads.md](p1-6-indirect-secret-reads.md) | P1-6 机密间接读取 | **默认在执行层挡，输出层只做兜底**：执行层失败=命令失败可见；输出层失败=静默泄漏不可召回 | 采用；`secrets.UNBLOCKABLE_SURFACES` 的三条仍然有效 |
| [p1-7-human-edit-commands.md](p1-7-human-edit-commands.md) | P1-7 编辑 → 指令 + 逆操作 | "编辑生成逆操作、撤销=再发逆操作"就是 CodeMirror / ProseMirror / Yjs 的共同形状；逆操作需要"改之前的文档" | 形状一致，无需改；缺口只在"逆指令怎么拿旧文"，我们已有 `write_blob` 容器 |
| [p1-8-authorization-shapes.md](p1-8-authorization-shapes.md) | P1-8 授权管理形状 | 我们与 ReBAC 的差异在"资源"维（路径前缀 vs 对象 id）；`snapshot` 字段 ≈ Zanzibar zookie / SpiceDB ZedToken | 不改字段；记下"缺解释为什么允许的接口" |
| [p1-9-token-storage.md](p1-9-token-storage.md) | P1-9 令牌存储 | NIST：≥112 位熵用单向哈希即可，<112 才需要 KDF；我们 `token_urlsafe(32)` ≈ 256 位 | 确认现有实现正确，无需改 |
| [p2-10-merkle-upgrade.md](p2-10-merkle-upgrade.md) | P2-10 Merkle 日志 | 单机不升级；触发条件是"把证据交给不持有日志的第三方" | 不升级，触发条件写进文档 |
| [p2-11-idempotency.md](p2-11-idempotency.md) | P2-11 幂等 | Stripe 三条：键由客户端给、服务端比对参数、**校验失败与并发冲突不落结果** | 采用；我们的 `DuplicateAction` 只差"参数比对"（`request_digest`） |
| [p2-12-packaging.md](p2-12-packaging.md) | P2-12 打包 | PyInstaller `--onedir` + zip；单文件启动慢且易被误报；MSIX 引入 package identity，不需要 | 记录，等要分发时做 |
| [p2-13-eval-shape.md](p2-13-eval-shape.md) | P2-13 评测形态 | 最小实验 = 冻结用例表 + 每版本结果表 + 配对差/区间脚本；不接框架、不上 LLM-as-judge | 采用方向；H4 的"判据先落盘"由此成立 |
| [p2-14-circuit-breaker.md](p2-14-circuit-breaker.md) | P2-14 熔断 | 三态（closed/open/half-open）+ 两个计数器；打断只发生在**动作边界**，绝不在写操作中途 | 采用；等有真实失败数据再定阈值 |
| [p2-15-windows-fs-monitoring.md](p2-15-windows-fs-monitoring.md) | P2-15 Windows 监控 | `ReadDirectoryChangesW` 缓冲溢出仍返回 TRUE 且丢整批；USN 只记"变过 + 原因"，不能还原内容 | 与现状吻合：事件只当提示，事实来自内容摘要 |
| [p2-16-rollback-semantics.md](p2-16-rollback-semantics.md) | P2-16 回滚语义 | 补偿=沿原路径退回且历史保留；快照=状态严格等于某刻且其后丢弃；两者不能互相替代 | 确认我们选补偿（reverse 表）是对的 |
| [p0-7-remote-foundation-chain.md](p0-7-remote-foundation-chain.md) | 2026-11-04 远程 `cursor/*` foundation 链（P0-7） | 那条链把 **counterfactual replay 写进 non-goal**，与 [00-product](../../00-product.md) §4 相反，所以不合并；但 **ADR 写法**（Decision / reuse / not adopt / consequences）与 **bash 四分类目录**（readonly / reversible / irreversible / builtin，33 条）值得抽走 | **不合并，抽走两条资产，删分支**（人类 2026-11-04）；六个 ADR 正文已保存在该文件附录 |

---

## 2. 还没被这份材料回答的

1. **p0-2 的 Windows 实测**：它跑在 Linux + SQLite 3.40.1。本机 Python 3.11 自带的 SQLite
   是否编了 FTS5、WAL 在 Windows 上的行为，都要重测再落代码。
2. **p0-4 需要人类决定**：`Tick.index` 的语义在 H6 的"没有授权路径可改"名单里。
   方案清楚了，但"改成 `(wall_ms, logical)` + UUIDv7"这一步只能由人提交。
3. **p1-6 的清单对齐**：它没读到 `secrets.UNBLOCKABLE_SURFACES`，§5 是按机制推的，
   落地前要逐条对一遍。
4. **批准权的粒度**：p0-1 建议新增能力 `approval.decide`（按路径前缀限定能批什么）。
   我们暂时用"`human:` 即可批、且不能批自己的"，因为能力表在我们这里是**指令前缀**表，
   一个没有处理器的能力名放不进去。要做细粒度，得先给能力表加一类"非指令能力"。

---

## 3. 与 brief 的对应

`search-brief.md` 的 16 条现在都有对应文件；P0 四条、P1 五条、P2 七条，一一对上。
**P0 现在的状态**：四条**全部实现**（审批队列、搜索、重建、拍号全局）。
**量级实测**（回答"总体量会不会大"）：本仓库全部历史 2,063 个对象 / 4.59 MB，trigram 索引
按 3× 估约 14 MB；10 万次提交外推约 4 GB 语料，那时再迁 PG。用户 2026-11-03 定：
**先 SQLite 做全部开发**；协议与 `open_index()` 是留给迁徙的接缝。
