# Host API

界面与运行时之间只有这一层。界面不读磁盘、不读 JSONL，一切经过这里。

## 1 为什么需要它

现在三个界面只能静态演示，因为（以下是切片 1 之前的状态）：

- 没有 HTTP 层：`net/http` 只用于调模型厂商。
- 链只有 JSONL，没有读取接口，界面无法列出记录、算不出 `+/−`。
- 审批没有往返：`go/auth` 有能力模型，但执行路径不询问任何人。
- 没有任何事件流：界面不知道刚才发生了什么。

## 2 事件封套

一条事件就是这个形状（抄 DSH 的 7 字段，删掉用不上的）：

```json
{
  "seq": 412,
  "type": "tool/result",
  "time": 1795210725056,
  "data": { },
  "source": "actual"
}
```

`source` 是审计的四类来源之一，**服务端必须给，不许前端猜**：

| source | 含义 | 谁产生 |
|---|---|---|
| `actual` | 真的落盘了 | `filesystem` / `kernel` 写入后 |
| `claim` | 模型说自己做了 | 解析模型输出得到的工具调用 |
| `user` | 人做的 | 审批、评论、保存、撤销 |
| `derived` | 系统算出来的 | 对账结果、撤销预览、过期读判定 |

## 3 对账（Audit is not decoration 的实现）

这是整个产品与普通 agent UI 的分界，必须是一个真服务，不是界面标记。

- 模型发出一轮工具调用 → 产生 `claim` 事件，带 `call_id`。
- filesystem / kernel 执行完 → 产生 `actual` 事件，带同一个 `call_id`。
- 对账 = 对每个 `claim`，检查是否存在同 `call_id` 的 `actual`。

三种结果：

| 结果 | 含义 | 界面 |
|---|---|---|
| 匹配 | 声称的都发生了 | 正常 |
| 缺记录 | 声称了但没有 actual | 红框 `NO CHAIN RECORD` |
| 多记录 | 没声称但世界变了 | 琥珀 `UNCLAIMED CHANGE` |

### 3.1 `call_id` 定案

对账要成立，链记录必须带上模型那次工具调用的身份。定案：

| 项 | 决定 |
|---|---|
| 字段 | `Record.Call string`，JSON 名 `call`，`omitempty` |
| 位置 | `Stage` 之后、`Kind` 之前（`Record` 与 `recordDigestInput` 同位置） |
| 兼容 | 空值被 `omitempty` 省掉，**旧记录的摘要逐字节不变**，旧链照样过 `Verify` |
| 传参 | 显式参数一路传下去，**不许**在 `Chain` 上放「当前 call」这类隐式状态——并发会把两次调用的身份串到一起 |
| 传播 | `llm.ToolCall.ID` → `agent.Executor.Run` / `agent.Toolbox.Write|Edit` → `filesystem.Manager` → `Chain.AppendAtom` |

`call` 与 `group` 不可互相替代，理由见 [SEMANTICS 4.4](SEMANTICS.md)。

不需要 `call` 的路径（撤销记录、测试里的直接 `Append`、`bash.Append`）传空串，摘要不变。

`todo` 只有声称没有实际，对账时按工具名判为「不适用」，不报 `NO CHAIN RECORD`。

## 4 接口

第一切片（只读）就要定死形状，之后只加不改：

| 接口 | 返回 |
|---|---|
| `GET /api/workspace` | `{root, chain:{head, hash, pending}, running, time}` |
| `GET /api/sessions` | `[{id, title, time, events}]`，按 `time` 降序 |
| `GET /api/sessions/{id}` | `{id, title, time, events:[store.Event]}`；不存在 404 |
| `GET /api/chain?before=&limit=` | `{head, records:[Record]}`，`seq` 降序，默认 100、上限 500 |
| `GET /api/chain/{seq}` | `Record`；不存在 404 |
| `GET /api/files?path=` | `{path, entries:[{name, dir}]}`；`path` 缺省为世界根 |
| `GET /api/file?path=` | `{path, content, bytes, truncated, digest}`；超 512 KiB 截断，`digest` 按整份内容算 |
| `POST /api/file` | 请求 `{path, text(base64), base}` → `{seq, hash?, stamp?, changed?}`；`base` 是 GET 返回的 `digest`，空串表示新建；不一致 409，无改动 `seq:0`；需 `X-Reassay: 1` |
| `GET /api/events?after=` | `text/event-stream`，见下 |
| `GET /api/sync` | `{baseline:false}` 或 `{baseline:true, time}`；不扫描世界 |
| `POST /api/sync` | `{baseline, time, created, pairs, changed, added, removed, seq, hash?}`；补账入链 |
| `GET /api/setup` | 本地注册状态；不含密钥，只给 `key_set` 与 `key_hint` |
| `GET /api/setup/providers` | 已知厂商目录（vendor / wire / base / env） |
| `POST /api/setup/profile` | 本地注册 / 更新：`{name, owner, project, workspace}`；见 [`SETUP-API.md`](SETUP-API.md) |
| `POST /api/setup/provider` | BYOK：`{vendor, model, api_key}`；密钥只落盘、不回读 |
| `POST /api/setup/check` | 格式检查（不出网）：`{ok, mode:"format", checks[], note}` |

`POST /api/sync` 是对人工/IDE 改动的对账，无 body，需要 `X-Reassay: 1`。第一次调用只建立 baseline（`created:true, pairs:0, seq:0`），不追认之前发生过的改动；之后每次把与 baseline 的差补成一条链记录，`pairs` 为空时只更新 baseline（`seq:0`）。`changed/added/removed` 来自 `world.Compare`，改名会同时算进 added 与 removed 各 1。捕获、合并或入链失败一律回 500 `sync failed`；入链成功之后才更新 baseline。

`Record` 直接序列化 `world.Record`，**不复制一份结构体**，否则加字段那天两边会不一致。

后续切片（形状先记着，这次不做）：

```
POST /api/ask                       {text} → 新建一轮
POST /api/approve                   {call_id, decision: allow|allow_session|reject, reason?}
POST /api/undo                      {count} 或 {group}
GET  /api/diff?path=&seq=           某个改动的前后差异
GET  /api/claims?turn=              对账结果
GET  /api/runtime/nodes             assay 的节点与边
```

流：

```
GET /api/events?after=<seq>        SSE，补发历史 + 实时
```

续传游标是**事件自己的 seq**，不是 `Last-Event-ID`。客户端上报「没有缺口的最高 seq」，服务端从那里补。

这个 seq 是**进程内**分配的，不是磁盘上的持久序号：进程启动时按链重放已有记录，所以重启后同一批记录会重新拿到同一段序号（前提是链只追加）。窗口只留最近 512 条，更旧的补不上，用一条 `gap` 事件说明丢了多少条，客户端自己重新拉 `/api/chain`。

事件来源在第一切片只有 `actual`（链追加）。`claim` 要等 ask 落地，`user` 要等审批落地，`derived` 要对账服务。

## 4.1 实现约束

- 只监听回环地址。默认 `127.0.0.1:8787`，不接受 `0.0.0.0` 当默认值。
- 打开时先 `Chain.Verify()`，失败就拒绝启动：不给一个来路不明的链做前端。
- 界面 API 默认只读；写端点：`POST /api/sync` 把已经发生的改动补进链 + 更新 baseline，`POST /api/file` 做受控保存（走 `go/kernel.WriteFile`），以及 `POST /api/setup/profile`、`POST /api/setup/provider`、`POST /api/setup/check` 三个本地注册/BYOK 端点（见 [`SETUP-API.md`](SETUP-API.md)）。
- 写端点要求 `X-Reassay: 1`，带 `Origin` 时还必须与 `r.Host` 同源：回环上的写端点不能被任意网页用裸 POST 打到。`OPTIONS` 不回应，预检因此失败。
- 事件由**轮询链头**产生（200 ms），不是由 `filesystem` 回调：切片 1 不动 `filesystem`，两件事的改动面保持不相交。轮询会多读一遍 `chain.jsonl`，等 `filesystem` 有了回调再换掉——这是记录在案的临时手段，不是终点。
- 路径参数一律交给 `world` 解析，`../` 之类由它拒绝；HTTP 层不自己拼路径。

## 5 状态哪些接不上

| 控件 | 现状 | 处理 |
|---|---|---|
| 右栏宽度 | 前端布局 | 直接做 |
| 密度三档 | 前端 CSS 变量 | 直接做 |
| 并发度 / maxAtoms / 快照上限 | 编译期常量 | **置灰标 `未接线`**，等配置层 |
| 外部程序超时 | 无独立超时 | 同上 |
| 模型热切换 | 会话按 provider×model×project 定位 | 置灰 |
| Fork | 不存在 | 置灰，不做假按钮 |

## 6 实现顺序

| # | 内容 | 前提 | 状态 |
|---|---|---|---|
| 0 | 链记录带 `call`，从 `llm.ToolCall.ID` 传到 `Chain` | — | 本轮做 |
| 1 | `go/host`：只读接口 + SSE（workspace / sessions / chain / files / file / events） | 0（`call` 要出现在 JSON 里） | 本轮做 |
| 2 | 对账服务 `GET /api/claims`：claim 与 actual 按 `call` 对齐 | 1，且 ask 能产出 claim | 未做 |
| 3 | 审批往返：`POST /api/approve` + agent 侧阻塞等待 | 2，`go/auth` 接进执行路径 | 未做 |
| 4 | 受控保存 `POST /api/file`（走 `go/kernel.WriteFile`，入链） | 1 | 已接（界面保存按钮未接） |
| 5 | diff 生成（从 forward/inverse 反算 unified diff） | 1 | 未做 |
| 6 | runtime 观测与可调配置 | 1 | 未做 |
| 6a | 人工改动对账：`GET/POST /api/sync`，补链 + baseline | 1 | 本轮做 |

0 和 1 做完，三个界面就能从静态变活的——其余都是增量。

## 7 现状

对「界面能不能接上」的诚实盘点：

| 界面需要 | 现在 | 本轮之后 |
|---|---|---|
| 链记录读取 | 只有 JSONL | HTTP + SSE |
| 文件树 | 有 `ListDir` | `/api/files` |
| 文件内容 | 有 `World.Read` | `/api/file` |
| 会话列表 | 有 `store.List` | `/api/sessions` |
| 链头 / 崩溃标记 | 有 `Head` / `Interrupted` | `/api/workspace` |
| 事件流 | 无 | SSE（只有 `actual`） |
| 模型声称 | 只存在会话事件里 | 未做，等 `/api/claims` |
| 审批往返 | `go/auth` 有能力模型，未接线 | 未做 |
| diff | 有 forward/inverse 指令 | 未做 |
| 反向引用 | 有链接表，无 API | 未做 |
| 上下文用量分类 | 只有总量 | 未做 |
| 节点图 / 时序 | 无 | 未做 |
| git 分支 / 项目名 | 无 | 未做（顶栏先留空位） |
