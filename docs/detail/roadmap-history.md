# ROADMAP 已完成明细（下沉）

从 [`../ROADMAP.md`](../../ROADMAP.md)「已完成」拆出。只记历史，不排期。

- **最小工作情景第一刀**（2026-11-16）——`src/memory.rs` / `src/abi.rs` / `src/command_route.rs`；`tests/min_work_scenario.rs`；禁 `.cpp`/cmake 门。
- **5×2 单语言夹具**——`fixtures/lang-tasks/`（每语 sweet+agent）；`tests/polyglot_lang_tasks.rs`；acl `is_secret_path`；混合/C ABI 互调延后。
- **分语验证工具箱定形**——[`lang-verify-toolkit.md`](lang-verify-toolkit.md)：mut/fuzz/CRAP 主机 REUSE；lint/预编译/性能检查点原则已裁；执行器与 F15 wire STOP。
- **密文/kernel 原则 + 过渡门**——[`secrets-kernel.md`](secrets-kernel.md)；`Capability::Confidential` + `src/secret.rs`；过程读替换/写需权；`tests/secret_kernel.rs`；S1/S2/S3 仍 STOP。
- **桌面 R4 接线**——Edit：`permission_id`/`confidential`；Assay：`objects_grep`/`tool_map_list`。
- **plan 端口图类型**——`src/plan.rs` `PortGraph`/`compile_port_graph`；线性 `Plan` 过渡保留；不写盘、不裁 D1。
- **F09 path×op 挂入写路径**——`src/acl.rs` + `Caps.permission_id`（默认 root）在 `src/machine.rs` 读写/执行入口调 `allow_path_op`；缺权＝denial；完整 can(op,V) 仍延后。
- **内容寻址 objects + objects-grep / tool_map / 影子增量 cache**——`src/objects.rs` / `src/tool_map.rs` / `external::Shadow`；`tests/roadmap_scheduled.rs`。
- **三段论接缝形状表（设计）**——[`seam-three-blocks.md`](seam-three-blocks.md)；A/B 不解封。
- **F07/S6 可复原/不可比**——`projection::compare` + `reassay compare [--json]`；缺字段→`Incomparable(Missing[])`；`tests/projection_compare.rs`。
- **F06/S5 投影切片**——`reassay model`/`--json`（`src/projection.rs`）；冷启动续跑 `tests/projection_cold_start.rs`。
- **T0/T0b**——FS 面体感对齐；外部工具八门：准入表→影子→差异合并。

**更早（历史）**：P1–P10 · Penguin 调研 · D1–D4 桌面与三脸 UI（2026-11-13 整层删除，恢复见 git `40ea10b`）· `src/agent.rs` 三动词夹具（归并到 `machine`）· 统一分词器与通用重定向（`4d6219d`）· plan 收窄为匹配 + `PlanMap`（`02ed15c`）· 并发排序模块 `order()`（ADR-0042，**尚无消费者**）· 网络出口 `curl` · 界面 `start URL` · 保护面 `Surface` · `runbin`→`./NAME` · `uv` 作 Python 主入口。
