# Reassay 抽象层级与模块边界

更新 2026-11-08。层级＝复杂度的包装，不是模块清单。

## 主干

设计顺序：先覆盖需求全集，再按**不同变化原因**抽模块；不是「更多模块」。

| 层 | 责任 | 变化原因 |
|---|---|---|
| L0 | 架构治理：判据、未决项、最小核心候选 | 人类裁决 |
| L1 | 目标 / 授权边界 | 产品语义 |
| L2 | 指认快照、内容寻址 | 存储格式 |
| L3 | 控制协调：动作三态、pending、租约、批语义 | 并发策略 |
| L4 | 能力、授权、效应边界：三类权限、工具注册表 | 能力范围 |
| L5 | 存史与对账：事实链、台账、git、快照 | 持久化实现 |
| L6 | 交互：网页（唯一产品面）、HTTP、鉴权（未实现：无 token） | 用户习惯 |

**产品内核（语义）**＝AB / 回测 / 历史回放 / snapshot 产出（见 00）；本文 L2–L5 是它的执行地基。`03-kernel.md` 沿用旧名，描述执行核心。

两条固定语义：**H6 五类内核语义不可借「抄现有方案」绕过**（只能人类提交 + 测试）；机制层面（SKIP LOCKED、租约、内容寻址、FTS 索引）可以直接抄成熟实现。

能力新增要说明：现有能力缺口、预期收益、runtime 组合复杂度、新增权限范围。

## 实现

| 层 | 模块（Go 主干，`go/*.go`） |
|---|---|
| L2 | `store.go`（append-only JSONL + 内容寻址对象库）、`world.go`（投影与提交） |
| L3 | `main.go` 的单写者 actor（`cmdCh` + `run`）、`retry.go`（失败三态与退避） |
| L4 | 能力闭表在 `cap_*.go`（注册表 = `capabilityTable`；写能力自带 `Inverse`）、`command.go`（文法与唯一的门 `Admit`）、`registry_*.go`（manifest / 授权范围）、`kernel.go` 的 `Authorizer` |
| L5 | `store.go` 的 `Verify` / `Seek` / 帧池、`exec.go`（调用记录）、`replay.go`（反事实重放）、`hlc.go`（消息 id） |
| L6 | `main.go` 路由 → `ui.go` / `brief.go` / `registry_ui.go`，`static/` 经 `go:embed` 进单 exe；**无 token 层**（只绑 127.0.0.1） |

依赖方向由测试钉住（单 package，没有跨包可见性）：`cap_*.go` 只拿 `Job`、不认识 `Server`；`exec.go` 是唯一调 `cap.Exec` 的地方；`store.go` 不认识能力。

## 分支细节

生长顺序、机制选型候选（durable execution / policy engine / vcs-and-replay）、全量需求到层级的映射见历史版本（git）。OS 强制执行归 OS 层，当前未接。
