# FS 指令：bash 对照与可逆改写

更新 2026-11-14。本文只留规则；逐条清单（族、逆元、实现状态）唯一存放在 [`data/commands.json`](data/commands.json)。

前提：**FS 本身没有历史。** 可逆性只来自 `events` 与 `commands` 上的 forward/backward 配对；执行前算不出 backward 就拒在入口。

## 四族

| 族 | 语义 | 链 | 鉴权 |
|---|---|---|---|
| **R · Read** | 只读，世界不变 | 写 `read/1` 证据行 | `Cap::Fs` |
| **M · Mutate** | 改字节，有前像 | 成对入链 | `Cap::Fs` + Registry |
| **S · Structure** | 改命名空间 | 成对入链 | 同上 |
| **X · Exit** | 不可逆（真删/截断） | 无可逆对 | 0034 五步 |

## 1. 只读

R 族**不静默**：`cat/head/tail/wc/ls/grep/glob` 写一条 `read/1` 证据行（摘要＋长度，不存字节），世界不变。`diff` 目前裸读，尚未写 `read/1`。`stat` 不是表面动词，也没有实现。

`grep` 的「全局」＝**当前可见世界**，不是全量历史；搜索只扫可见快照。没有内容寻址对象库，`objects/` 只是无隐藏根时删除的回退。

当前缺口：`stat` 未实现；`ls -l` 因世界没有 mode 位而明确拒绝。`chmod`/`chown`/`ln` 不实现——它们要的状态不在 `(path, bytes)` 里，拒绝理由是 `not representable: the world is (path, bytes)`。

已补齐：`du`、`truncate -s N`、`grep -n`/`-i`、`ls -a`、管道 `|`（首段产文本，中间段只认 `cat/grep/head/tail/wc`，末级可 `tee`）。

## 2. 写

逆元在 `apply` **之前**、取自前像。`sed -i` 必须落成行级的 `sed_subst`/`sed_delete`，不能整份写入；行号 1 起算，`0` 被拒。`redirect_append`/`sed_insert` 的逆元仍是整份文件（`truncate` 现在是独立动词）。

`rm f` 只写不可见标记，字节原地不动；隐藏集在状态根（子树外），必须同时挂在 `read_bytes`/`exists_file`/`list`/`snapshot` 四个出口。

目录不在世界模型里：`mkdir`/`rmdir` 成对入链，但重放是空操作，`verify` 仍成立。

`mv` 是 rename，O(1)；当前**拒绝已存在的目标**，这是与 bash 的有意偏差，别写成覆盖。

## 3. 鉴权现状

- **文法门**：`Registry::admit` 只按指令 kind 检查是否注册。
- **Kernel 门**：`gate_instruction` 当前只拒绝 event-only 来源，不做路径/能力检查。
- **能力门**：`Cap::Fs` 只在脚本入口检查；`Engine::execute` 本身不接 `Caps`，`AuthTemplate` 也没接在这条路径上。
- **结构门**：跨目录 `mv`、非空 `rmdir` 的另审尚未实现；`rmdir` 只靠“目录非空则失败”。

X 族永远走 0034 五步；目前只有截断历史可用，`vacuum` 无实现。

## 4. 数据表

清单只在 [`data/commands.json`](data/commands.json)：`bash` 是表面拼写，`family` 是鉴权族，`inverse` 是 bash 层反向操作，`implemented`/`note` 记现状。

非 bash 的只读例外（如 `glob`）和内部指令（`restore` → `rm_undo`）在表中标 `not_bash`/`internal`；`restore` 没有表面动词，只供 `undo` 用。
