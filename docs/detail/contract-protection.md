# 内核契约 · FS/SQL 默认保护与 git 连携

更新 2026-11-16。从 [`../contract.md`](../contract.md) §9 拆出，入口仍是 contract 索引。本文不是决定、不排期。未决见 [`../open-questions.md`](open-questions.md)。

## 1. 已安装的保护

来源：用户 2026-11-15「FS/SQL 的默认保护，至少和 git 连携还是安装上吧（gitignore / attribute）」。**已安装**仓库根 `.gitattributes` / `.gitignore`；未改代码、未提交 git。

| 面 | 落点 | 规则 | 为什么 |
|---|---|---|---|
| **记录链** | `.gitattributes` | `**/events.jsonl binary -eol`（＝ `-text -diff -merge -eol`） | `seq` / `prev_hash` / `hash` 按**落盘字节**计算；CRLF→LF 规范化、文本 diff、三方合并都会改写字节，且 append-only 历史无法修复。原 `* text=auto eol=lf` 会把链当文本 |
| **脚本 / 工具定义 / 指令清单** | `.gitattributes` + `.gitignore` | 源码与脚本显式 `text eol=lf`；`!scripts/**`、`!data/commands.json`、`!data/fs/tools/**` | 「全脚本纳入 FS/SQL 保护」前提是脚本可审计、在保护域内；不得被 ignore 吞掉，也不得因 auto 探测漂移成 binary |
| **运行期状态根（链 + 受保护内容）** | `.gitignore` | `user/`、`.reassay/`、`*.reassay/`、`go/.world-*/` 等不入库 | 链与受保护内容是**运行期真相**，不是源码资产；git 不碰即保护。若为「备份」提交，checkout / merge 就成了第二份真相 |

**分工一句话**：git 只负责「**不改写链**」＋「**不吞掉脚本**」；受保护内容是任意 `(path, bytes)`，无法用扩展名枚举，靠 `.gitignore` 排除、不交给 git 管理，**不是遗漏**。链的完整性 / appendonly 仍由 `verify_chain` 与 [`../features.md`](features.md) F01 判定，git 不承担真相判定。

## 2. task 注册三项检查（设计，待开发）

全链路检查点是否如同声明一般存在、appendonly 保护、全脚本是否在 FS/SQL 保护域内 —— 可证伪判据见 `features.md` F15，机制未决见 `open-questions.md` G 组。**本节的 git 规则不等于那三项检查**：git 是仓库层默认保护，F15 是注册入口的门禁校验，两者不互相替代。

检查点 declare 的载体与格式（G1）、粒度（G2）、全脚本口径（G3）均未裁 ⇒ 不偷造 wire。用户 2026-11-17 方向：检查点是 macro，被 X 检查一轮后启动、结果落文件、叫醒工作的人；参考 LangGraph 的 state/node/checkpoint/interrupt。

## 3. C/C++（禁止）

用户 2026-11-16：代码库不允许存在 cpp。不接工具链、不预留接口、不改 `(path, bytes)` 模型。登记于 `open-questions.md` H 组。
