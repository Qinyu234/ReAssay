# 测试方法

更新 2026-11-08。

## 主干

四类工具回答四个不同问题，**不能互相替代**：单测验「这条路径对不对」；fuzz / 属性测试验「不变量在任意输入下还成立吗」；环形复杂度只作排序辅助、不是判决；变异测试验「测试能不能抓到被改坏的代码」。

判决规则：变异存活不等于代码错，但**「失败被读成成功」是硬闸门**——测试脚本自身报错必须让整轮作废，不能当成通过。

## 实现

```bash
bash go/build.sh            # 测试门禁 + 构建单 exe（含 -smoke）
cd go && go test ./...      # 30 文件 / 283 测试函数 / 9 fuzz / 2 bench，约 62 秒
cd go && go test -coverprofile cover.out -covermode atomic .
cd go && go test -fuzz FuzzCommandText -fuzztime 30s .
```

现状（2026-11-08）：语句覆盖 **90.5%**；`-smoke` 一次跑完整条闭环，任一判据不成立即非零退出。本工具链无 cgo，`-race` 跑不了——并发靠 `concurrency_test.go` 的线性不变量而不是竞态检测。

按问题的分布：

| 问题 | 落点 |
|---|---|
| 逆元真的能回滚吗 | `inverse_test.go`：逐原子跑正向、取记录里的逆元文本、解析、再跑、比世界 |
| 历史是不是一条链 | `journal_chain_test.go`、`delta_test.go`、`pool_test.go` |
| 拒绝/失败有没有被记录 | `lifecycle_test.go`、`retry_test.go`、`tombstone_test.go` |
| 并发会不会 fork | `concurrency_test.go`、`stress_test.go` |
| 任意输入下不 panic | `fuzz_test.go`（9 个目标）、`attack_test.go` |
| 列表是不是 O(n) | `bench_test.go` |

## 分支细节

Python 时代的 `pytest` / `mypy` / `radon` / `mutmut` 入口随 `src/`、`scripts/` 一起归档（`archive/python-kernel.tar.gz`、`archive/dev-scripts.tar.gz`），不再维护。变异测试的结论留在 [`../archive/2026-11-05-mutation-survivors.md`](../archive/2026-11-05-mutation-survivors.md)（过程产物，不是判据）。
