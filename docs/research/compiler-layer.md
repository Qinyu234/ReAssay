# 编译层：从模型输出到原子指令

**版本：** 0.1
**日期：** 2026-10-30
**状态：** 候选。**这一份是"模型输出"与"内核指令"之间的那一层。**

> **2026-11-08 修订**：不设独立的「编译层」。compiler 指语言编译器，是可执行的外部实体；模型输出到指令的解析由 `command.go` 的门负责。下方保留作历史提案。
**用户原话（2026-10-30）：** **"分层，首先是对于输出进行工具解析的情况，然后 compiler 变为更原子的操作进行，只是标注上用 macro 封装。工具解析就用 bash 的同款解析技术，前缀命令，然后看参数。"**

---

## 0. 先把话翻译成四个判断（错了就全错，先看）

| # | 你的话 | 我的理解 |
|---|---|---|
| 1 | "分层，首先是对于输出进行工具解析" | 第 1 层是**解析**：把模型输出（tool call 的文本参数）变成一条**已命名、带参数**的命令。这一层**不执行、不授权** |
| 2 | "然后 compiler 变为更原子的操作进行" | 第 2 层是**编译**：把一条命令**展开成若干条原子操作**。原子操作是内核认识的唯一形态 |
| 3 | "只是标注上用 macro 封装" | 命令是 **macro**，原子操作是它的展开。**macro 只是标注**——它不执行任何东西，不持有任何权限 |
| 4 | "工具解析就用 bash 的同款解析技术，前缀命令，然后看参数" | 解析器**只有一套**：认 `前缀 参数…`。`read`、`write`、`ls`、`pytest` 全部走同一套。**不是每种工具一套参数解析** |

**一句话**：模型只面对**一种输入形态**（前缀命令），我们只面对**一种执行形态**（原子操作）。中间那层是 compiler。

---

## 1. 四层（每层的输入、输出、以及它**不**做什么）

```text
模型输出 (tool call 的 command 字符串)
  │
  │ ① 解析层 parse          纯函数；不碰盘、不执行、不授权
  ▼
Command{ prefix, args }      已命名、已分词
  │
  │ ② 编译层 compile        macro 展开成原子操作；只做语法映射
  ▼
AtomicOp[]                   内核认识的唯一形态
  │
  │ ③ 授权层 authorize      H2：逐条原子操作判定
  ▼
Granted | Denied
  │
  │ ④ 执行层 execute        跑注册项、写快照
  ▼
Fact[]  →  OBSERVATION / EXECUTION / VERIFICATION
```

| 层 | 输入 | 输出 | **不做什么** |
|---|---|---|---|
| ① 解析 | 原始字符串 | `Command{prefix, args}` | 不判断能不能做、不查权限、不读文件 |
| ② 编译 | `Command` + macro 表 | `AtomicOp[]` | 不访问任何资源；纯数据变换 |
| ③ 授权 | `AtomicOp[]` + grant | 允许/拒绝 | 不解释 macro；只认原子操作 |
| ④ 执行 | 已授权的原子操作 | 快照 / 进程 / 事实 | 不解析字符串 |

**为什么必须分四层**：任何一层把"解释"和"做"混在一起，都会出现"解释到一半已经动了手"。H1 要求执行与结论分开，这四层是它的结构落地。

---

## 2. ① 解析层：一套解析器管所有工具

**用户原话兑现**："工具解析就用 bash 的同款解析技术，前缀命令，然后看参数。"

### 2.1 文法（与 `bash` 的那份**完全相同**，只有一份）

```text
command := prefix arg*
prefix  := [A-Za-z0-9._-]+          # 命令名，不给路径（不允许 / 出现在前缀里）
arg     := word | '单引号串' | "双引号串"
word    := [^\s'"|&;<>()$`*?~#]+
```

拒绝：`|` `&` `;` `<` `>` `$` `` ` `` `(` `)` `*` `?` `~` `#` 换行、未闭合引号。
**注意**：因为是前缀文法，`command` 里**没有 argv[0] 是路径**的情形——`/usr/bin/ls -la` 会被拒（`prefix` 不许带 `/`）。要跑路径里的程序，必须先在注册表里给它一个前缀名。

### 2.2 一套解析器，四类解释器（**不是四套解析器**）

解析器只负责**分词**；分完词之后，由**该前缀的签名**决定"参数怎么读"：

| 签名种类 | 用于 | 例子 | 参数怎么读 |
|---|---|---|---|
| **位置参数** positional | `read` / `write` / `edit` / `todo` / `ls` / `cat` | `read src/main.py 200 100` | 按位置 |
| **标志 + 位置** flags | `grep` / `find` / `pytest` | `pytest tests/ -q -x` | 注册表声明允许哪些标志 |
| **子命令** subcommand | `git status` / `cargo build` | `git status --short` | 第一段是子命令，子命令各自一张参数表 |
| **路径列表** paths | `rm` / `mkdir` / `cp` | `rm a.txt b.txt` | 全部按路径规范化 |

**关键**：这四类共用**同一个 tokenizer**。区别只在"token 怎么填进字段"，不区别在"怎么切词"。用户要的就是这个。

### 2.3 原三元组的走向

`read` / `write` / `edit` **不再是独立的工具**，它们是**前缀**：

```text
read src/main.py
read src/main.py 200 100          # offset=200 limit=100
write notes/today.md '……内容……'   # 内容用引号串（支持换行）
edit src/main.py '旧片段' '新片段'
todo '读登录模块(done)' '修复空指针(doing)'
```

**保留 tool call 的理由**：内容含引号时的转义最容易出错；`write`/`edit` 的内容往往很长。
**所以**：**tool call 里的内容型参数直接给字符串**（不经过命令文法），**参数型参数走命令文法**。
即：`tool_call("write", {path: "a.md", content: "……"})` 与 `write a.md '……'` **编译后是同一组原子操作**。两条入口、一个中间层。

---

## 3. ② 编译层：macro 只是标注

### 3.1 一条 macro 的声明长什么样

```yaml
# 这是标注，不是可执行代码
macro: write
signature: [path:path, content:text]     # 位置参数的类型
expands_to:
  - op: read_file        args: [path]
  - op: write_file       args: [path, content]   # CAS 由原子操作自己保证
inverse: restore_snapshot
tags: [mutating]
```

| 字段 | 作用 |
|---|---|
| `macro` | 前缀名 |
| `signature` | 每个位置参数的类型（`path` / `text` / `int` / `choice`） |
| `expands_to` | **原子操作序列**——这是全部内容 |
| `inverse` | 逆元（01 §6.2），只在 macro 层声明 |
| `tags` | `readonly` / `mutating` / `external` 等，供授权层参考 |

**macro 不含代码、不含分支、不含权限判断。** 它只回答一件事：**这条命令等于哪几条原子操作。**

### 3.2 原子操作目录（内核只认这些）

| 原子操作 | 输入 | 权限类 | 说明 |
|---|---|---|---|
| `read_file` | 快照 + 路径 | 读 | 返回字节；机密判定在这里 |
| `list_dir` | 快照 + 路径 + 深度 | 读 | **`ls` 就是它**（用户 2026-10-30：ls 是读权限） |
| `stat_path` | 快照 + 路径 | 读 | 元数据（**也是泄漏面**） |
| `write_file` | 快照 + 路径 + 字节 + 期望指纹 | 写 | CAS；不符即 `superseded` |
| `delete_path` | 快照 + 路径 | 写 | 删，靠快照恢复 |
| `move_path` | 快照 + 源 + 目标 | 写 | 逆元是反向 move |
| `copy_path` | 快照 + 源 + 目标 | 写 | 逆元是快照恢复 |
| `run_exec` | **注册项** + argv | 执行 | 只跑注册表项，`shell=False` |
| `record_state` | 会话 id + 键 + 值 | **无** | `todo` 就是它 |

**七加二，一共九个。** 内核认识的动词就这么多。任何新命令要么展开成它们，要么进不来。

### 3.3 展开示例（这是 macro 的全部价值）

**用户关心的 `ls` 与 `grep`：**

```text
ls            → list_dir(快照, ".", 深度=1)                    # 读
ls -la        → list_dir(快照, ".", 深度=1, 含隐藏=真, 详细=真)  # 读
ls -R sub     → list_dir(快照, "sub", 深度=上限)               # 读
```

**`grep` 的展开直接暴露它为什么"没想好"**：

```text
grep 模式 a.txt        →  read_file(a.txt)            然后 按模式过滤   # 读 ✓
grep -r 模式 .         →  ?                                             # 读 9 还是 读 N？
grep -l -r 模式 .      →  ?                                             # 只需要 list_dir + 命中判定，不返回内容
```

- **单文件 `grep` 与 `read` 是同一个原子操作**，只是结果被过滤 → **必然是读权限**；
- **`grep -r` 需要遍历目录再逐个读**：返回内容 → 读权限，而且**每个文件的机密判定都要跑**；
- **`grep -l` 只返回文件名**，不返回内容 → 它其实是 `list_dir` + 命中判定，**暴露面小得多**。

这就是 §7 那个问题的真实形状：**不是"grep 算不算读"，而是"哪一种 grep"**。

**其余常用展开：**

```text
read a.md       → read_file(a.md)
write a.md X    → write_file(a.md, X, 期望指纹)
edit a.md 'A' 'B' → read_file(a.md) → 定位 → write_file(a.md, 新内容)
rm a.txt        → delete_path(a.txt)
mv a b          → move_path(a, b)
mkdir d         → write_file(d/, 占位)             # 目录在快照层是隐式的
pwd             → 常量 "/work"                      # 不是原子操作
todo '…'        → record_state(todo, …)            # 无权限
pytest -q       → run_exec(注册项[pytest], ["-q"]) # 执行
cargo build     → run_exec(注册项[cargo], ["build"])
```

---

## 4. ③ 授权层：只看原子操作

- 授权输入是 `AtomicOp`，**不是** macro、**不是**字符串、**不是**模型的原话（H2：输入里不含目标文本）；
- 一条 macro 展开成 N 条原子操作，**逐条判定**，任何一条拒绝 → 整条 macro 拒绝（**不做部分成功**，理由见 §5）；
- `record_state` 的权限类是 **"无"**，不是"写"——它不碰工作区（`todo` 因此可以默认开启）。

---

## 5. ④ 执行层：全有或全无

一条 macro 的原子操作**要么全生效，要么全不生效**。理由：部分成功会让模型看到一个它没预期的中间状态，而它没有任何办法描述"我做了一半"——那是一半的事实，比没有更糟。

实现上：原子操作先写 WAL，最后一次性落到快照（checkpoint 语义已有，见 03 §4.1）。

---

## 6. 语言支持（用户 2026-10-30）

**只注册这五种语言的编译器与库**：**Python 3 / Rust / TypeScript / Java / Go**。

这意味着允许清单里的工具类命令**只有**：

| 语言 | 注册项 | 允许的子命令 / 参数 |
|---|---|---|
| Python 3 | `python`、`pytest`、`ruff`、`mypy` | `python <工作区内脚本> [参数]`；`pytest [路径] [-q] [-x] [-k 表达式]`；`ruff check [路径]`；`mypy [路径]` |
| Rust | `cargo`、`rustc` | `cargo build` / `test` / `check` / `fmt` / `clippy`；`rustc <工作区内文件>` |
| TypeScript | `tsc`、`npm`、`pnpm`、`node`、`eslint` | `npm test` / `run <脚本>` / `install`；`tsc --noEmit`；`node <工作区内脚本>`；`eslint [路径]` |
| Java | `javac`、`java`、`mvn`、`gradle` | 编译与测试目标 |
| Go | `go`、`gofmt` | `go build` / `test` / `vet` / `fmt` |

**明确不注册**（不在五种语言里）：`gcc` / `clang` / `g++`（C/C++）、`ruby`、`php`、`dotnet`、`swift`、`cmake`（跨语言构建器，暂缓）。
**这条也顺带回答了 `python -c` 的问题**：`python` 的注册项只接受"工作区内脚本"作第一个位置参数，`-c` 不在允许集里。

---

## 7. 由这套分层直接得出、但仍需你拍板的三件事

| # | 事 | 现在的判断 | 为什么还不能定 |
|---|---|---|---|
| 1 | **`grep` 要不要注册** | 单文件 `grep` = 读权限（与 `read` 同一原子操作，必然可注册）；`grep -r` 要逐文件过机密判定；`grep -l` 只回文件名、暴露面最小 | 你还说没想好。**建议**：先只注册 `grep -l -r`（只给文件名），验证后再开 `grep -r`（给内容） |
| 2 | **路径参数属于哪个权限类** | `ls sub/` = 读（已定）；`rm sub/x` = 写；但 **`pytest sub/` 这种"程序读了一批文件"的调用**，其读权限是执行权限的一部分，还是另需读授权 | 这是三类权限的边界问题，涉及"执行权限是否隐含读权限" |
| 3 | **macro 展开成原子操作时，中间结果算不算事实** | 我的判断：**不算**。只有最终结果进 OBSERVATION；中间步骤进 trace（X-3），不进事实链 | 与 X-10（追溯优先于成本）有张力：中间步骤不留事实，只留 trace，够不够追溯 |

---

## 8. 这份文件与另外两份的关系

| 文件 | 管什么 |
|---|---|
| [tool-environment.md](tool-environment.md) | 模型**看到**什么（工具清单、返回、命令文法、可逆清单、虚/实边界） |
| 本文件 | 模型输出**怎么变成**内核指令（解析 → 编译 → 原子操作 → 授权 → 执行） |
| [minimal-tools-contract.md](minimal-tools-contract.md) | 每个工具的**字段级**参数与错误码（编译层之上的具体值） |

三份冲突时：**本文件的原子操作目录优先**——它定义了内核能做什么；另外两份是它的视图。
