# 接口：两个，不是一套

更新 2026-11-05。

## 主干

内核接缝只有两条：**指令文本进，执行记录出**。界面（Edit / Brief / Assay / HTTP）把手势编译进这条缝，不发明第二套方言。

后端五步顺序固定：解析 → 授权 → 受控读写 → 记录 → 独立核验。写必须指认快照（CAS），旧值不符即 `superseded`，不原地覆盖。

## 实现

指令文法：`<prefix> <path> [args]`，前缀表由 `tools/` 目录决定。13 个前缀（读 4 / 写 9），见 03。行号统一 1-based；`insert p 1` 让新行成为第 1 行，`0` 是越界值。

大内容与二进制只带引用（`@from`）：记录里放 blob id，不塞正文；取段前过机密带。

HTTP（本地 127.0.0.1，token 在 `<state>/server.json`）：

| 面 | 路由 |
|---|---|
| 视图 / 快照链 | `GET /v1/view`、`GET /v1/snapshots?since=&until=` |
| 指令 | `POST /v1/commands` |
| 闭环 | `POST/GET /v1/backtests`、`/v1/experiments`、变体表 |
| 选仓库 / 时间段 | `GET /v1/repos`、`POST /v1/repos/select` |
| 回滚 | `GET /v1/rollback/plan`、`POST /v1/rollback` |
| 导出 / 快照文件 | `POST /v1/snapshots/{id}/exports`、`GET .../files/{path}` |
| 其它 | `/v1/search`、`/authority`、`/v1/approvals`、`/v1/health` |

**导出 ≠ fork**：`exports` 是 git worktree 把快照铺成文件副本，**不能继续执行**；能重跑的才叫 fork。新入口不收可执行代码：`swap` 只收 `capability` 与 `replaces`，新实现是「同能力的下一个登记版本 + 留痕」——否则该路由就是远程代码执行。

每条改世界的成功动作都带 `replay`：把这次改变压成最小指令组 + 依据的基线；不连续多处改动给多条，行号按执行到那步时的内容算。

## 分支细节

`edit` 三种形态、逆元构造、按时间定位、未解决问题（目录不是条目：建不了空目录、删不掉目录、不能递归复制）、`expected_sha256` vs `expected_blob` 未裁决，见历史版本（git）。
