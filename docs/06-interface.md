# 接口：两个，不是一套

更新 2026-11-08。

## 主干

内核接缝只有两条：**指令文本进，执行记录出**。界面（Assay / Edit / Brief / HTTP）把手势编译进这条缝，不发明第二套方言。

后端五步顺序固定：解析 → 授权 → 受控读写 → 记录 → 独立核验。写必须指认它算指令时那个世界（`Base`），旧值不符即 `superseded`，不原地覆盖。

fs API 只有三类：①**内部注册指令**——必须可逆，帧同时维护 `forward` / `backward`；②**timetravel 只读投影**——按逻辑时刻取 snapshot，kernel 用它做 AB / 回测 / 回放；③**外部实体**——注册 + 身份核验，形式上建模，内核不代做 I/O（`exec` 已注册；compiler / model / tool 待注册）。

## 实现

指令文法：`<prefix> <path> [args] [@key=value] [@manifest=<id>]`，前缀表由能力注册表决定。不带 `@manifest` 时用该词的标准版本（最短 id、再字典序）；带上就在这个词已有的版本里选一个，选不存在的、别的词的、或者没授权的，都不成立。13 个原子（读 4 / 写 9），见 [03](03-kernel.md)。行号统一 1-based；`insert p 1` 让新行成为第 1 行，`0` 是越界值。

外部接口只认**事件**：来的都是字节，`command` 是「外部操控原子能力的快捷通道」，不是能力。字节到调用之间只有一道门（`Admit`），它先过滤再执行——大小、控制字符、参数个数、`@flag` 是否被该能力声明、路径是否越出世界。拒绝即 400 且不入史；身份不来自 body。

大内容只带引用：`write <path> @from1=<path>` 从世界里另一条路径取正文；逆元在文法承载不了字节时切到 `write_blob <path> <sha>`（内容地址永远是十六进制，一定装得下）。

HTTP 只绑本机（默认 `127.0.0.1:8080`，无鉴权）：

| 面 | 路由 |
|---|---|
| 视图 / 快照链 | `GET /v1/snapshots`、`GET /v1/snapshots/{id}/files/{path...}` |
| 时间旅行查询 | `GET /v1/at/{seq}`：该逻辑时刻的文件表 + `frame` id（可直接作为回测 / 回放的 checkpoint）；只读，不写 journal |
| 外部实体 | `GET /v1/externals`：已注册外部实体与 `auth_ref`；身份随 `call` 记录入 journal；只读，不代发请求 |
| 变体 / 跑次 | `GET /v1/variants`、`GET /v1/runs` |
| 闭环 | `GET/POST /v1/backtests` |
| 反事实重放 | `POST /v1/replay`：`{"checkpoint": id, "steps": n, "swap": {"at": k, "instruction": "..."}}`——重放该检查点之后记录的指令，最多换掉一句。两臂都过同一道门、走同一个执行器；每步比较模块摘要（报告里是 `module` / `baseline_digest` / `variant_digest` / `recorded_digest`），`first_divergence` 指认第一处不同，`reproduced` 说明未换的那臂是否回到了记录里的世界。**不写历史** |
| 投递 | `GET /v1/pending`（未收尾的投递）、`POST /v1/pending/abandon`（死信动作） |
| 写入口 | `POST /v1/commands`：body 是 `{"instruction":"edit a.md \\"old\\" \\"new\\""}`，或 `{"instructions":[...]}` 一次多步；前缀决定跑哪个已注册能力。先整批过门，再按序执行，第一条不成立就停（`stopped_at`），已提交的保留、不补偿 |
| 词表 | `GET /v1/commands`，或 `POST {"instruction":"help"}` / `"help <prefix>"`：文法 + 可用的词 + 每个词声明的 `@flag`，由注册表生成，不授权、不记录 |
| 自检 | `GET /v1/health`（`product` / `version` / `built` / `format` / `contract`，两条 stub 声明，`Verify` 结果） |
| 界面片段 | `GET /`（Assay）、`/edit`、`/brief`、`/ui/step?i=N`、`/ui/state`、`/ui/registry` |
| 界面写入口 | `POST /ui/edit/input`、`/ui/edit/save`、`/ui/edit/undo`、`/ui/edit/checkpoint`、`/ui/backtests`、`/ui/registry/*` |

**`/v1` 不是兼容性承诺。** 它是这条线的形状，不会再有 `/v2`：线格式要断，就升 `format`、换契约指纹、按名字拒绝（`contract_mismatch`），而客户端和服务端是同一个 exe，一起换。理由：**有独立寿命的东西才配有一个版本号。** `format` 版本化文件（比二进制活得长），`manifest@vN` 版本化语义（旧调用还要能被解释），线格式和二进制同生同死，所以没有版本，只有指纹。

**契约指纹**（`contract`，12 位）：这份词表的哈希——文法、保留字、每个词的权限/是否改世界/声明的 `@flag`/能解析到的 manifest，加上调用方要读的响应字段名。摘要是文案，不算契约（改个错字不该让对端拒绝你）。`GET /v1/health` 和 `help` 都给同一个值；调用方可以在 body 里带 `"contract":"..."` 表明自己是照哪份词表写的，不匹配就拿 `contract_mismatch`（带 `want`/`got`），而不是等发错了才知道。

**导出 ≠ fork**：导出是把快照铺成文件副本，**不能继续执行**；能重跑的才叫 fork。反事实重放（`/v1/replay`）就是能重跑的那种：它不产生持久分支，只回答「换掉第 k 句会怎样」，两臂跑完即弃。导出路由目前不存在。新入口不收可执行代码：换臂只收 manifest id，新实现是「同能力的下一个登记版本 + 留痕」——否则该路由就是远程代码执行。

每条改世界的成功动作都带 `backward_cmd`：一条能在同一文法里表达、并且重新过授权的逆元指令。最小指令由该能力在**执行那一刻**构造（它知道实际发生了什么），不是事后猜的 diff。反向也走同一个解析器（`command.go`）：编辑器的 undo 就是把 `backward_cmd` 解析回调用再执行，所以「同一条文法」是运行期事实，不是约定。

## 分支细节

`edit` 三种形态、逆元三种容器、按时间定位、未解决问题（目录不是条目：建不了空目录、删不掉目录、不能递归复制）、`read` 的 `offset`/`limit` 接受但不生效——见历史版本（git）与 [03](03-kernel.md) 的留白表。
