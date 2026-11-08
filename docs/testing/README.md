# 测试方法

更新 2026-11-08。

## 主干

五段，回答五个不同问题，**不能互相替代**：

| 段 | 问题 | 判据 |
|---|---|---|
| 格式 + vet | 还像不像 Go | 有输出即红 |
| 契约测试 | 有没有测试失败 | 任一失败即红 |
| 覆盖 | 哪些语句从没跑过 | 报告 + 地板（默认 85%） |
| fuzz | 不变量在任意输入下还成立吗 | 9 个目标逐个跑，任一崩即红 |
| 变异 | **测试能不能发现代码被改坏** | 有存活变异体即红 |

判决规则：变异存活不等于代码错，但**「失败被读成成功」是硬闸门**——脚本自身报错必须让整轮作废，不能当成通过。

## 实现

```bash
bash go/quality.sh                   # 五段全跑，fuzz 每个目标 3 秒
bash go/quality.sh 10s               # 更长的 fuzz
SKIP_MUTATION=1 bash go/quality.sh   # 只跑前四段
CC_ALL=1 bash go/quality.sh          # 打印每个函数的环复杂度
```

CI 跑同一套东西：`.github/workflows/quality.yml`（ubuntu + windows）每次推与 Pull Request 跑前四段，main 与手动触发加跑变异体。本地没有 CI runner 时用 Git Bash。Windows 上 `bash` 可能指向 WSL（那里没有这套工具链）：

```powershell
& "C:\Program Files\Git\bin\bash.exe" go/quality.sh
```

- 覆盖报告：`go/coverprofile.out`（不入库）
- 变异：`go/mutation_test.go`，`REASSAY_MUTATE=1 go test -run TestMutants .`。先跑一次未变异的副本确认基线是绿的（否则「全都被杀死」可能只是副本本身跑不起来），再把每个变异体打到 `.tools/mutwork-<pid>/` 里的独立副本，4 路并行；工作树不动
- 环复杂度：`go/cc_test.go`，随普通 `go test` 一起跑，`-v` 时打印。**它是报告不是闸门**：复杂函数是重构候选，不是测试失败

现状（2026-11-08）：26 个生产文件 10,081 行 / 41 个测试文件 11,476 行、345 个测试函数 + 9 个 fuzz + 2 个 bench；语句覆盖 **90.5%**；变异体 25 个（4 路并行）。本工具链无 cgo，`-race` 跑不了——并发靠 `concurrency_test.go` 的线性不变量而不是竞态检测。

按问题的分布：

| 问题 | 落点 |
|---|---|
| 逆元真的能回滚吗 | `inverse_test.go`：逐原子跑正向、取帧里的 `backward_cmd`、用生产解析器解析、再跑、比世界 |
| 文本门挡住了什么 | `commands_test.go`：越界路径、未声明的 `@flag`、控制字符、超大文本都在入史之前被拒；`@manifest` 只能选该词已有的版本，且选完照常按版本授权 |
| 历史是不是一条链 | `journal_chain_test.go`、`delta_test.go`、`pool_test.go` |
| 拒绝/失败有没有被记录 | `lifecycle_test.go`、`retry_test.go`、`tombstone_test.go` |
| 投递停在哪儿 | `broker_test.go`（queued / in_flight / settled、死信） |
| 重放是不是真重跑 | `replay_test.go`：原样臂必须回到记录里的世界（`reproduced`）、换一句必须归因到那一步（`first_divergence`）、重放不写一条记录、换掉的那句也要过门 |
| 并发会不会 fork | `concurrency_test.go`、`stress_test.go` |
| 任意输入下不 panic | `fuzz_test.go`（9 个目标）、`attack_test.go` |
| 哪些函数该拆 | `cc_test.go`（当前最高：`smokeImportSource` 28、`invokeOnActor` 23、`handler`/`index` 21；`Verify` 曾是 30，已拆成四问） |
| 列表是不是 O(n) | `bench_test.go` |

## 分支细节

这一版是**恢复**，不是新发明。v0.6 的全量入口是 `scripts/go_quality.sh`（归档在 `archive/dev-scripts.tar.gz`），四段：契约测试 → 5 个 fuzz 目标 × 2s → 13 个变异体（内联 Python 脚本，逐个打进 `.tools/mutwork` 副本）→ `scripts/cc.go` 环复杂度。恢复时改了四处：

| 旧 | 新 | 为什么 |
|---|---|---|
| 四段散在 bash、内联 Python、独立 `cc.go` | 全在 Go 测试里，`quality.sh` 只做编排 | 无 Python、无第二语言；`go test` 就是入口 |
| 变异列表写在 bash 的 heredoc 里 | `mutation_test.go` 的 `mutants` 表 | 可读、可 diff、和被测代码同一粒度 |
| `cc.go` 是独立 main | `cc_test.go` | 环复杂度随普通测试跑，不用单独构建 |
| 5 个 fuzz 目标 | 9 个（现有全部） | 目标变多了，没必要人为挑一半 |

Python 时代的 `pytest` / `mypy` / `radon` / `mutmut` 入口随 `src/`、`scripts/` 一起归档（`archive/python-kernel.tar.gz`、`archive/dev-scripts.tar.gz`），不再维护。变异测试的历史结论留在 [`../archive/2026-11-05-mutation-survivors.md`](../archive/2026-11-05-mutation-survivors.md)（过程产物，不是判据）。
