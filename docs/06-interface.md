# 接口：两个，不是一套

**更新：** 2026-10-30
**状态：** 接口已实现（`kernel/command.py`、`session.command_arguments`、`interface.Gateway.accept`、
`api._submit`、`web/src/`）。**契约部分**（`edit` 三种形态、`@from`、LF 统一、下一批前缀）已按
人类 2026-10-30 的五条答复改定，**代码还没有**——§1 表里哪几行是真的，表内标着。
**范围：** **文字层只有两个接口。** 你原话：

> **"1，前端，将限定操作解析为指令文本。2，后端接入指令文本执行，储存，保证每一步能够复原。API 大致是 human/model/web other than models，虽然本质来说是本地和网络。"**

---

## 0. 只留两个接口

| # | 接口 | 谁 → 谁 | 形态 |
|---|---|---|---|
| **1** | 限定操作 → **指令文本** | 前端 | `write docs/a.md "正文"` |
| **2** | 指令文本 → 执行 / 储存 / 可复原 | 后端 | `accept(text, user_id=…)` |

线上只有一对字段：

```json
{ "user_id": "human:web", "command": "write docs/a.md \"正文\"" }
```

`user_id` 可以是人、模型、网页，也可以是别的——**本质只有本地和网络**，所以来源不是接口的一部分，
它由 `user_id` 推出来（`model:` 开头即模型）。**判定仍走同一条路径，不按来源分叉（X-7）。**

---

## 1. 指令文本的文法

与 `research/compiler-layer.md` §2.1 是**同一份**文法，不是每个工具一套：

```text
text    := command
command := word ( ws arg )* ( ws meta )*
arg     := word | "double quoted" | 'single quoted'
meta    := @name=value
```

- 拒绝：`|` `&` `;` `<` `>` `$` 反引号 `(` `)` `*` `?` `~` `#`、未闭合引号、空命令、换行（换行写进引号串）；
- **没有 shell**：管道、重定向、命令替换在解析阶段就没有意义；
- `@名字=值` 是**元数据**，必须连续写在末尾；值里不能有引号与控制字符。

### 引号串里的三个转义

换行只能写在引号串里；引号串里认 `\n`（换行）、`\t`（制表符）、`\\`（一个反斜杠），
其余反斜杠字面保留。没有这一步，`edit` 的多行替换就只能靠真换行，而"一次只送一条指令"
会把那条文本挡掉。

**换行只允许出现在引号串里**：报价外出现换行，整条指令就是 `invalid_command`。

### 已注册的前缀与参数怎么读

| 指令 | 参数 | 目标 | 状态 |
|---|---|---|---|
| `read <path> [offset] [limit]` | `offset` / `limit`（位置参数，1-based，缺省 1 / 2000） | `<path>` | **已实现**（`offset`/`limit` 已解析，内核仍返回全文，见 §7 #1） |
| `write <path> <content>` | `data`（引号串，可含空格） | `<path>` | **已实现**（经注册表；写出前把 CRLF 归一成 LF，§3.5） |
| `write <path> @from=<ref>` | 正文从对象库取（§4），**过机密判定** | `<path>` | 设计稿，未实现 |
| `edit <path> "<old>" "<new>"` | 形态 1：string replace，`old_string` 唯一（§3.1） | `<path>` | **已实现** |
| `edit <path> "<old>" "<new>" @replace_all=true` | 形态 1 的全部替换（§3.1） | `<path>` | **已实现** |
| `insert <path> <line> "<text>"` | 形态 2：在第 `line` 行**之后**插入一行（§3.2） | `<path>` | **已实现** |
| `edit <path> <line> <to> "<text>"` | 形态 3：第 `line`…`to` 行（**含两端**）整段替换（§3.2） | `<path>` | **已实现** |
| `list_dir <path>` | 无 | `<path>` | 设计稿，未实现 |
| `stat_path <path>` | 无 | `<path>` | 设计稿，未实现 |
| `delete_path <path>` | 无 | `<path>` | 设计稿，未实现 |
| `move_path <path> <to>` / `copy_path <path> <to>` | 位置参数 | `<path>`（源） | 设计稿，未实现 |
| `run_exec <cmd> <args…>` | 名义 `bash` 的受控形态 | 注册项 | **未实现**（注册表都没有） |

**行号一律从 0 开始**（`line=0` 是第一行 / 文件头），与用户 2026-10-30 的说法一致。

**表里出现不等于能跑**（H2）：前缀表只说"这个写法认识"，能不能动世界由授权另判；
标"设计稿"的行是**契约先写下来**，代码等下一轮——看清楚哪几行是真的。

### 注册表：前缀、参数、权限只有一张表

**2026-10-30 落地。** 这张表是 `kernel/tools.py` 的 `IMPLEMENTED`，**代码里的常量**：

| prefix | tool | permission | capability | mutates | observes |
|---|---|---|---|---|---|
| `read` | `Read` | `read` | `read` | 否 | **是**（只写 OBSERVATION） |
| `write` | `Write` | `write` | `write` | 是 | 否 |
| `edit` | `Edit` | `write` | `edit` | 是 | 否 |
| `insert` | `Insert` | `write` | `insert` | 是 | 否 |

- **权限只有三类**：`read` / `write` / `execute`（01 §6.3 用户已定），没有第四类；
- **不是动态注册表**：没有 `register()` / `unregister()`；重名即错误，不静默替换；
  表跟着代码版本走（见 [tool-registry-reference](research/tool-registry-reference.md)）；
- **一处改，三处跟**：`accept()` 查表翻译参数、`Kernel` 按表登记能力、
  `GET /v1/tools` 读表输出。以前这三件事散在三处（05 §5.7），现在是一张表；
- **注册 ≠ 授权**（H2）：表里有只说明"这个写法认识、参数解得开"；能不能动世界仍由
  `GrantLedger.authorize` 另判，默认拒绝。

`GET /v1/tools` 返回 `{contract, count, tools: [...]}`，其中 `contract` 是这张表的
线上形态版本（当前 `1`）；**加一行工具不升它，改字段名要升**。

**`edit` 的失败码走 `Result.reason`**（`failed` 或 `denied` 都带）：`edit_no_match` /
`edit_not_unique` / `edit_empty_old_string` / `line_reversed` / `line_out_of_range` /
`insert_needs_single_line`。它们都是**什么都没发生**（没有新快照），不是授权拒绝。

### 元数据

| 名字 | 含义 | 谁用 |
|---|---|---|
| `@idem=<key>` | 幂等键 | 内核（重复提交不重复执行） |
| `@trace=<traceparent>` | 因果标识 | 内核 |
| `@base=<snapshot>` | **留痕**：前端以为的基线 | 只进审计记录 |
| `@expected=<blob>` | **留痕**：前端以为的旧值 | 只进审计记录 |
| `@from=<ref>` | **内容引用**（§4）：正文不在文本里 | 内核（取正文前**先过机密判定**） |
| `@replace_all=true` | 形态 1 的**全部替换**开关（缺省 `false`） | 内核 |
| `@mode=text` | 强制把第二个参数当 string replace 的 `old_string` | 内核（解 §3.2 的纯数字歧义） |

**`@base` / `@expected` 不参与判定。** 判定用的基线与 CAS 预期由后端取（§3）。

---

## 2. 后端五步（顺序固定）

```text
command 文本
  │ ① 解析 parse_command          纯函数；语法错 → 400 invalid_command
  ▼
Command{name, args, meta}
  │ ② 翻译 command_arguments      查前缀表；不在表里 → 400 unknown_command
  ▼
(target, arguments)
  │ ③ 看起跳                      有打开的拍就用**拍初快照**；没有才用当前快照
  ▼
Request{pin}
  │ ④ 内核 submit：静态范围 → 授权（默认拒绝）→ 执行 → 记账
  ▼
Result → execution 记录（含原始指令文本 + 拍号）
```

**第 3 步是这次接口改变的关键**：前端不再送 `snapshot` / `expected_blob`。后端在动手之前
自己钉住基线，写进请求——**X-5 仍成立**（动作指认一个确定状态），只是"谁指认"从调用方
换成了后端。

**心跳**（01 §6.1：两次一组、每次看起跳）落地为两个调用：

```text
POST /v1/ticks/liftoff   起跳：拍号 +1，把当前快照定成这一拍的基线
POST /v1/ticks/land      落地：收这一拍的结果，read_seq 从这里才前进
```

拍内的每一次 `accept()` 都用起跳时那个快照。于是：

- **同一拍里第二次写**会拿到 `stale_snapshot`（第一次写已经前进了工作区，但基线还是拍初）；
- **落地后起跳的新拍**读到的是上一拍的读点，可以继续写；
- 没有起跳时 `accept()` 仍然可用（退回"当前快照"），**空实现不需要心跳也能跑**。

---

## 3. `edit` 的三种形态

**判据来自用户 2026-10-30**：「1，string replace，使用 claude code 那种。2，insert line，
以 line-1 为插入，比如 line0 就是第一行。3，edit line offset "text"」，随后又明确：
「**edit 不是替换一行，而是 line offset 直接替换**」「**唯一匹配用 claude code 的取名**」。

先对齐名字。Claude Code 的编辑工具叫 **`Edit`**，参数是
`file_path` / `old_string` / `new_string` / `replace_all`（默认 `false`，prompt 里写明
"THE EDIT WILL FAIL IF `old_string` IS NOT UNIQUE"）。它**没有**按行号的形态。
这里取它的**取名**，语法用我们自己的一行文本：

| 我们的写法 | 对应的 Claude Code 字段 | 语义 |
|---|---|---|
| `edit <path> "<old>" "<new>"` | `Edit(old_string, new_string)` | **字符串替换**，`old_string` 必须唯一 |
| `edit <path> "<old>" "<new>" @replace_all=true` | `Edit(..., replace_all: true)` | 替换**全部**匹配（对应它那条唯一性检查的例外） |
| `insert <path> <line> "<text>"` | 无对应（它不做插行） | 在第 `line-1` 行**之后**插入一行 |
| `edit <path> <line> <to> "<text>"` | 无对应（它不做按行改） | **把第 `line`…`to` 行（含两端）替换成 `text`**（见 3.2：不是"只换一行"） |

统一叫法（后文都用）：**形态 1 = string replace（字符串替换）**，**形态 2 = insert line（插行）**，
**形态 3 = line offset edit（按行偏移替换）**。

三条都写进同一份前缀文法，共享同一套失败码与同一套「先读后改」顺序。它们各自擅长的事不重叠：

| 形态 | 写法 | 擅长 | 不擅长 |
|---|---|---|---|
| **1** string replace | `edit <path> "<old>" "<new>"` | 知道**内容**、不知道行号；可能跨行、缩进可被工具重新格式化 | 同一段文本出现多次时要额外声明 `@replace_all` |
| **2** insert line | `insert <path> <line> "<text>"` | 追加一行；**不需要读全文** | 行号会漂（上一次编辑改了行数就错位） |
| **3** line offset edit | `edit <path> <line> <to> "<text>"` | 按位置改，省去旧文本；能一次换多行 | 行号会漂；丢了"我改的还是那一段吗"的校验 |

### 3.1 形态 1：string replace（`Edit` 的取名）

```text
edit docs/a.md "old text" "new text"
edit docs/a.md "TODO" "DONE" @replace_all=true
```

**判定顺序（固定）**：

1. 在**基线快照**里的那份正文上找 `old_string`；
2. 出现 **0 次** → `edit_no_match`，**不写**；
3. 出现 **≥2 次** 且没有 `@replace_all=true` → `edit_not_unique`，**不写**
   （错误里带出现次数与前几处的位置）；
4. 出现 1 次，或 >=2 次且带 `@replace_all=true` → 替换，整份写出，产出新快照。

**`@replace_all` 是我们补的**：Claude Code 的 prompt 只写"不唯一就失败"，真实实现里
`replace_all` 才是那个例外开关。没有它，"把全文的 TODO 改成 DONE"只能拆成很多条指令，
而且每条都要自己保证唯一——这不合理。

**不做模糊匹配 / 不自动补上下文**：那会让"我改的是这一段"变成猜测。Claude Code 的实现里
还有一步引号规范化（弯引号 `“”` 与直引号 `"` 互转），我们**不抄**——它把一个精确匹配问题
变成两个部分匹配问题。判据同 [minimal-tools-contract](research/minimal-tools-contract.md)：
`old_string` 的唯一性才是可以验证的承诺。

### 3.2 形态 2 / 3：按行偏移

```text
insert docs/a.md 0 "first line"              ← 插到第 1 行之前（= 文件头）
insert docs/a.md 3 "after line 3"            ← 插到第 3 行之后
edit docs/a.md 10 16 "replacement"           ← 第 10…16 行换成 "replacement"
```

**行号统一从 0 开始**（用户原话："以 line-1 为插入，比如 line0 就是第一行"）：

- `insert` 的 `line` 是**插入点之前的最后一行**：`line=0` = 文件头，`line=N` = 第 N 行之后。
  合法范围 **`0..len(lines)`**；
- `edit` 收**两个行号**（用户 2026-10-30："两个 line，然后检查循序，中间的是被替换的行"）：
  第一个是**起点**，第二个是**终点**——**两端都包含**，中间那段整体换成 `text`。

**三个不变式**：

1. **递增**：`line <= to`。`line > to` 是 `line_reversed`，**不写**；
2. **在范围内**：`0 <= line` 且 `to < len(lines)`，否则 `line_out_of_range`，**不写**；
3. **被替换的是中间那段**：`lines[line : to + 1]`。`line == to` 就是"换一行"（它只是这个
   形态的一个特例，不是它的定义——用户 2026-10-30 纠正过一次）。

**`text` 可以跨行**：写进引号串里用 `\n`（或直接写字面换行——解析器允许引号串里有换行）。
替换后的行数可以比原来多、也可以少，**行号是替换前的位置**。

**失败码**：

| 码 | 什么时候 |
|---|---|
| `line_out_of_range` | `insert` 的 `line > len(lines)`；`edit` 的 `to >= len(lines)` 或出现负数 |
| `line_reversed` | `edit` 的 `line > to`——顺序反了，**不猜你想改哪段** |
| `insert_needs_single_line` | `insert` 的 `text` 含换行（插行只插一行；多行请改写用 `edit` 或连发多条） |
| `edit_no_match` / `edit_not_unique` | 形态 1 专用 |

**空文件**：`len(lines) == 0`，所以 `edit` 的**任何**行号都越界（`line_out_of_range`）；
`insert 0 "x"` 是唯一能往空文件里写的方式。

**`edit` 的两种写法怎么区分**：第二个位置参数若**整体匹配 `^[0-9]+$`** 按形态 3 解释，否则按形态 1。
**代价**：改一个纯数字内容（`edit a.md "1" "2"`）会撞上，得写成 `edit a.md "1" "2" @mode=text`。

### 3.3 三种形态混用：同一拍里的顺序

心跳定的是"**每次看起跳**"（01 §6.1）：拍内每条指令都对着**拍初快照**判定。所以：

- `insert` 之后又 `edit <line>`，**行号是按拍初文件算的**，不是按插入后的；
- 想按"已经改过的文件"继续改，必须**落地、重新起跳**，用新快照做基线。

**这一点写进契约，是因为它是最容易踩的坑**：不要把多条改动压在同一拍里连续做。

### 3.4 写只发生一次

`edit` / `insert` 都先算好**整份**新内容，再用与 `write` **同一个** CAS 写出
（基线一致性检查在 `Kernel.submit` 里，不在编辑器里）。所以不会产出"写了一半"的文件，
也不需要回滚——**没有中间态可回滚**。

### 3.5 行尾：统一 LF

**用户 2026-10-30：「统一使用 linux 格式储存。」**

这条不是编辑器的细节，是**存储格式**：

1. **写进对象库的字节一律是 LF**。`write` / `edit` / `insert` 在算 blob 之前把
   `\r\n` 归一成 `\n`；调用方送 CRLF 不报错，但存下来的不是它送的那串字节。
2. **行号按 LF 切**。`len(lines)` 就是 `content.count("\n")` 加一个尾行判定；
   对已经归一的内容，`"a\r\nb"` 与 `"a\nb"` 不会给出不同的行号。
3. **`read` 返回的也是 LF**（它读的是对象库）。所以"读到的"与"能匹配的"是同一份文本。
4. 目标是**同一份内容只有一个 blob**：CRLF 与 LF 混用会让同一份文件产生两个 blob，
   快照 diff 里就会出现假的"整文件改动"。

**没做**：不检查工作区里的文件是不是 LF（kernel 不碰工作区磁盘，只碰对象库）；
不做"写回时还原来访者的行尾"——统一就是统一。

---

## 4. 大内容与二进制：只带引用（`@from`），**并且要过机密判定**

**问题**：指令文本里放正文有三个硬伤——内容含双引号就表达不了；请求体上限 1 MiB；
二进制根本进不了 UTF-8 文本。

**方案（用户 2026-10-30：指令文本只带引用，内容另走通道）**：

```text
write docs/a.md @from=exec_1a2b3c4d
write docs/a.md @from=blob:3f2a0c…
```

- `@from=exec_<id>`：取那条 execution **曾写出的** blob（它的 `artifact`）；
- `@from=blob:<blob>`：取对象库里已有的 blob（例如 `read` 返回的 `artifact`）。

**接口形状不变**：线上仍是 `{user_id, command}`，正文由后端从**对象库**取，从不经过 HTTP body，
所以没有编码、引号、大小限制。`write @from=blob:…` 也是唯一能把**非 UTF-8 字节**写进工作区的路径。

**要钉住的四条**：

1. `@from` 与正文**二选一**：同时给 → `400 conflicting_content`；
2. `@from` 目标不存在 → `404 unknown_content`（传输错误，什么都没发生）；
3. **引用的是内容，不是权限**：引用别人的 execution 写出的 blob，**仍要过这条写的授权**（H2）；
4. **引用要过机密判定（H5）**（用户 2026-10-30：「要过机密判定」）：
   取 blob 之前先按 H5 判"这个 blob 能不能被读"；判为机密 → `denied / secret`，**不取、不写**。
   否则 `@from` 就是绕过读入口的旁路：读入口挡了机密，写入端却能凭一个 id 拿到同一份字节。

**第 4 条现在只能写进契约，不能实现**：H5 的机密范围与维护者仍未定（01 §8），
`read` / `bash` / `edit` 三个返回点也一个都没有挡（03 §6）。**在 H5 落地之前，`@from` 不该先上**——
它比 `read` 更容易被当成"我只是引用了一个 id"而不设防。

### 4.1 读取端

`read` 返回二进制时，`data` 为 `null`、`artifact` 有值——前端拿到的是 **blob 指针，不是字节**。
要把字节交给前端，那是**另一个决定**（可能要给 `Content-Type` 与下载路径），不在 06 的范围里。

---

## 5. 为什么"每一步能复原"从这一行就成立

`tasks.jsonl` 里每条 execution 存的是**原始指令文本**（字段 `command`）。复原一条指令时：

1. 取那一条 execution 的 `snapshot`（当时钉住的基线）；
2. 取它的 `command` 文本；
3. 重新送进同一个入口。

因为解析器是纯函数、翻译表随代码版本走、基线在记录里——**重放不需要调用方记得任何一个内部字段**。

---

## 6. 没变的

- **授权没变**：`grants.jsonl`、默认拒绝、`forbidden 覆盖 permit` 都还在。`user_id` 本轮**只做路由与归因**，
  鉴权与授权是另一套机制（用户："授权机制是另外的……权限是别的"；"鉴权方面是实时矩阵"）。
- **语义结果仍是 200**，`denied` / `failed` 是业务结果；只有解析/翻译失败是 4xx。
- **`Instruction` 仍是审计记录的形状**：它进 `tasks.jsonl`，但**不再由前端构造**，也不再有第二组
  路由。2026-10-30 精简时删掉了 `POST /v1/instructions`——一条写入路径就够了，留着等于维护第二个形状。

---

## 7. 明确没做（等人类拍板）

### 7.1 人类已经答了的（2026-10-30）

| # | 问题 | 答案 | 落在哪 |
|---|---|---|---|
| 7 | 形态 3 是"替换一行"还是"line offset 直接替换" | **line offset 直接替换**（不是替换一行） | §3.2 |
| 8 | 唯一匹配的形态叫什么 | **沿用 Claude Code 的取名**：工具 `Edit`、`old_string` / `new_string` / `replace_all` | §3 开头 |
| 9 | `@from` 要不要过机密判定 | **要过** | §4 第 4 条 |
| 10 | 行尾怎么统一 | **统一按 Linux 格式（LF）存储** | §3.5 |
| 11 | 纯数字 `old` 的歧义 | 用 `@mode=text` 显式声明（被 7 #8 的取名顺带定下） | §3.2 |
| 12 | 形态 3 的结束行怎么给 | **两个 line**：`edit <path> <line> <to> "<text>"`，检查递增，中间（含两端）被替换 | §3.2 |

### 7.2 还没答的

| # | 问题 | 现在 |
|---|---|---|
| 1 | **读/写的时间**（用户提到"读哪些，读的时间"） | `read` 只按当前快照读；"读取时间窗"要等 tick 粒度索引（01 §8.13）。拍初快照已能用，但接口还没有"我要读第 N 拍"的写法 |
| 2 | 多步指令 | 一次只接受一条；`edit` 三种形态也各自是一条——一次改动多次编辑就落地重起跳 |
| 3 | **已设计、未实现的前缀** | `edit` / `insert` / `list_dir` / `stat_path` / `delete_path` / `move_path` / `copy_path` / `run_exec` 都是契约（§1 表），代码里**一个都没有** |
| 4 | **`@from` 引用通道** | §4 是设计，没有实现；而且它**依赖 H5**（见 §8） |
| 5 | 前端 `user_id` | 固定为 `human:web`，没有登录 |
| 6 | 前端送**结构化参数** | 现在前端只产文本；结构化参数属于 `command` 的"参数是什么"，不是第二套接口 |

**精简的历史**（两轮，都已入库）：`e46ef64` 零行为变化的减法；`fd0cfa9` 实施删除
（原型 7 个模块 2,467 行 + 四个零调用方模块 1,033 行 + 26 个测试文件；Python 文件 41 → 33）。

---

## 8. 这条接口还没解决的问题（诚实记一笔）

**谁来起跳、落地？** `accept()` 会看拍初快照，但**推拍的动作没人做**：没有调度器，
起跳与落地都要调用方显式调 `POST /v1/ticks/*`。

**中途失败怎么收场？** 起跳之后崩掉，重启时 `ticks.jsonl` 会如实重建出"未落地的半拍"。
**续拍还是作废重跳，没有定**——倾向作废重跳。

**读点（`read_seq`）还只是个整数。** 它不指向任何"指令流"——kernel 里没有 I/O 文件，
指令是从 HTTP 直进的。

**`@from` 依赖 H5，而 H5 还没有任何实现。** 用户定的是"要过机密判定"，这条我写进了 §4
第 4 条——但**判据本身还不存在**（机密范围与维护者未定，01 §8）。所以顺序是：
先有 H5 的机密范围，再上 `@from`。反过来做，`@from` 就会成先落地的那条路。

**LF 统一只覆盖对象库。** §3.5 保证写进去的 blob 是 LF，但**不检查工作区里的文件是什么**——
kernel 不碰工作区磁盘。工作区里已经有 CRLF 的文件，读出来仍然是 CRLF，要等第一次写才被归一。
