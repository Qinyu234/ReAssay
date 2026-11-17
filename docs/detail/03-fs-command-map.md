# FS 指令：bash 对照与可逆改写

更新 2026-11-14。本文只留规则；逐条清单（改不写入受保护内容、逆元、实现状态）唯一存放在 [`data/commands.json`](../data/commands.json)。

前提：**FS 本身没有历史。** 可逆性只来自 `events` 与 `commands` 上的 forward/backward 配对；执行前算不出 backward 就拒在入口。

## 三个事实

每个动词只定三件事：**改不写入受保护内容**（`writes`）、**有没有逆元**（`inverse`）、**能不能表示**（`rejected`）。组合起来只有四种处理：

| 情况 | 链 | 鉴权 |
|---|---|---|
| 只读，`writes=false` | 写一条 `read/1` 证据行 | `Cap::Fs` |
| 写入受保护内容，有逆元 | 成对入链 | `Cap::Fs` + Registry |
| 写入受保护内容，没有逆元 | 指令 + 授权审计 | 0034 五步（人类 only） |
| 不可表示，`rejected` | 不入链 | 入口直接拒 |

## 1. 只读

只读**不静默**：`cat/head/tail/wc/ls/grep/glob/diff/find` 写一条 `read/1` 证据行（摘要＋长度，不存字节），受保护内容不变；`diff` 的两个操作数各写一条。

`grep` 的「全局」＝**当前可见世界**，不是全量历史；搜索只扫可见快照。内容寻址对象库在 `<state>/objects/`（`blobs/` + `links/`）；`reassay objects-grep` 扫 blob（见 [`objects`](../../src/objects.rs)）。

当前缺口：`ls -l` 因世界没有 mode 位而明确拒绝。`chmod`/`chown`/`ln` 不实现——它们要的状态不在 `(path, bytes)` 里，拒绝理由是 `not representable: the world is (path, bytes)`。`stat` 同理：它的默认输出是 mode/owner/时间戳，能给的只有字节数（`wc -c`）与在不在（`ls`），编一份少两行的 `stat` 只会骗脚本。

已补齐：`find [DIR] [-name GLOB]`（`-name` 只匹配基名、`*` 不跨 `/`；目录不在(path, bytes) 内容模型里，故只列文件；输出带给定前缀，按路径排序而不是目录序）、`du`、`truncate -s N`、`grep -n`/`-i`/`-v`、`ls -a`、管道 `|`（首段产文本，中间段只认 `cat/grep/sort/uniq/cut/head/tail/wc`，末级可 `tee [-a] 多目标`）。

## 2. 写

逆元在 `apply` **之前**、取自前像。`sed -i` 必须落成行级的 `sed_subst`/`sed_delete`/`sed_insert`，不能整份写入；行号 1 起算，`0` 被拒，地址越过末行静默不做（`d`/`c`/`a`/`i` 都一样，bash 的地址不命中就是不命中）。`redirect_append`/`sed_insert` 的逆元仍是整份文件（`truncate` 现在是独立动词）。

`rm f` 只写不可见标记，字节原地不动；隐藏集在状态根（子树外），必须同时挂在 `read_bytes`/`exists_file`/`list`/`snapshot` 四个出口。

目录不在(path, bytes) 内容模型里：`mkdir`/`rmdir` 成对入链，但重放是空操作，`verify` 仍成立。

`mv` 是 rename，O(1)；当前**拒绝已存在的目标**，这是与 bash 的有意偏差，别写成覆盖。

## 3. 鉴权现状

- **文法门**：`KindSet::admits` 只按指令 kind 检查是否注册。
- **Kernel 门**：`gate_instruction` 当前只拒绝 event-only 来源，不做路径/能力检查。
- **能力门**：`Cap::Fs` 只在脚本入口检查；`Engine::execute` 本身不接 `Caps`，`AuthTemplate` 也没接在这条路径上。
- **结构门**：跨目录 `mv`、非空 `rmdir` 的另审尚未实现；`rmdir` 只靠“目录非空则失败”。

没有逆元的操作一律先过 0034 五步；能执行的目前只有 `history truncate`，`vacuum` 没有实现。

## 4. 数据表

清单只在 [`data/commands.json`](../data/commands.json)：`bash` 是表面拼写，`writes` 记改不写入受保护内容，`inverse` 是 bash 层反向操作，`implemented`/`rejected`/`note` 记现状。

非 bash 的只读例外（如 `glob`）和内部指令（`restore` → `rm_undo`）在表中标 `not_bash`/`internal`；`restore` 没有表面动词，只供 `undo` 用。
