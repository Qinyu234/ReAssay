# 现有实现与隐式知识

更新 2026-11-13。本文只登记**隐式知识**：不写下来，后来者（或三个月后的我）会重复犯错、白跑一轮的那类东西。
能从代码一眼看出的，不写；能靠编译器发现的，不写；**猜测、意图、路线图，不写**——那些在 00/02/03 与 ADR 里。

判据：一条知识若「写不写都必然会被重新发现」，删掉。

## 一、能力现状（一句话版）

`reassay agent|mcp-run <root> <script>` 跑一道 bash 形脚本，每条写指令成对入链，`undo` 反演，`verify` 比对世界与链。

| 面 | 已有 |
|---|---|
| 只读 | `cat` `ls`（无参） `grep PATTERN [GLOB]` `glob` `logq` `stat` |
| 写 | `echo >` `echo >>` `touch` `cp` `mv` `rm` `mkdir` `rmdir` |
| 行级 | `sed -i s///[g]` `Nd` `Nc`（1 起算） |
| 分支 | `if [ -e p ]; then … else … fi` |
| 控制 | `checkpoint` `restore` `trial` `records` `verify` `undo` |
| 明确拒绝 | 管道 `\|`、`$( )`、反引号、`&&`/`\|\|`、`bash/sh/python/curl/sudo/cargo` 转义 |

## 二、隐式知识（每条都曾让人跑错一轮）

**1. 世界＝文件集合，目录不在世界里。**
`(相对路径, 字节)`，`snapshot()` 只收普通文件。因此 `mkdir`/`rmdir` 在重放里是**空操作**，`verify` 仍成立。别试图给目录建状态——那会改世界模型、波及 0009。

**2. 删除是隐藏，不是移走。**
`rm` 只写标记，字节原地不动；`undo` 撤标记。隐藏集在**状态根**（子树外），四个出口共用：`read_bytes` / `exists_file` / `list` / `snapshot`。**只改一个出口＝删了还能读到**。

**3. 只读入口也必须挂隐藏集。**
`Engine::open_workspace` 就是干这个的。CLI 的 `list`/`read` 曾经直连 `FsWorkspace::open`，于是删掉的文件仍被列出。新增只读入口时照抄 `open_workspace`。

**4. `verify` 用严格相等，不是包含。**
`replay_internal_state` 比 `world == workspace.snapshot()`。**脚本文件放在世界目录里就会 `matched=false`**，看起来像 bug，其实是 log 外的文件。跑测试/演示时脚本要放在世界之外。

**5. 两条构造路径行为不同。**
`Engine::open` 挂隐藏集（`rm`＝标记）；`Engine::with_registry`（测试用）不挂，退回旧的对象库语义（复制字节再真删）。改动删除语义时两边都要想。

**6. 逆元在 `apply` **之前**算，取自前像。**
`execute` 先 `command.inverse(&workspace)` 再 `apply_command`。所以逆元描述的是「改之前」的状态；行级 `Edit` 的逆元因此必须写成 `from..from+新行数-1`。

**7. `echo` 不补换行，与 bash 不符。**
`echo a > f` 写的是 `a`，不是 `a\n`。多行累积会粘成一行（`echo a > f; echo b >> f` → `ab`）。`green_bash_surface_maps_to_fs` 目前**把这个偏差固化成预期**（断言 `"helloworld"`）。修它要同时改那条测试。

**8. `Append`/`Insert` 的逆元仍是整份文件。**
bash 没有表达「截断」的命令，所以没为它造动词；链大小随文件增长的口子目前只在这一处（`Edit`/`DeleteLines` 已是行级）。

**9. `sed` 的行号 1 起算，`0` 被拒。**
`0` 在 sed 里是特殊地址（第 1 行之前），本实现不支持，直接报错而不是静默当成第 1 行。

**10. 表面不是 shell。**
`machine::parse` 逐行解析、逐条执行；未识别动词让**整个脚本**在解析期失败（不是逐条各自报错）。这是当前与 bash 最大的行为差异。

**11. 注册件只留 bash 有的。**
`restore_path` 仍注册但**没有表面动词**——bash 没有 `restore`，它只供 `undo` 内部使用。新加指令前先问「bash 有吗」。

**12. 本机 `%TEMP%` 对子进程不可写。**
`cargo test` 会大面积假红，`libsqlite3-sys` 的 `cl.exe` 也会 D8050。跑之前把 `TEMP`/`TMP` 指到仓内目录。这条已经坑过两次。

**13. `sudo` 式语义：`sed Nd` 的往返有已知缺陷。**
删行后文件变短，逆元仍是 `Edit{from..to}`——在变短的文档上越界（`line range out of bounds`）。
正解：删行的逆元应是 **insert at `from-1`**，而不是 splice。修它要同时决定「内部逆元要不要注册」
（`Insert` 已按 bash 规则从表面移除，但逆元仍需被 admit）。
在修好前，`sed Nd` 可以删、但 `undo` 会失败并记一条 denial。

**14. `grep` 的「全局」是世界，不是全量历史；但世界底层是 git 形态的内容寻址存储。**
所以搜索要落在**我们的全局世界**上（一次扫描，省掉逐文件开销），
而不是把每条历史版本的全文都摊平——全局≠全量历史。底物是内容寻址对象（同 git），
因此 ripgrep 可以接到对象库上跑，而不是自己写遍历。
别把 `grep` 实现成「遍历 snapshot 再逐文件 read」——那既慢又和存储形态脱节。

**15. 执行模型仍与 bash 不同。**
`machine::parse` 整份解析；任一行不认识就让**整个脚本**失败，前面一行都不执行。
bash 是逐行执行、逐行报错。修正时要照顾 `if … fi` 跨行，不能天真按行切。
