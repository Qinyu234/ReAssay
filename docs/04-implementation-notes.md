# 现有实现与隐式知识

更新 2026-11-14。只登记不写下来会重复犯错的东西；能从代码看出的不写。

## 一、能力现状

FS 表面清单唯一来源：[`data/commands.json`](data/commands.json)。读命令写 `read/1` 证据行（世界不变）；写命令成对入链，`undo` 反演，`verify` 比对世界与链。

## 二、隐式知识

**1. 世界＝文件集合，目录不在世界里。**
`(相对路径, 字节)`，`snapshot()` 只收普通文件；`mkdir`/`rmdir` 在重放里是空操作，`verify` 仍成立。别给目录建状态——那会改世界模型（0009）。

**2. 删除是隐藏，不是移走。**
`rm` 只写标记，字节原地不动；`undo` 撤标记。隐藏集在状态根（子树外），`read_bytes`/`exists_file`/`list`/`snapshot` 四个出口共用。只改一个出口＝删了还能读到。

**3. 只读入口也必须挂隐藏集。**
用 `reassay::engine::open_workspace`（`Engine::open` 内部调它）；新只读入口照抄，别直连 `FsWorkspace::open`。

**4. `verify` 用严格相等，不是包含。**
`replay_internal_state` 比 `world == workspace.snapshot()`；脚本文件放在世界目录里会 `matched=false`，那是 log 外文件，不是 bug。

**5. 两条构造路径行为不同。**
`Engine::open` 挂隐藏集（`rm`＝标记）；`Engine::with_registry`（测试用）不挂，退回对象库语义（复制字节再真删）。改删除语义时两边都要想。

**6. 逆元在 `apply` 之前算，取自前像。**
`execute` 先 `inverse` 再 `apply`；行级 `Edit` 的逆元因此写成 `from..from+新行数-1`。

**7. `echo` 补换行；`|` 按引号判真假。**
`echo a > f` 写 `a\n`，`echo -n` 不补。未加引号的 `|` 是管道，加引号才是字面量。管道在内存里链式求值：首段产文本，中间段只认 `cat/grep/sort/uniq/cut/head/tail/wc`，末级可 `tee [-a] PATH...`；不落临时文件，也不起第二个进程。

**8. `Append`/`Insert` 的逆元仍是整份文件。**
`truncate` 是独立的 M 动词（前像前 N 字节，短则补零），不改这条口子；链随文件增长的口子只在这一处（`sed_subst`/`sed_delete` 已是行级）。

**9. `sed` 行号 1 起算，`0` 被拒。**
`0` 是 sed 的特殊地址（第 1 行之前），本实现直接报错，不静默当第 1 行。地址越过末行相反：静默不做（`2a`/`2i`/`2d`/`2c` 都一样）——bash 的地址不命中就是不命中。`a`/`i` 的文本会吃掉命令字母后的前导空白与一个 `\`（`2a X` 插 `X`）。

**10. 表面不是 shell：逐行执行，子集窄。**
坏行只停在该步，前序步已入链。不支持：`$(…)`/反引号、变量与通配展开、`for/while/case`、函数。重定向已通用（stdout 型动词 + `>`/`>>`，改世界动词拒绝）；引号已由 `shellwords` 统一，`cat "my file.txt"` 是一个参数。`;` 只在 `echo` 行按字面收下，其他行拒绝；`if` 条件认 `[ -e|-f p ]`/`[ ! -e p ]`，另有非 bash 别名 `test`/`exists`，新脚本别用。新动词前先问 bash 有没有同名同义。

**11. 注册件只留 bash 有的。**
`rm_undo` 只作内部指令供 `undo` 用，没有表面动词；bash 没有 `restore`。新加指令前先问 bash 有吗。

**12. 本机 `%TEMP%` 对子进程不可写。**
`cargo test` 会大面积假红，`libsqlite3-sys` 的 `cl.exe` 也 D8050；跑前把 `TEMP`/`TMP` 指到仓内目录。已坑过两次。

**13. 行级删除的逆元是「在 `from-1` 后插入」。**
删行后文档变短，用 `sed_subst{from..to}` 反演会越界；`sed_delete` 的逆元由已注册的 `sed_insert { after: from-1 }` 拼出。逆元可多步，别自造指令。

**16. `cd` 是解析期路径前缀，世界状态里没有 cwd。**
`cd sub` 后的相对路径在解析时展开成 `sub/...`；`cd` 不产生链记录、不需要逆元。代价：未取到的 `if` 分支里的 `cd` 仍影响后续行（bash 不会）。`pwd` 打印当前前缀（根为 `.`）；`/x` 按世界根下的 `x`。
