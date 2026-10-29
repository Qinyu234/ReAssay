# VCS 与重放机制实证：time travel 四问的候选材料

**版本：** 0.1
**日期：** 2026-10-28
**状态：** 证据核对，**不是设计**；"内核必须/可生长配件"是本调研的归类建议，**不是已批准的设计决定**
**对应判据：** [02-architecture.md](../02-architecture.md) §8 登记规则 #2（照搬需实证核对版本、许可证、平台差异）；[01-requirements.md](../01-requirements.md) §2.6 候选（最小核心 = 目标 + 授权边界 + 指认快照）、§6.2、§8.9
**排序依据（用户 2026-10-28）：** 可优化性优先 → time travel 是优化循环的底座；按四问排序——① snapshot 指认 ② fork 从历史继续 ③ 每次写可撤销 ④ op-log 重放

---

## 0. 四问总表

| 机制 | ① 指认 | ② fork | ③ 撤销 | ④ 重放 | 归类 |
|---|---|---|---|---|---|
| **jj operation log** | ✓（commit+op+view） | ✓（`jj new`、`--at-op` 后可继续写） | ✓（undo=反操作） | ✓（op log 即重放单位） | 通用基础件，**抄语义不抄本体** |
| **git worktrees** | ✓（v0 已抄对象寻址） | ✓（`add --detach`） | △（reflog 仅引用级） | ✗ | 通用基础件 |
| git reflog/notes/bundles/commit-graph | △/✗ 混合 | ✗ | △ | ✗ | 通用基础件（配件群） |
| **Fossil** | ✓（manifest 哈希） | ✓（多 checkout 各指 checkin） | ✓（checkout 级；commit 不可改） | ✗ | 通用基础件 |
| **Nix derivation** | ✓（store path 内容寻址） | ✗ | ✗ | ✓（重放=重建） | 通用基础件，借思想 |
| DVC / lakeFS | ✓ | △/△ | △ | △（run-cache） | 专用框架，只取思想 |

**内核归属建议（供裁决）：** fork / rollback / replay 的**语义**与快照指认属于内核圈；所有具体引擎本体都是**可生长配件**。

---

## 1. Jujutsu (jj) — 四问全中，但只抄语义

- **是什么**：git 兼容的 Rust DVCS。工作区自动快照成 working-copy commit；operation log 记录每次改库操作及其 view 快照；逐操作 undo/redo；`--at-op` 可读**并继续写**任意历史操作点（产生 divergent operation，显式报告）；`jj new <rev>` 无复制开新分支。
- **对应需要**：01 §8.9（time travel）、§6.2（每次写可撤销、并发多执行者、冲突显式化）、X-2/X-5/X-6/X-11。
- **成熟度**：v0.46.0（2026-10-07）；jj-vcs 组织；**Apache-2.0**；官方 Windows 二进制；**Python 无官方绑定**（CLI 或 Rust jj-lib 0.11.0）；0.x = API/格式不承诺稳定。证据：一手（release 页、operation-log 文档、GitHub API license）。URL：https://github.com/jj-vcs/jj/releases/tag/v0.46.0 、https://www.jj-vcs.dev/latest/operation-log/
- **可照搬/不照搬**：抄 op log 语义（每操作=记录+view 快照+父指针）、撤销=反操作、`--at-op` 继续写、divergent ops 冲突显式化；不照搬 CLI/revset/Rust 实现/进程依赖。
- **意外度**：kernel v0 的 JSONL 快照链 + 哈希事实链正在重新发明 jj op log 的大半语义。

## 2. git 原生机制：worktrees 是漏抄的 fork 原语

- **worktrees**：一仓库多 working tree，共享 objects/refs、各树独立 HEAD/index；`git worktree add --detach <commit>` 即"从历史快照 fork 独立工作区"；`--lock/--reason` 防误删。**v0 只抄了对象寻址，漏抄了 fork 原语。**（一手：git-scm 手册，git 2.56.0，GPL-2.0）
- **bundles**：pack+refs 头单文件，可 clone/fetch，支持 prerequisite 增量——01 §6.2"长间隔归档不拖慢高频写"的现成答案。
- **commit-graph changed-path Bloom**：免遍历回答"哪个快照动了哪个文件"——快照链长大后的查询索引。
- **notes**：`refs/notes/*` 外挂注释不改对象——H1/H3 证据挂载的成熟形态。
- **reflog**：只覆盖引用移动，不覆盖内容 diff——所以"每次写可撤销"仍需自研或抄 jj。

## 3. Fossil — "SQLite 单文件当对象库"的 20 年证明

- **是什么**：以 SQLite 为存储的完整 DVCS：仓库=单个 SQLite 文件（ACID），单可执行文件、原生 Windows；多 checkout 目录各指不同 checkin（fork）；checkout 级全部可 undo，**commit 不可撤销（无 rebase，有意设计）**；amend=追加修正记录不删原件。
- **对应需要**：§6.2 崩溃原子性、X-6（修正记录先例）、02 §3.1"L5≈文件数据库"的物理佐证。
- **成熟度**：2.28（2026-03-11），trunk 2.29 自跑；D. Richard Hipp；**2-clause BSD**；原生 Windows fossil.exe；仓库文件可用 Python sqlite3 直读（公开格式）。一手：官网 fossil-v-git 对比页、COPYRIGHT-BSD2.txt。
- **可照搬/不照搬**：抄"commit 不可撤销 / checkout 可撤销"分层（对应事实链不可改、快照可撤销）；不照搬 wiki/ticket/UI、autosync、SHA-3 细节。
- **意外度**："不改历史只加修正记录 + 本地改动全可 undo"与 X-6/§6.2 独立收敛。

## 4. Nix derivation — 只贡献"重放=重建"的判定

- **是什么**：derivation 把构建写成数据（显式输入集+builder+args+env），输出路径由输入闭包决定；同输入→同路径→免重建；fixed-output 校验失败=构建失败。
- **对应需要**：§8.9"重新执行"分支、X-3（输入必须显式列全）、03 §4.1 只存结果不存产生方式的空白。
- **成熟度**：Nix 2.35.4；NixOS 社区；**LGPL-2.1-or-later**；Linux/macOS 为主，Windows 原生支持有限（未核对）；无官方 Python 绑定。一手：nix.dev manual（store/derivation、content-address）。
- **可照搬/不照搬**：抄输入显式化（漏一个输入即构建不出——把 X-3 变成机械性质）与 fixed-output 校验；不照搬 store 语法/沙箱/Nix 语言。
- **意外度**：derivation 把"怎么建的"纳入寻址，使"重放"成为可判定问题。

## 5. DVC / lakeFS — 思想来源；lakeFS 已非开源

- **DVC**：现归 treeverse（与 lakeFS 同组织）；**Apache-2.0**；Python；活跃。git 存指针 + 内容寻址缓存（两字符前缀目录）；**run-cache 按（依赖哈希,命令）复用结果——"重放=重建"的最小实现就是一张哈希表**。注意其默认 MD5 只可作指纹不可作身份（X-4）。一手：doc.dvc.org internal-files、GitHub API。
- **lakeFS**：**自 1.87.0 起换 Business Source License 1.1（四年后转 Apache-2.0），当前不是开源**。zero-copy branching（分支不复制数据）的思想仍可抄。一手：repo LICENSE 原文、GitHub API license 字段。
- **教训（写进 02 §8 登记规则）**：**许可证是会漂移的事实**。"照搬"的许可证核对必须写成会过期、定期重核的条目，不能核一次永久转正。

---

## 6. 证据强度与未核对项

| 项 | 等级 |
|---|---|
| jj 版本/许可证/op-log 语义 | 一手（release 页、官方文档、GitHub API） |
| git worktrees/bundle/commit-graph/notes/reflog 语义 | 一手（git-scm 官方手册，2.56.0） |
| Fossil 版本/许可证/语义 | 一手（官网、COPYRIGHT-BSD2.txt） |
| Nix 版本/许可证/derivation 语义 | 一手（nix.dev manual、COPYING 原文） |
| DVC 组织归属与许可证 | 一手（GitHub API、doc.dvc.org） |
| lakeFS BSL 换证 | 一手（repo LICENSE 原文、GitHub API） |
| jj 社区 Python 绑定 | **未核对** |
| Nix 的 Windows 原生支持程度 | **未核对** |
| DVC 具体最新版本号 | **未核对** |
| lakeFS 服务端 Windows 支持 | **未核对** |

> **规则提醒**：本文件只是候选转正材料；哪条进入设计，还要过 02 §8 登记规则 #1（现有基础能力为什么做不到）与人类批准。"内核必须/可生长配件"的归类是调研建议，不是决定。
