# 功能注册与提取：方案、风险与验收

更新 2026-11-10。S0 设计评审输出物；决定见 [`adr/0010-feature-extraction.md`](adr/0010-feature-extraction.md)，需求与 gate 见 [`../ROADMAP.md`](../ROADMAP.md)。

提取口径已于 2026-11-10 裁定为**源码变换为主**（[`adr/0012-extraction-source-transform.md`](adr/0012-extraction-source-transform.md)），声明式 manifest 退役。下文保留 S0 的声明式口径与风险作历史；实现以 ADR-0012 为准。

## 方案

一次「提取」＝把被注册功能的声明编译成我们的指令序列，**不是**让它自由运行。核心不启动任何进程，没有 `process::Command` / `bash` 调用。

- **白名单**：语言工具链 `py3/uv`、`rust`、`go`、`ts`、`java`、`c`；数据库 `sqlite`、`pgsql`。未列入的 provider 在提取阶段拒绝。
- **声明格式**：零依赖行协议，放在子树内可见文件里。首行 `feature <provider> <name>`；其后每行一个操作，动词覆盖全部 12 条注册指令（`write` `edit` `insert` `append` `delete_path` `restore_path` `copy_path` `move_path` `read` `list_dir` `stat_path` `stat_blob`，各带动词特定的参数）。内容支持 `\n` / `\t` / `\\` 转义。注册的指令集与硬不变量见 [`adr/0011-registered-instructions.md`](adr/0011-registered-instructions.md)。
- **提取**：`extract()` 先**全量**解析并校验，产出 `Vec<Command>`（8 条可变指令）与 `Vec<Observation>`（4 条只读观测）。任何一步失败都不改世界。
- **禁止自由 shell**：出现 `bash` / `sh -c` / `shell` / `exec` / `cmd /c` / `powershell` / 反引号 / `$()` 即拒绝；系统不提供以字符串执行命令的接口。
- **指令化**：每条可变指令经 `Engine::execute` 的唯一门 → 逆元从执行前子树计算 → 指令对入 append-only 记录链；`delete_path` 的字节先进状态根对象库再对子树不可见。只读观测不改世界，结果作为 `external` 观测事件入史，带契约版本。
- **注册事实**：提取前记一条 `external` 事件，内容为 provider / 功能名 / 指令条数，使「这次提取发生过」可复核。注册指令集已裁定（ADR-0011），采纳 Python `tools/fixed` + `tools/append` 的文法与硬不变量；当前 Rust 引擎已实现并验证全部 12 条，并附 5 种同契约参考端口（py3/go/ts/java/c，见 `tools/`）。
- **零外发**：`verify` 只读消费记录链重建子树并与 `snapshot()` 比对，不重放功能、不启动进程。

工期评估：顺序＝白名单 → 行协议 → shell 拒绝 → 全量提取 → 指令化接线 → 测试 → 冒烟 → 交付评审；不估时。

## 风险清单

| 风险 | 影响 | 处置 | 状态 |
|---|---|---|---|
| 功能绕过指令直接改 FS | 记录链失真 | 不启动进程；只接受声明式操作 | 本轮关闭 |
| 声明夹带自由 shell | 越权执行 | 静态拒绝 + 无执行接口 | 本轮关闭 |
| 提取到一半才失败 | 部分世界改动 | 全量提取后再执行 | 本轮关闭 |
| 白名单宽泛 | 能力膨胀无对照 | 列为 S2 A/B backtest 前置 | 未关闭 |
| 真实编译/测试未接 | 尚非完整 swe-mini 能力 | S1 走外部事件 + 契约钉住 | 未关闭 |
| 提取口径歧义 | 声明式 / 源码变换 / 运行时拦截三选一 | 已决：源码变换为主、声明式 manifest 退役（ADR-0012）；运行时拦截仍不取 | 已决 |
| 专门注册指令 | 用户裁定＝注册，py 版本最完整 | 采纳 Python tools/fixed + tools/append（ADR-0011） | 已决 |
| delete_path 语义对齐 | 权威设计＝墓碑，骨架曾为硬删除 | 已在 Rust 引擎落地墓碑（字节留对象库），与权威一致 | 已关闭 |
| 继承 Bug ①–④ | 见 04-subtree | 本切片不依赖 | 未关闭 |

未覆盖与未决项不写进验收结论。
