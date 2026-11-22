# 文件系统、指令与链

> 本文是 File 起点的规范：世界怎么表示、Context Server 怎么把操作解析成原子
> 指令、哪些指令已注册、逆元怎么算、链与并发怎么保证。
>
> 「外部程序怎么跑、git/cargo 的效果怎么记」在 [`TOOLS.md`](TOOLS.md)；
> 模型与会话在 [`MODELSERVER.md`](MODELSERVER.md)。

## 0 范围

一个世界（world）是用户选定的真实工程目录，加一个状态目录 `.reassay/`。
文件系统只认世界内的路径；世界之外（`.git/`、`C:\`、`/etc`、同注册名的兄弟
项目）在模型眼里不存在。

```
<世界根>/
  go/  README.md  ...       真实文件；S 的可观察部分
  .reassay/                 状态目录，点开头，不在世界里
    chain.jsonl             只追加的哈希链
    hidden/                 rm 搬走的旧字节
    objects/                快照与外部程序前像
    pending.json            崩溃窗口记号
    lock                    跨进程写锁
    hlc.json                逻辑时钟
    node                    节点标识
    tmp/                    外部程序临时目录
```

## 1 世界模型

### 1.1 Path、File、Line

| 概念 | 表示 | 规则 |
|---|---|---|
| Path | 世界相对路径，`/` 分隔 | 非空；不能是绝对路径；不能用 `.`/`..`；不能有点开头段 |
| File | `Path ⇀ Bytes` | 同一时刻一条 Path 只有一份可见字节 |
| Line | File 的行视图 | 行号不是身份；逆元按内容锚定，不按行号硬绑 |

路径段还禁止：`:`（NTFS 数据流）、尾随空格/句点、8.3 短名形状（`foo~1.txt`）、
NUL/控制字符、非法 UTF-8、Windows 保留设备名（`CON`、`PRN`、`AUX`、`NUL`、
`COM1..9`、`LPT1..9`、`CONIN$`、`CONOUT$`）。理由只有一条：**Path 必须单射**，
两个不同的 key 不能落到同一个文件上。

点开头的路径（`.git/`、`.env`、`.reassay/`）一律在世界之外：既列不出，也解析
不到。这不是权限，是命名空间规则。

### 1.2 三个集合

| 符号 | 是什么 | 位置 |
|---|---|---|
| `S` | 世界的文件字节：`Path ⇀ Bytes` | 工程目录（不含点开头路径） |
| `H` | 隐藏集：`fs.rm` 搬走的旧字节 | `.reassay/hidden/` |
| `O` | 对象库：快照、前像、`fs.rm_undo` 的兜底字节 | `.reassay/objects/` |

可观察等价 `≈` 只比较 `S`。`H` 完整性和 `O` 可用性是单独的前提；`ext.*` 的效果
根本不在 `S` 里。

### 1.3 伪装根

模型看到的是虚拟根 `/<owner>/<project>`，不是宿主绝对路径。规则见
[`NAMESPACE.md`](NAMESPACE.md)。链、快照、错误消息只记世界相对路径；`pwd` 是
唯一显示虚拟路径的地方。

## 2 Context Server：解析与原子指令

### 2.1 两段职责

Context Server 不是「一个执行 shell 的函数」，它有两段：

```
① 解析（parse）
   输入：用户操作 / bash 脚本 / 工具参数
   输出：ParsedOp{raw, argv, cwd, reads, writes, atoms[]}
   副作用：只读世界、不写世界

② 执行（apply）
   输入：atoms[]（fs.* / ext.*）
   前置：逆元全部算得出来；未注册的名字在这里被拒
   输出：链记录 + 世界新状态
```

解析与执行分开的原因：解析可以失败、可以预演、可以只读；执行必须过门。把两段
揉在一起，就会出现「解析到一半已经改了世界」。

### 2.2 对应关系必须落关系数据库

**一条 raw command 与它展开的原子指令之间要有可查询的对应关系，存关系数据库。**
链是哈希链，适合证明「发生过什么」，不适合做关系查询；两者分工：

| 表 | 主键 | 关键列 |
|---|---|---|
| `commands` | `command_id` | session_id, call_id, raw, cwd, created_at |
| `command_atoms` | `(command_id, atom_index)` | atom_id, kind, path, args_digest |
| `atoms` | `atom_id` | kind, forward_json, inverse_json, record_seq |

链记录通过 `record_seq` / `atom_id` 关联；`call_id` 关联会话里的工具调用。
这样能回答三个问题：

1. 这条链记录是哪条用户操作产生的？
2. 这条操作展开成了哪些原子？
3. 同一个 `call_id` 下，哪些原子成功了、哪些失败了？

**这是设计义务，不是现状。** 当前实现只有链上的 `call`/`group` 与会话里的
`tool_call_id`，没有 `commands` / `command_atoms` 表。先定 schema，再谈执行；
没有这张表，「解析完再执行」仍然只能靠日志猜。

### 2.3 支持的 Bash 子集

不是完整 bash。词表封闭；认不出的语法直接拒绝，不降级到真 shell。

| 动词 | 作用 | 备注 |
|---|---|---|
| `echo` | 输出/重定向写入 | `>` / `>>` 产生写原子 |
| `cat` | 读文件 | 可进管道 |
| `ls` | 列目录 | 只读 |
| `grep` | 按行匹配 | 可进管道 |
| `head` | 取前几行 | 可进管道 |
| `tail` | 取后几行 | 可进管道 |
| `wc` | 计数 | 可进管道 |
| `find` | 列路径 | 只读；不执行 `-exec` |
| `diff` | 比较两个文件 | 只读 |
| `pwd` | 显示虚拟 cwd | 只读 |
| `touch` | 创建空文件/更新时间 | 创建型写 |
| `rm` | 移入隐藏集 | 逆元是 `fs.rm_undo` |
| `rmdir` | 删空目录 | 逆元是 `fs.mkdir` |
| `mkdir` | 建目录 | 不建父目录（除非 `-p`） |
| `cp` | 复制 | 目标父目录必须存在 |
| `mv` | 改名 | 跨目录同世界 |
| `sed` | 行替换/插入/删除 | 只支持 `-i` 的受控子集 |
| `cd` | 改视角 | 不产生链记录，`δ(cd)=∅` |

管道动词（只读，出现在 `|` 右侧）：`cat`、`grep`、`sort`、`uniq`、`cut`、
`head`、`tail`、`wc`。

算子：`;`、`&&`、`||`、`|`、`!`、`(`、`)`、`{`、`}`。`&&` / `||` 的逆元是
条件逆元，作用在已执行序列上，不在语法树上；`!` 只反转退出码；括号不产生自己
的链记录，里面的原子共享同一个 group。

显式拒绝：`&`、`!!`、`$()`、`${}`、反引号、`2>`、`<<`、`printf`、`tee`、
通配扩展中的 `*` / `?` / `[`。拒绝的理由是「认不出就拒绝」，不是「以后再说」；
悄悄降级到真 shell 会让所有逆元承诺失效。

### 2.4 一次工具调用经过什么

1. 模型给出 `tool_call{id, name, args}`；
2. Context Server 解析脚本，得到 raw 与原子；写原子抢票号；
3. 每个写原子：算逆元 → 应用 → 追加链记录（带 `call`/`group`/`stamp`）；
4. 读原子只落会话读凭据（路径、摘要、行数），链一条不加；
5. 结果回给模型，会话追加 `tool` 事件。

## 3 指令注册表

### 3.1 注册项

目标形态：

```go
type OpSpec struct {
    Name    string   // "fs.splice"
    Version int      // 改逆元含义必须 +1
    Args    Schema   // 参数形状，用于校验，不用于执行
    Check   func(op Op, w World) error   // 前置条件
    Inverse func(op Op, prior Snapshot) (Op, error)
    Proof   []string // spec/*.dfy 里的引理 id
    Test    string   // 兜底测试
}
```

当前内核还没有 `OpSpec` 表；已落地的是「封闭词表 + 测试卡口」：
`world.Kinds()` 给出 17 个名字，`go/cases/ops.go` 的 `opLaws` 为每个名字登记
定律、粒度、锚点、残留、证明和测试。卡口不是注册表，但它保证了「新增一种指令
却不说明逆元靠什么成立」会红。

### 3.2 注册规则

| # | 规则 | 现状 |
|---|---|---|
| R1 | 未注册的名字不能执行，也不能入链 | ✅ `Op.Inverse` / `Op.Apply` 的 `default` 在任何写之前拒绝 |
| R2 | 注册表属于内核；模型与视图不能注册 | 🚧 没有生产注册入口，也没有内核强制 |
| R3 | 链记录带 `op` 名与 `version`；撤销校验版本 | ⛔ 有 `pairs[].forward.kind`，没有 `version` |
| R4 | 每种指令的逆元定律是一条证明义务 | 🚧 15 种世界指令有证明；2 种效果显式不证 |
| R5 | 注册项必须写清 Law / Granularity / Anchor / Residual / Why | ✅ `checkOpLaws` 逐条查 |
| R6 | 已证的必须能在 `spec/` 找到 lemma；有测试的必须能找到函数 | ✅ `checkSpecReferences` / `checkTestReferences` |
| R7 | 词表与注册表双向一致 | ✅ `checkOpRegistry` |

### 3.3 已注册的 17 种

**17 = 15 种世界指令 + 2 种世界外效果。**

| Kind | 参数 | 语义 | 逆元 |
|---|---|---|---|
| `fs.redirect` | `path`, `content` | 整文件写 | 前像；原本不存在则 `fs.unlink` |
| `fs.redirect_append` | `path`, `content` | 追加 | 写回追加前整段 |
| `fs.sed_subst` | `path`, `from`, `to`, `content` | 行替换 | `fs.sed_restore`（内容锚定） |
| `fs.sed_insert` | `path`, `after`, `content` | 行插入 | `fs.sed_restore`（删除插入块） |
| `fs.sed_delete` | `path`, `from`, `to` | 行删除 | `fs.sed_restore`（插回） |
| `fs.sed_restore` | `path`, `pre`, `post`, `anchor`, `hint` | sed 的补偿 | 反向 `fs.sed_restore` |
| `fs.splice` | `path`, `off`, `drop`, `content` | 字节窗口替换 | `fs.splice_restore` |
| `fs.splice_restore` | `path`, `pre`, `post`, `off`, `hint` | 字节窗口还原 | 反向 `fs.splice` |
| `fs.rm` | `path` | 搬进隐藏集 | `fs.rm_undo`（校验前像摘要） |
| `fs.rm_undo` | `path`, `pre` | 从隐藏集/对象库取回 | `fs.rm` |
| `fs.unlink` | `path` | 真删除（创建型写的逆元） | 写回前像；原本不存在则空操作 |
| `fs.cp` | `src`, `dst` | 复制 | 目标前像；原本不存在则 `fs.unlink` |
| `fs.mv` | `src`, `dst` | 改名 | 反向 `fs.mv` |
| `fs.mkdir` | `path` | 建目录 | `fs.rmdir` |
| `fs.rmdir` | `path` | 删空目录 | `fs.mkdir` |
| `ext.effect` | `note`, `path` | 世界外效果已发生；正元是空操作 | `ext.effect_undo`（只拒绝） |
| `ext.effect_undo` | `note`, `path` | 效果的补偿占位 | `ext.effect` |

### 3.4 逆元依据

| Kind | 定律 | 粒度 | 锚点 | 残留 |
|---|---|---|---|---|
| `fs.redirect` | exact | bytes | 路径 + 前像字节 | 父目录、mode/mtime |
| `fs.redirect_append` | exact | bytes | 路径 + 追加前整段 | 父目录、mode/mtime |
| `fs.sed_subst` | compensate | lines | 行号 + 记录的行内容 | mode/mtime |
| `fs.sed_insert` | compensate | lines | 插入位置 | mode/mtime |
| `fs.sed_delete` | compensate | lines | 行号 + 记录的行内容 | mode/mtime |
| `fs.sed_restore` | compensate | lines | 锚点行必须等于 post | mode/mtime |
| `fs.splice` | exact | bytes | 字节偏移 + post 内容 | 窗口外字节、mode/mtime |
| `fs.splice_restore` | exact | bytes | post 唯一位置（hint 消歧） | 有歧义就拒绝；mode/mtime |
| `fs.rm` | exact | paths | 路径 + 前像摘要 | 隐藏集必须完整；mode/mtime |
| `fs.rm_undo` | exact | paths | 路径 + 前像摘要 | 摘要不符即拒绝 |
| `fs.unlink` | exact | paths | 路径 + 前像字节 | 不进隐藏集；mode/mtime |
| `fs.cp` | exact | bytes | 目标路径 + 目标前像 | 目标父目录、mode/mtime |
| `fs.mv` | exact | paths | 源/目标成对 | 目标隐藏标记会被清掉；mode/mtime |
| `fs.mkdir` | exact | tree | 路径 | 目录不在 `S` 模型里 |
| `fs.rmdir` | exact | tree | 路径 | 目录不在 `S` 模型里 |
| `ext.effect` | compensate | paths | 资源标识（HEAD / 镜像 id / 请求行） | 只记标识不记内容；补偿是动作 |
| `ext.effect_undo` | compensate | paths | 同上 | 不执行动作；撤销时大声拒绝 |

「exact / compensate」不是形容词：`exact` 要求在 `≈` 下回到原状态；
`compensate` 只要求在声明的粒度 `g` 上成立，`g` 之外必须在 `Residual` 里点名。
字节粒度 + 无残留的 `compensate` 会被判成自相矛盾。

### 3.5 新增一种指令

1. `world.Kind` 加常量，加进 `Kinds()`；
2. `Op.Apply` 与 `Op.Inverse` 都实现；未知名字落到 `default` 拒绝；
3. `cases.opLaws` 加一行：Law / Granularity / Anchor / Residual / Why；
4. 能证的：在 `spec/` 加 lemma，把 `Spec` 指过去；
5. 不能证的：`Proven:false`，在 `Why` 写清靠什么兜底；
6. 加一条真实存在的测试，把 `Test` 指过去；
7. 同步本文 §3.3 与 `world.Kinds()`（`TestVocabularyIsDocumented` 会红）；
8. 跑 `go test ./cases -run TestOpRegistry` 与 `pwsh -File spec/verify.ps1`。

## 4 逆元、补偿与撤销

### 4.1 正逆对

一条链记录是 `Pair{Forward, Inverse}` 的列表。逆元在**应用之前**算出：

```
Inverse(w) 读旧字节
   ├─ 算不出 → 不 Apply，不写链
   └─ 算得出 → Apply → 整组 Append
```

逆元按**内容锚定**（旧字节、行内容、路径 + 摘要），不绑行号：别人插过行之后，
行号会指错。`fs.splice` 的空插入无法定位，直接拒绝；`fs.sed_restore` 的锚点行
对不上也拒绝，不猜。

### 4.2 补偿定律

```
pre(s, op)  ⟹  apply(apply(s, op), comp)  ≈_g  s
```

- `g ∈ {bytes, lines, paths, tree}`；
- `g` 上必须是等式，不是「差不多」；
- `g` 之外没恢复的东西写进 `Residual`；
- 空着 `Residual` 写「compensate」会被 `checkOpLaws` 拒绝。

### 4.3 撤销

- `undo` 是一条**新记录**（`kind:"undo"`），内容是这次应用的逆元；再撤一次就是
  重做。
- 只撤链尾：`undo -n` 撤最后 n 条；`undo -last` 撤链尾同一 `group` 的连续段；
  `undo -g <group>` 只认链尾那一组，别的位置拒绝。
- 撤销记录落在自己的组里（`undo@<seq>`），避免连续两次 undo 被当成一组。
- 撤销前先 `Verify()` 整条链，失败就一条都不撤。
- 撞上 `ext.effect` 时拒绝，并打印补偿命令；不自动执行（`git reset --hard`
  会吃掉未提交改动，不能由撤销偷偷跑）。

### 4.4 崩溃窗口

改文件和入链是两步，中间没有事务。当前处理是「承认 + 标记」：

1. 动世界之前 `chain.Begin(cmd)` 写 `pending.json`（命令 + 时刻，落盘）；
2. 改完并入链之后 `chain.End()` 删掉；
3. 下次 `Open` 发现记号还在 → 报「上一次执行没走完」，拼进下一轮 system，并写
   一条 `notice`；
4. 留不下记号就**不许动世界**；确认一个字节都没动的失败会撤掉记号。

真正的修复需要 intent 表 + 启动对账；现在不做，也不假装。

## 5 链

链是 `<世界根>/.reassay/chain.jsonl`，只追加。每条记录：

| 字段 | 含义 |
|---|---|
| `seq` | 从 1 开始，连续 |
| `time` | 墙上时间（给人看） |
| `stamp` | HLC 戳（给跨设备排序） |
| `cmd` | 人可读命令/来源 |
| `pairs` | `forward` / `inverse` 数组 |
| `group` | 一次复合执行的分组号，撤销单位 |
| `call` | 模型那次工具调用的 id |
| `actor` / `owner` | human / model / external；spawn 时分配 |
| `hash` | 覆盖除 `hash` 外每个字段的摘要 |

保证：

1. 摘要覆盖除 `Hash` 外每个字段（含 `actor`/`owner`）；改字节、换顺序、删中间
   都能被 `Verify` 抓出。
2. 尾部截断不算篡改（那是崩溃）；要发现它需要带外锚点。
3. 追加前先验旧链；坏链不追加。
4. 写入后 `fsync`；提交即持久。

## 6 并发

### 6.1 两条执行路径

| 路径 | 机制 | 作用域 |
|---|---|---|
| 门（`kernel.Apply` / `WriteFile` / `Reconcile`） | 进程内互斥 + `.reassay/lock` + 组原子 + CAS | 保存、补账、受控写 |
| 文件管理器（`filesystem.Run`） | 写原子抢票号 + 读写锁 + 屏障 | agent / 工具调用 |

票号保证**同一进程内**写原子全序；读原子之间并行；一次调用开始前过屏障，读得
见更早的写。`cd` 不占写锁（`δ(cd)=∅`）。

### 6.2 线性化点

| 对象 | 线性化点 | 保护 |
|---|---|---|
| 一组世界改动 | `chain.AppendAtomMeta`（锁内、`fsync` 后返回） | 进程互斥 + 文件锁 |
| 一条文件管理器原子 | 票号轮到的 `chain.AppendAtom` | 票号 + 读写锁 |
| 一次保存 | `checkBase` → `applyLocked` | 文件锁 + CAS |
| 一次撤销 | `appendRecord` | 目前没有文件锁 |
| 会话事件 | `store.Session.Append` 的 SQL 事务 | SQLite WAL / PG 事务 |
| 模型请求 | `modelserver.begin(id,digest)` 的回执 | 进程内 single-flight + 回执 |

### 6.3 当前边界

设计目标是「只有一个门」。现在实际存在多条写入口：

| 路径 | 谁在用 | 过门锁吗 |
|---|---|---|
| `kernel.Apply` / `WriteFile` / `Reconcile` | host 保存、补账 | 有 |
| `filesystem.Run` | agent、`cmd/msg`、上下文推导服务的工具执行 | **没有** |
| `chain.UndoN` | `cmd/undo` | **没有** |

这不是措辞问题：两个进程同时写同一棵树时，票号只在各自进程内有效，链可能交错。
修法是 `filesystem` 全部改走 `kernel.Apply`，并把撤销收进端点。在完成之前，
「单写者」「组内原子」只对门路径成立。

## 7 证据

| 证据 | 覆盖 | 怎么跑 |
|---|---|---|
| Dafny 99 个验证单元 | 帧、逆元/补偿、帧条件、δ 有限、序列撤销、反例 | `pwsh -File spec/verify.ps1` |
| Go 往返测试 | 17 种 Kind 的 apply → inverse → 字节/行/路径比对 | `go test ./world ./filesystem` |
| 十二格用例 | 六门语言 × 修复/重构，验完再撤回种子 | `cd go && go run ./cmd/cases` |
| probe | 规格与实现的已知偏差 | `cd spec/probe && go run .` |

**证了什么、没证什么**：字节级 15 种世界指令有模型；sed 是行粒度补偿；目录在 `S`
上恒等；失败路径被建模成 no-op，证不了「失败时世界不变」；世界外效果不进模型。
详见 [`../spec/README.md`](../spec/README.md)。
