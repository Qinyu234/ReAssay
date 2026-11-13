# 现有实现与隐式知识

更新 2026-11-13。本文只登记**隐式知识**：不写下来，后来者（或三个月后的我）会重复犯错、白跑一轮的那类东西。
能从代码一眼看出的，不写；能靠编译器发现的，不写；**猜测、意图、路线图，不写**——那些在 00/02/03 与 ADR 里。

判据：一条知识若「写不写都必然会被重新发现」，删掉。

## 一、能力现状（一句话版）

`reassay agent|mcp-run <root> <script>` 跑一道 bash 形脚本，每条写指令成对入链，`undo` 反演，`verify` 比对世界与链。

| 面 | 已有 |
|---|---|
| 只读 | `cat` `ls [dir]` `grep PATTERN [PATH\|GLOB]` `glob` `head` `tail` `wc` `diff` `logq` `stat` `pwd` |
| 写 | `echo` `echo >` `echo >>` `touch` `cp` `mv` `rm` `mkdir` `rmdir` |
| 行级 | `sed -i s///[g]` `Nd` `Nc`（1 起算） |
| 分支 | `if [ -e p ]; then … else … fi` |
| 目录 | `cd`（解析期展开，不进世界状态） |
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

**7. `echo` 按 bash 补换行；`|` 要按引号判真假。**
`echo a > f` 写 `a\n`，`echo -n` 才不补。`echo hi | cat` 里未加引号的 `|` 是管道，
加引号才是字面量——所以解析 `echo` 不能整行当文本，必须先扫一遍引号外的 `|`（`has_unquoted`）。
管道本身没实现，扫到就整行降级为停步。

**8. `Append`/`Insert` 的逆元仍是整份文件。**
bash 没有表达「截断」的命令，所以没为它造动词；链大小随文件增长的口子目前只在这一处（`Edit`/`DeleteLines` 已是行级）。

**9. `sed` 的行号 1 起算，`0` 被拒。**
`0` 在 sed 里是特殊地址（第 1 行之前），本实现不支持，直接报错而不是静默当成第 1 行。

**10. 表面不是 shell：逐行执行，但语法子集窄。**
坏行只停在该步（前序步已入链），不再否决整份脚本。仍**不支持**：管道 `|`（只在引号外识别并拒绝）、
`;` 多语句、`$(…)`/反引号、变量与通配展开、`for/while/case`、函数。
`if` 支持（`else`/`fi`/`endif`），条件只认 `[ -e|-f p ]` 与 `[ ! -e p ]`。
新动词前先问「bash 有同名同义的吗」，否则它会变成仓库新词。

**11. 注册件只留 bash 有的。**
`restore_path` 仍注册但**没有表面动词**——bash 没有 `restore`，它只供 `undo` 内部使用。新加指令前先问「bash 有吗」。

**12. 本机 `%TEMP%` 对子进程不可写。**
`cargo test` 会大面积假红，`libsqlite3-sys` 的 `cl.exe` 也会 D8050。跑之前把 `TEMP`/`TMP` 指到仓内目录。这条已经坑过两次。

**13. 行级删除的逆元必须是「在 `from-1` 后插入」，不是 splice。**
删行后文档变短，用 `Edit{from..to}` 反演会越界。现在 `DeleteLines` 的逆元组合成
`Insert { after: from-1 }`，靠**已注册件**拼出来——逆元可以多步，但尽量别自造新指令。

**14. `grep` 的「全局」是世界，不是全量历史；但世界底层是 git 形态的内容寻址存储。**
所以搜索要落在**我们的全局世界**上（一次扫描，省掉逐文件开销），
而不是把每条历史版本的全文都摊平——全局≠全量历史。底物是内容寻址对象（同 git），
因此 ripgrep 可以接到对象库上跑，而不是自己写遍历。
别把 `grep` 实现成「遍历 snapshot 再逐文件 read」——那既慢又和存储形态脱节。

**15. 坏行＝`Step::Unsupported`，不是解析错误。**
解析期只有**结构错误**才 `Err`（`if` 不闭合、多余 `fi`）。其余都降级成一步
`Unsupported { line, command, reason }`：运行到此才停、写一条 denial、前面已成的步留在链里。
所以 `parse(...)` 对「未知动词」返回 `Ok`——测试若断言 `is_err()` 就写错了。
判据看 `report.ok` / `report.stopped_at`。未取到的分支里的坏行不会被碰到（bash 同样）。

**16. `cd` 是解析期路径前缀，世界状态里没有 cwd。**`cd sub` 之后的相对路径在**解析时**就展开成 `sub/...`（`under_cwd`），因此 `cd` 本身不产生链记录、
不需要逆元。代价：`cd` 写在未取到的 `if` 分支里**仍会**影响后续行（bash 不会）。
要修就得把 cwd 变成运行期状态＝进世界模型，代价远大于收益——这是有意的取舍。
`pwd` 打印当前前缀（根为 `.`）。路径以 `/` 开头一律按世界根解释。

**17. 决策点已入链（`plan/1`），时间旅行靠查表。**
`if` 走向、`sed` 命中行、`grep` 命中数、读前世界 hash，现在都以 `decision` 事件写进同一条链
（`plan::record_step`）。所以 `run` 不能再用裸 `machine::run`——它不记录；
入口 `mcp::run_script` / `complete::flush_bash` 走 `run_planned` + `record_step`。
新增执行入口时照抄这三行，否则那次执行在时间旅行里是瞎的。
`plan <script>` 只编译不执行；`plan-of <root>` 读回链里最后一个 plan。
`world_before` 只记不校，`plan` 过期检测还没做（见 ADR-0039「代价」）。

**18. 读也入链（`read/1`）；构建产物**不豁免**。**
`cat/head/tail/wc/ls/grep/glob` 都会写一条 `read/1` 事件：`{what}\t{摘要16}\t{长度}`。
只记摘要不存字节——同一 seq 的世界本来可重建，重复存是浪费；摘要足以证明「当时读到的就是它」。
**不要给 `target/`、`node_modules/` 这类目录开豁免**：一旦它们不进快照，
`verify` 的严格相等立刻崩（链里有、快照里没有）。正确的方向是**用我们的指令替换**工具行为
（影子工作区 → fs 指令），让它们照常入链；排除法只省空间，代价是可证性。

**19. 跑脚本是逃逸口：先扫文件，再决定要不要 spawn。**
`python FILE` / `node FILE` 是合法 bash 表面，但脚本能起任意进程、绕开整层拦截，
所以运行前必须静态扫描目标文件里的进程逃逸 API，命中即拒并写 denial。
扫描是 **denylist，不是沙箱**：`getattr`/字符串拼接这类写法能绕过它，因此它只是给诚实 agent 的减速带，
不是安全边界；真正的边界仍是进程沙箱。
