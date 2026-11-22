# 项目完成用例：让 ReAssay 内部把「一个真项目」做完

> 这不是十二个示范项目。这是十二**个事实**：ReAssay 的内部机制（模型循环 →
> 工具 → FS manager → 世界/链 → 会话）能不能把一个真实的小项目从红改到绿、
> 再把每一步原样撤回。

判据只有一句：**用例跑完，项目自己的测试从红变绿；整轮会话撤回去，字节一个
不差，测试重新变红。** 中间每一步都要在链上留得下、对得上、找得回。

## 0 为什么不是「让模型真的写」

这一轮明确不调模型（`core/DESIGN.md` 里还有未定的设计项，密钥也不该被测试用例
消耗）。所以模型那一端用一个**假厂商**：本地 `httptest` 服务说 OpenAI chat 的
SSE 协议，按剧本一句一句吐工具调用。除此之外全是真货——`go/llm` 的编解码、
`go/agent` 的循环、`go/filesystem` 的执行与记账、`go/world` 的字节与链、`go/store`
的会话。假厂商只是把「下一步做什么」从模型换成剧本。

## 1 一个用例长什么样

```
go/cases/testdata/<id>/
  plan.json          # 剧本：种子、步骤、验收命令
  fixture/           # 项目初始状态（含一个失败测试，或一个待重构的结构）
```

工作区是临时目录：`fixture/` 整棵树拷进去，用例结束就删；仓库里不留产物。

### plan.json

```json
{
  "id": "go-1-fix",
  "lang": "go",
  "title": "加法写成了减法：改一处，跑测试",
  "steps": [
    { "tool": "bash", "command": "go test ./...", "want_exit": 1 },
    { "tool": "edit", "path": "calc/calc.go", "old": "a - b", "new": "a + b" },
    { "tool": "bash", "command": "go test ./...", "want_exit": 0 }
  ],
  "gate": { "command": "go test ./...", "before": 1, "after": 0 }
}
```

| 字段 | 含义 |
|---|---|
| `tool` | `bash` / `read` / `write` / `edit` / `todo`，与 `go/agent` 注册的五个工具一致 |
| `want_exit` | 只对 `bash` 有意义：这一步的退出码必须等于它（缺省 0） |
| `gate.command` | **验收命令**，在用例自己的工作区里直接跑（**不经过 filesystem**：验收器不能自己污染链） |
| `gate.before` | 步骤开始前是红还是绿：`0` 是绿，**非 0 是红**（修复型写 `1`，重构型写 `0`） |
| `gate.after` | 步骤跑完必须是 `0` |

### 两类用例

- **修复型**（`before: 1`）：项目带着一个失败的测试；剧本改几处，让 `gate.after`
  变绿。检验「改对了没有」。
- **重构型**（`before: 0`）：项目本来就是绿的；剧本做一次跨文件的改名/搬迁/删减，
  跑完仍然绿。检验「改动没有破坏行为」。

两种都是真编译器、真测试运行器在判，不是比对字符串。

## 2 每个用例都必须过的六条

| # | 检查 | 怎么验 |
|---|---|---|
| C1 | **链可验** | 跑完 `chain.Verify()` 通过；每条记录 `Actor` 非空、`Stamp` 是合法 HLC |
| C2 | **调用对得上** | 每个工具调用的 `call_id` 都能在链记录里找到（`record.Call == call_id`）；没有无主的写 |
| C3 | **撤回精确** | `UndoN(world, 记录数)` 之后，世界快照的 `path→digest` 表与种子时**逐项相等**；`gate.command` 重新变成 `gate.before` |
| C4 | **会话只追加** | 这一轮的 user/assistant/tool 事件按序落进 `store`，`Load` 回来顺序不变、`Seq` 严格递增；工具事件带着 `fs_seq` / `fs_group`，指到的链记录 `Call` 与事件的 `call_id` 一致 |
| C5 | **指令有依据** | 十二格合起来用到的每种 op 都登记在 `ops.go`；每条都写清定律形状（exact / compensate）、恢复粒度、锚点与显式残留。标「已证」的必须能在 `spec/*.dfy` 里找到对应 `lemma`；`Test` 字段必须真的解析到 `go/**` 的 `func Test…(`，任何一处找不到就红 |
| C6 | **读只在读取方记录** | 执行层报上来的每条读凭据（`filesystem.Read`）都在会话里有对应事件；文件读必须带 64 位摘要与 `via`；读事件**不许**带 `fs_seq`——带了就说明有一条读被记成了一次写。十二格合计的读事件数必须 > 0，否则这条断言是空转 |

C1–C6 都由同一个跑手实现，用例不自己写断言——用例只描述「做什么」和「验收
命令」。这样新增一个用例只是加数据，不是加代码。

C5 是「词表 → 形式化证明」的连接点：`ops.go` 里 17 种指令（15 种世界指令 + 2 种世界外效果）逐条写明逆元靠什么
成立——是精确逆元还是行/路径/字节粒度上的补偿，锚点是什么，粒度外哪些东西
（mode/mtime、空目录、隐藏集完整性……）是**显式残留**。已证的 15 种指向
`spec/*.dfy` 的 `T2_*`；sed 四类与 `rm_undo` 由 `spec/Compensation.dfy` 覆盖。
`Test` 字段还必须真的存在，防止改个测试名就让「有兜底」悄悄变成「没兜底」。
跑满十二格会打印一行覆盖情况，例如：

```
指令覆盖：已证 [fs.cp fs.mkdir fs.mv fs.redirect fs.rm fs.sed_subst fs.splice]；
         未证（靠单测/实测兜底）[]
读事件 21 条（只进会话，不进链）
```

## 3 十二格

六门语言 × 两种类型（修复 / 重构）。语言只是**真实编辑模式**的载体：跨文件
改名、移动符号、删掉一段、补一个参数……

| # | id | 语言 | 类型 | 做什么 |
|---|---|---|---|---|
| 1 | `go-1-fix` | Go | 修复 | 加法写成减法；改一处，`go test` 转绿 |
| 2 | `go-2-refactor` | Go | 重构 | 跨文件重命名一个导出函数；`go vet` + `go test` 保持绿 |
| 3 | `ts-1-fix` | TS | 修复 | 边界条件写错；`node --test` 转绿 |
| 4 | `ts-2-refactor` | TS | 重构 | 把一个接口拆成两个判别联合成员；类型检查与测试保持绿 |
| 5 | `rust-1-fix` | Rust | 修复 | 借用/可变性问题修好；`cargo test --offline` 转绿 |
| 6 | `rust-2-refactor` | Rust | 重构 | 抽出一个枚举变体并用 `match` 收口；测试保持绿 |
| 7 | `java-1-fix` | Java | 修复 | 差一错误；`java Tests.java` 转绿 |
| 8 | `java-2-refactor` | Java | 重构 | record 化一个值类并改调用点；测试保持绿 |
| 9 | `py-1-fix` | Python | 修复 | 默认参数/边界错误；`uv run ... unittest` 转绿 |
| 10 | `py-2-refactor` | Python | 重构 | 拆模块 + 改导入；测试保持绿 |
| 11 | `c-1-fix` | C | 修复 | 循环边界写错；clang 编译 + 运行转绿 |
| 12 | `c-2-refactor` | C | 重构 | 结构体字段改名并改所有使用点；编译 + 运行保持绿 |

## 4 跑

```powershell
cd go
go test ./cases -v                       # 12 格全跑
go test ./cases -run 'TestCases/go-1' -v # 只跑一格
go run ./cmd/cases -json                 # 机器可读：每格结论 + 失败原因
```

工具链缺失的格子在 `go test` 里是 **失败**（不是 skip）：这套东西要回答的是
「内部机制能不能支撑」，缺工具链时答案就是「没验」，不能算过。唯一的例外是
`ts-2-refactor` 的类型检查：`tsc` 不在时记 `SKIP(type)`，但仍然跑运行测试。

## 5 写用例时要避开的坑

这些是被十二格实际踩出来的，不是猜的：

| 坑 | 事实 | 怎么办 |
|---|---|---|
| 失败码不统一 | `cargo test` 失败是 **101**，`javac` 是 1，`node --test` 是 1 | 跑手只比较「是否为 0」；`gate.before` 写 `1` 表示红就够了 |
| 步骤里没有环境变量 | filesystem 的 bash 不做 `$env:` 展开，也不做 `$VAR` | 编译产物用 `$env:CASE_OUT` 的地方只在 `gate`（pwsh 跑）；步骤里别依赖变量 |
| 外部程序会把产物写进项目 | `cargo`/`javac`/`python` 默认在项目里留 `target/`、`.class`、`__pycache__` | 跑手给 gate 设了 `CARGO_TARGET_DIR`、`PYTHONDONTWRITEBYTECODE`；**步骤里别调用编译器**，Python 步骤要加 `-B` |
| `sed -i` 只吃一个文件 | filesystem 的实现是「最后一个参数是文件」 | 跨文件改名一个文件一步，别指望一次改三份 |
| `grep` 命中与否都退 0 | 拦截版的 grep 没命中也不报错 | `grep` 步骤只能当观察，**不能当断言**；真正的判据是 `gate` |
| `sed` 是纯子串替换 | `Greet`→`X` 会把 `Greeter` 改成 `Xer` | 改名前先确认新旧名互不为子串 |

## 6 不做

- 不调真模型（假厂商只按剧本吐工具调用）。
- 不比语言快慢、不评代码风格、不做 benchmark 排名。
- 不覆盖权限与子代理（M8/M9 还没接，相关设计见 `core/DESIGN.md`）。
- 用例里的项目故意很小（每个 ≤ 5 个源文件），因为它们要证明的是**机制**，
  不是「模型能不能写一个大项目」。
