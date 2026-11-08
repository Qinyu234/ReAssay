# 执行核心：一条可运行的纵向切片

更新 2026-11-08。**这份是现状真值**，不是设计意图。文件名沿用 `kernel`；产品意义上的 kernel 是实验内核（AB / 回测 / 历史回放 / snapshot，见 00），本文描述它的执行地基。描述对象是 `go/`（Python 内核已冻结在 `archive/python-kernel.tar.gz`，只作语义参考）。

## 主干

`指令 → 授权 → 受控读写 → 记录 → 独立核验`。默认只操作内存投影；落盘、导入、外部来源都是显式接入。**没有设计的地方留白，不补默认值**。

执行核心接缝只有一个：指令文本进，执行记录出。界面把手势编译进这条缝，不发明第二套方言。

## 实现

| 组 | 文件 | 负责 |
|---|---|---|
| 存储 | `store.go` | `format.json` v3、`journal.jsonl`（逐行 `seq` + `prev` 哈希链）、`objects/<sha256>`、回放投影、`Seek`、`Verify` |
| 变更 | `world.go` `store.go` | 帧 = `forward` / `backward` 两列 diff + `backward_cmd`；提交前校验每个 `Before` 等于当前投影 |
| 能力 | `cap_core.go` `cap_observe.go` `cap_write.go` `cap_edit.go` `cap_path.go`（三个 read 臂在 `cap_observe.go`） | 19 个可跑 impl：9 个观察（6 个基础 + 3 个 read 臂）+ 9 个改世界 + 1 个外部执行（exec）；纯函数 translate / exec / inverse |
| 执行 | `exec.go` | resolve → authorize → 记指令 → 记许可 → 执行 → 记帧 → 记结论；`permit / deny / fail / ok / closed` |
| 文法 | `command.go` | 指令文本 → 调用的**唯一**解析器，外加**唯一的门** `Admit`：`<prefix> <path> [args] [@key=value] [@manifest=<id>]`；前缀→manifest 只有一条规则（`<prefix>@<version>`），别名与并列版本按「最短 id、再字典序」定序，`@manifest` 在这条规则内选版本 |
| 重试 | `retry.go` | 按失败类（`Coded`）决定是否重试；指数退避 + equal jitter，5 次上限、8 秒预算 |
| 并发 | `main.go` `kernel.go` | 单写者 actor：所有 mutation 发给唯一 goroutine，串行做「读投影 → 算 delta → 追加」 |
| 投递 | `broker.go` | AMQP/JMS 的投递状态：`queued`（无尝试）/ `in_flight`（最后一条是 permit 或 fail）/ `settled`（ok/deny/closed），全部由尝试链推导；死信用 `Abandon` 写 `closed/interrupted` |
| 时间 | `hlc.go` | 混合逻辑时钟 `(l, c)`；id 定宽可排序，`seq` 才是唯一的序 |
| 注册 | `registry_*.go` | 20 个 pre-manifest、用户 manifest 落 `registry.json`、层级/谓词校验、T3 发射 |
| 闭环 | `backtest.go` `brief.go` | 换一个变量重跑、配对 diff、四类 divergence、只读简报 |
| 重放 | `replay.go` | 检查点 + 其后记录的指令 → 两臂（原样 / 换一句）在临时 journal 上重跑；每句过门、每步比世界；`reproduced` / `first_divergence`；不写历史 |
| 界面 | `ui.go` `main.go` `static/` | 三张脸（Assay / Edit / Brief）+ `/v1/*` 只读端点，htmx 局部交换 |

**模块**＝隔离的部件，各自有自己的名词、状态和可逆性。每个模块实现同一份契约（`world.go` 里的 `Module`）：`Name` / `Validate`（只认自己的键）/ `Snapshot` / `Apply`（提交的变更落到模块）/ `Digest`（状态摘要，可比较）。中心只调这五个方法并比较摘要，不解释键的含义、不碰磁盘、不构造逆元。fs 是唯一已编译进来的模块；逆元由能力在 `Exec` 里算好、随 `CapResult.Backward` 返回，执行器只记录文本。

**世界**＝被操作的那张文件表（`路径 → 内容哈希`），不是磁盘。它由 journal 投影而来，所以能回答「第 7 步时文件是什么样」，而磁盘只有「现在」。`-world` 给世界一个真实根目录（默认 `<exe>/user/<project>/`）：读到的是投影，提交的帧写穿到目录，目录上的外部改动只会让写入报 `conflict`，不会进历史。

三个词，全文只用这套：**回放**＝只读地重现记录（不执行，`Seek` / `/ui/step`）；**重放**＝把记录下来的指令重新执行一遍（必须过门，undo 与 `/v1/replay` 都是）；**反事实重放**＝重放时最多换掉一句，两臂逐步比较模块的状态摘要。

撤销：逆元在**执行时**由该能力构造（`Capability.Inverse`），并以指令文本存进帧的 `backward_cmd`；重放这条文本要重新过一遍授权。逆元只有三种容器：`write <path> "<text>"`、`write_blob <path> <sha>`、`edit <line> <to> "<text>"`，加上 delete/restore/move 的自身形态。

**重放这条文本不是测试里的特权**：编辑器的 undo 就是把 `backward_cmd` 交给同一个门（`Admit`）和同一个执行器（`command.go` → `exec.go`），所以「逆元是同一文法的指令」在运行期也成立，而不是只在测试里。录进帧的文本过不了门时，undo 报 `bad_instruction` 并拒绝，不去猜 diff 的形状——这也意味着本系统自己写出的逆元文本，必须是自己愿意接收的文本。

三层可逆保证，全部不依赖「文件」这个名词：**声明**（注册时缺逆元即 panic）、**表达**（逆元是同一文法的指令文本）、**回执**（把 `after` 交给逆元必须得到 `before`——`inverse_test.go` 逐原子跑）。

13 个原子前缀：`read` / `list_dir` / `stat_path` / `stat_blob` + `write` / `write_blob` / `edit` / `insert` / `append` / `copy_path` / `move_path` / `delete_path` / `restore_path`。另有 `exec` 一个外部执行原子（`bash -c`，帧按观察落库，没有 `backward_cmd`）；结构化 argv 执行仍未落地。行号统一 1-based。

## 文本门：外部的字节，内部的文法

外部发来的东西一律先当**事件**，`command` 只是「外部操控原子能力的快捷通道」，不是能力本身。字节到调用之间只有一道门（`Admit`，`command.go`），它只问一件事：这段文本能不能成为一次调用。

| 门看什么 | 拒绝时会怎样 |
|---|---|
| 单条 ≤ 8 KiB、整批 ≤ 64 条 | `bad_instruction`，**不入史** |
| 无控制字符（换行写成 `\n`，字节走 `write_blob`） | 同上 |
| 参数 ≤ 32 个；`@flag` 必须是该能力**声明过**的（`Capability.Meta`，`from[0-9]*` 这类 glob） | 同上——拼错的 flag 不会被静默忽略 |
| 目标路径过 `checkWorldPath`：无绝对路径、无反斜杠、无 `..`、无隐藏段、无跨平台保留字符 | 同上；`list_dir .` 的 `.` 是唯一例外 |

拒绝是**被拒的请求**（400，什么都没发生），和 deny（200，已入史）是两种事实。身份永远不来自 body：调用记录里的 user 是服务端的，不是调用方自称的。

两个上限分属两个方向，别混：**入内容库**的单文件上限是 1 MiB——超过的文件目前**整个不进世界**（既不进对象库，也不出现在投影里；「只记 size + sha256」尚未实现）；**回给调用方**的一次观察上限是 4 KiB，超出就截断并显式标记，`read` 用 `offset`/`limit` 继续往后读。前者是存储的边界，后者是 agent 上下文的边界。

`@manifest=<id>` 也由门处理，但它不是参数，是解析指令：只在本词已有的版本里选，选完就从 meta 里消失（能力看不到它），然后照常进授权判定——grant 按 manifest id 匹配，所以「换版本」不是绕开授权的办法。历史记的是**实际跑的那个版本**（`command.manifest`），不是那个词。

一批指令（一条外部消息常常是多步）：**先整批过门，再按序执行，第一条不成立就停**。已经提交的步骤保留，不做事后补偿——补偿是一个人在读完记录之后做的决定，不是一次失败的批量悄悄做的事。回复里 `stopped_at` 点名停在哪一步。

`help`（`GET /v1/commands`，或 `POST {"instruction":"help"}`）不是指令：不授权、不执行、不记录，答案是从注册表生成的词表和每个词声明的 flag。

词表自带**契约指纹**（`contract`，12 位）：文法 + 保留字 + 每个词的权限/是否改世界/flag/manifest + 响应字段名的哈希，从 pre-registry 算，所以 `registry.json` 里的用户 manifest 改不动它。对端可以先比对再开口；带错指纹的请求拿 `contract_mismatch`（`want`/`got`），不必发了才知道听错。线格式本身**没有版本号**：它和二进制同生同死，见 [06](06-interface.md)。

## 分支细节：明确未实现（真值）

| 留白 | 现状 |
|---|---|
| 组合能力 | **已删除**（2026-11-08）：计划就是一组指令文件，不设模块。`Node` / `Loop` / `Pred` / `RunComposite` / 复合 `Emit` 入口已删；T3 只走 `EmitTemplate` |
| H5 机密不可读 | `version.go` 里的 `H5Redact` 一律报错；无机密带配置，工具返回值入记录前无判定 |
| H6 内核不可改 | 默认拒绝、CAS、只增日志都在，**没有一条测试**验「不存在绕过路径」，目前是纪律 |
| X-14 裁决给人 | 现状相反：冲突反馈直接回发起方，无「报错给人」通道 |
| 读取鉴权 | 没有 token；只能绑 `127.0.0.1` |
| 用户 manifest 入历史 | `registry.json` 在 journal 之外，回放看不见它 |
| AB 的缺口模型 | 只有对照表，没有 `Gap` 见证与异步搜索 |
| 订阅派发 | 没有消费者从 `seq` 往后拉：投递状态齐了，但「谁该收到下一条」还没人负责 |
| read 分段 | `read` 接受 `offset`/`limit` 但返回全文（明说，不假装分页） |
| 签名与时间戳验证 / 冷归档 | 未接 |

怎么跑：`./go/reassay.exe -version`（HLC 链接时间 + 自身 sha256）；`bash go/build.sh` → `go/reassay.exe -smoke`；服务 `./go/reassay.exe`（`http://127.0.0.1:8080`）；只读查看 `./go/reassay.exe -read <state>`；测试 `cd go && go test ./...`。
