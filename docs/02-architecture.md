# Reassay 抽象层级与模块边界

更新 2026-11-05。层级＝复杂度的包装，不是模块清单。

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
| L6 | 交互：网页（唯一产品面）、HTTP、token | 用户习惯 |

两条固定语义：**H6 五类内核语义不可借「抄现有方案」绕过**（只能人类提交 + 测试）；机制层面（SKIP LOCKED、租约、内容寻址、FTS 索引）可以直接抄成熟实现。

能力新增要说明：现有能力缺口、预期收益、runtime 组合复杂度、新增权限范围。

## 实现

| 层 | 模块 |
|---|---|
| L2 | `state.py` `objects.py` `persist.py`（append-only JSONL + git blob 对象库）；PG 后端 2026-11-04 已删 |
| L3 | `actions.py`（三态）、`tick.py` `pulse.py` `engine.py`（两次一组、每次看起跳）、`budget.py` |
| L4 | `tools/` 目录即注册表（一前缀一文件，写工具自带 `inverse()`）、`grants.py` `permissions.py` `secrets.py` |
| L5 | `facts.py` `evidence.py` `git_history.py` `commands.py` `rollback.py` |
| L6 | `api.py` → `server.py` → `serve.py`，`web/dist`，`access.py` 令牌→subject |

依赖方向由 `tests/test_module_boundaries.py` 静态钉住：`api` 不碰 socket、`server` 无 `main`、`rows` 不认识 `Gateway`、`command` 不认识 `Instruction`。

## 分支细节

生长顺序、机制选型候选（durable execution / policy engine / vcs-and-replay）、全量需求到层级的映射见历史版本（git）。OS 强制执行归 OS 层，当前未接。
