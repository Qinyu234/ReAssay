# T0b 外部工具：预替换准入

更新 2026-11-14。排序见 [`02-priority.md`](02-priority.md)；实体与交互见 [`05-entities.md`](05-entities.md)。

## 一句话

**外部工具不进世界。** 它们的效果要么被预替换成 `fs.*` 指令，要么整条命令被拒。

## 四个决定

1. **`.git` 在世界外。** `GIT_DIR` 指向 `<state>/vcs/`；世界只收工作树。原因：`resolve()` 拒绝一切点开头的路径段，且让 git 对象进链会把世界与前像撑爆。
2. **`cargo` 只跑 `--offline`。** 世界内必须存在 `Cargo.lock`，否则拒。不为联网开口子——拉了哪个版本不可复现，与 0025 的 Equivalence 直接冲突。
3. **准入＝编译期预替换，不是交互式审批。** 脚本编译时把每条可能影响 FS 的操作替换成已注册原子：**替换不合法就拒该条，合法就绕路走我们的检测**，并经 forward/backward 与 plan 归属入链。没有「批准一次」的动作，因此也不存在记住或白名单化。
4. **编译器两种替换都要。** 调用形态（`rustc` → 我们的 wrapper，产物落影子）与参数/源码（`--remap-path-prefix` 之类，让产物字节可复现）。两者分两阶段落地。

第 3 条的含义：**审核被折叠进预替换**。合法的判据只有一条——这条命令的全部世界影响能否写成已注册的 `Command`；写不出来就是非法，入口拒绝，与 FS 面「答不出正逆配对就拒」是同一条规则。

## 机制四步

```
拦截 → 预替换 → 影子 → 合并
```

1. **拦截**：`machine` 认出 `cargo`/`git`/`rustc`/`rustfmt`（现在它们落到 `Unsupported`，整行被拒）。拦住后不执行。
2. **预替换**：为该命令登记「预期写入面」（git＝工作树、cargo＝`target/`）与替换形；不合法即 `Step::Unsupported` + denial。
3. **影子**：把世界复制到 `<state>/shadow/<id>/`，命令在那里跑。**影子提供的是可观测差异，不是写入隔离**——进程没有牢笼，它照样能写绝对路径、写世界本身、起子进程。隔离只有 OS 能给。
4. **合并**：影子 vs 真世界逐文件比对，差异落成 `fs.*` 指令，逆元取**真世界**前像；合并后再跑 `verify`。

构建产物**照常入链、不开豁免**（[`04b`](04b-evidence-and-gates.md) 第 18 条）。代价先记账：一次 `cargo build` 是几千条指令与前像对象。

## 副作用的三档：只有第一档在模型里

可逆性是**模型内**的性质。世界只建模了「子树里的 `(path, bytes)`」，所以：

| 副作用 | 在模型里 | 影子能观测 | 能确定性关闭 | 处置 |
|---|---|---|---|---|
| 子树内文件写入 | 是 | 是 | — | 合并成 `fs.*`，可逆 |
| 子树外文件写入 | 否 | 否 | 否 | 记 `external` 事件，**不保证** |
| 进程启动（`build.rs`、git hooks、proc-macro） | 否 | 否 | hooks 可以，`build.rs`/proc-macro 不行 | 结构性判定 → **升级 X 族** |
| 网络 | 否 | 否 | `--offline` 可以 | 关闭 |
| 时钟 / 环境变量 | 否 | 否 | 否 | 记事件，**不保证** |

**判据用结构，不用内容扫描**（[`0043`](adr/0043-reversibility-model-boundary.md)）。 「这个 crate 有没有 `build.rs`」「这个依赖是不是 proc-macro」在 vendored 源码里是确定的、离线可判的；而扫描 `build.rs` 的代码是 denylist，等价于 `langrun` 那条已知能被 `getattr` 绕过的规则——同一个错误不该犯第二次。

按机制分类：

- **git**：强制 `-c core.hooksPath=` 与 `--no-verify`、`-c protocol.ext.allow=never`。hooks 是**可确定性关闭**的，所以 git 的大多数命令能降到「文件级」。
- **cargo / rustc**：依赖树里出现 `build.rs` 或 proc-macro crate，就不是文件级。这一类**无法关闭**，只能判出来 → **升级 X 族**，走 [`0034`](adr/0034-dangerous-operation-auth.md) 五步（[`0043`](adr/0043-reversibility-model-boundary.md)）。
- 代价要认：`serde` 这类常见依赖是 proc-macro，多数真实 Rust 项目会被判成「非文件级」。

## git↔fs 映射表

映射表不是执行机制，是**归属与解释**。机制是影子差异；表回答「这条 `fs.redirect` 为什么存在」——`git checkout <sha> → {fs.redirect×n, fs.rm×m}`。表落 SQL 侧，链上只留 `external` 事件 + 合并后的 `fs.*`。

## 未解决

- **影子成本 O(世界)**：每次外部命令复制一份世界。世界大时不可接受，需增量复制（按 mtime/大小粗筛）或写时复制。
- **网络之外的不可复现**：环境变量、时钟、本地工具链版本同样不在链里。
- **`pre_substitute` 现状只落源文件**（[`0033`](adr/0033-kernel-zones-registry.md)），既没有 `rustc` 的调用形态替换，也没有任何确定性参数注入。
- 影子子树需要盘空间与命令白名单；新增命令先回答「它写哪里、要不要网络」。
