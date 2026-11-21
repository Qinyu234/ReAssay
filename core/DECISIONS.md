# 决议记录

只记**已经定了的事**和为什么。没定的、还在争的，留在
[`core/ASSESSMENT.md`](ASSESSMENT.md) §6，别混进来。

| # | 问题 | 决议 | 状态 |
|---|---|---|---|
| D1 | 执行图与时间线归谁 | Brief。Assay 的起点抽象是 Context | 定了 |
| D2 | 写入口要不要跨进程互斥 | — | 未定 |
| D3 | 子代理的进程语义 | 先做行业考察，考完再设计 | 考察完成 |
| D4 | Context 第一版记什么 | 被 model server 的座位策略取代 | 未定 |
| D5 | `postgresql-parser` 去留 | 删除，测试改反向清单 | 已执行 |
| D6 | 权限在哪一层执行 | 内核，不是用户态 | 定了 |
| D7 | 子代理怎么写文件 | 只读 / 独立 worktree / OS 沙箱 | 未定 |

## D1 Brief 拥有 session 的时序

Brief 是 session based：

- 可以选 session；
- 可以看这个 session 的**时序图**；
- 可以以**模型第一人称**回看（它当时收到什么、看到什么、做了什么）。

推论：

- 现有 `views/assay.js` / `assay-model.js` 里的因果图与时间线，**是 Brief 的东西**，
  不是 Assay 的。Assay 的起点抽象是 Context：指令、工具、MCP、skills、模型配置。
- 但**现在不搬**。Brief 的目标形态是带泳道的时序图 + 第一人称回放，现在那张
  四列因果图（session → tool → chain → path）不是它。等 M2 重做 Brief 时一起搬，
  免得搬两次、改两遍。
- 第一人称回放要的输入是「每次模型调用实际收到的消息序列」，与 M1' 的记录
  是同一份数据。所以 M1' 不只是给 Assay 用的。

## D3 子代理：考察完成，未设计

三份笔记在 [`core/research/`](research/)：产品怎么分 session 与 subagent、OS 的进程先例、
权限在哪执行。结论页 [`research/README.md`](research/README.md) 只写收敛的不变量和
"对我们的意义"，不给方案。

最重要的一条：**"子代理 = 另一个 session"不成立**。OpenHands 的文档原话是"共享沙箱的
另一个会话不是安全边界"。认真做的系统都分三层：定义 / 拥有文件的执行环境（带生命周期）/
外层审批权。我们现在这三样压在同一个 session 上。

第二条：**在工具参数上做检查只是劝告**。模型可以调外部程序，用环境权限写文件；
我们用补账事后记账。能阻止的是 OS，能证明的是链——这两件事要分开说。

设计留到 D7 定形状之后。

## D4 model server 与座位（未定）

用户重述（原文）：

> session 是 appendonly 定义，因此现在的座位机制和记录大幅简化，从第一个位置开始，
> 新 session 就下一个位置，直到位置坐满，优先选择被击杀的 session，其次选择
> 上次激活最远。这是 model server 唯一需要在意的。

我的读法（待确认）：座位是**有界的并发槽**，不是身份。session 的真相在
append-only 日志里，所以换出座位是无损的——大不了下次从日志重建。于是
model server 只承担一件事：分配与回收座位，回收顺序是「已击杀优先，其次
最久没激活」。

要问清的：

1. 座位数是几？谁配置？
2. 「击杀」是谁的动作——用户、内核、还是 server 自己？被击杀的 session
   是留一条记录（可回看），还是彻底进回收站？
3. session 换出后它的上下文还在不在（热缓存 / 冷重建）？如果在，座位就
   等于前缀缓存槽位，LRU 是在保缓存命中率。
4. 座位分配要不要入链？按"append-only 即记录"的说法，我倾向只追加一条
   `seat` 事件，不引入第二本账。

## D5 删除 postgresql-parser

直接依赖三项 → 两项（`pgx`、`modernc.org/sqlite`），`go.sum` 少 334 行。

代价说清楚：`store/sql_pg_test.go` 从"真语法解析"降级成"反向清单"——
只拦 SQLite 专有写法（`autoincrement`、`insert or replace`、`pragma`、
`without rowid`、`integer primary key`、`ifnull(` 等），拦不住没列进来的方言。
换来零依赖、毫秒级、读得懂。这个检查的职责是拦住**我们真会写错**的那几种，
不是证明 SQL 合法。

## D6 权限属于内核

`auth` 的执行点在 `kernel.Apply` 之前的检查，不在 `host` 层，不在 UI。
理由：模型路径不经过 host；权限一旦放在用户态，"模型没有特权旁路"就不成立。

## D7 子代理怎么写文件（未定）

三个形状，代价和能说的话都不一样：

| | 形状 | 代价 | 能说 |
|---|---|---|---|
| A | 只读，写请求回到父 | 最小 | "它改不了" |
| B | 写独立 worktree，合并显式 | 中 | "它只改了自己那棵树" |
| C | OS 沙箱（token+ACL / Landlock） | 1–2 周 | "它不能" |

这台机器是 Windows：没有 Landlock；Job Object 只给包含与上限、不给文件权限；
最便宜的强制是 restricted token + 目录 ACL + job object。于是"便宜"和"能写"
不能同时成立，除非给它单独的树。

只有 C 能让 A1–A6 从"单元测试里成立"变成"系统里成立"。先 A 还是先 B，待裁决。

