# 语言支持

> 本文回答一个问题：**只靠现在的模型接口与用户接口，能不能在六种语言里做真实的工程循环。**
>
> 接口定义在 [`MCP.md`](MCP.md) §1 与 [`API.md`](API.md) §1.2；外部程序词表在
> [`TOOLS.md`](TOOLS.md) §1.1；写门与快照边界在 [`FILESYSTEM.md`](FILESYSTEM.md) §6。

## 0 问题

「支持一门语言」不是「编辑器能高亮它的文件」。一个真实工程循环至少要有：

1. 读工程结构，知道哪些文件属于这个工程；
2. 改一处代码，并能验证改动；
3. 构建；
4. 跑测试，拿到**每条用例**的结果；
5. 看诊断：类型错误、未定义符号、找不到包；
6. 需要时断点、单步、看栈；
7. 装依赖，且知道装到哪里去了；
8. 长时间任务（构建、集成测试）不阻塞一切；
9. 生成物与二进制不把世界撑爆。

本文按这九条逐语言对照。结论先说：**现在的接口只够「单进程、无外部依赖、以文件为中心
的小循环」**；六种语言里没有一门达到「真实工程」的完整度。

## 1 现在有哪两个接口

### 1.1 模型接口（MCP，四个操作）

| 操作 | 语义 |
|---|---|
| `new` | 新建 Session |
| `append` | 追加一条事件 |
| `send` | 发一轮：编译 Context → 调模型 → 执行工具 |
| `kill` | 终止 Session |

工具面只有五个：`bash`、`read`、`write`、`edit`、`todo`。没有构建、测试、诊断、
调试的专用工具。

### 1.2 用户接口（Edit / Brief / Session）

- 读：`/api/workspace`、`/api/files`、`/api/file`、`/api/references`；
- 写：`/api/file`、`/api/file/rename`、`/api/file/delete`、`/api/reconcile`；
- 会话：`/api/sessions`、`/api/session`、`/api/events`、`/api/chain`；
- 对象与配置：`/api/objects`、`/api/configurations`。

没有「运行构建」「运行测试」「跳到定义」「看诊断」的端点。这些动作只能由模型拼一条
`bash` 命令，或由人自己在终端里做。

## 2 六种语言矩阵

判定依据是 `go/bash/external.go` 的 `toolchainPrograms` 与 `effectPrograms`，以及
`bash` 的执行模型：外部程序按**实际效果**分类，文件系统改动由跑前跑后两张快照求差。

| 能力 | Go | TypeScript / JS | Rust | Python 3 | Java | C / C++ |
|---|---|---|---|---|---|---|
| 读 / 改 / 新建 / 删除 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 构建命令在白名单 | ✅ `go build` | ✅ `tsc`、`npm run` | ✅ `cargo build` | ⚠️ 只能 `python3`、`uv` | ⚠️ 只有 `javac`，无 Maven/Gradle | ⚠️ 本机只有 `cl`（先 `vcvars64.bat`）；无 `make`/`cmake` |
| 跑测试 | ⚠️ `go test` 输出是文本 | ⚠️ 依赖自选 runner | ⚠️ `cargo test` 文本 | ⚠️ `pytest` 文本 | ❌ 无 JUnit 运行器 | ❌ 无测试框架集成 |
| 每条用例的结构化结果 | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ |
| 依赖获取 | ⚠️ `go mod` 写 `go.sum`，模块缓存走世界外 | ⚠️ `npm/pnpm/yarn`，`node_modules/` 会进世界 | ⚠️ `cargo`，`target/` 会进世界 | ⚠️ `uv` 可建 `.venv`（点开头，在世界外） | ❌ 无包管理器 | ❌ 头文件靠系统 |
| 诊断（类型 / 符号） | ⚠️ 只有编译器 stderr 文本 | ⚠️ 只有 `tsc` stderr | ⚠️ 只有 `cargo` stderr | ⚠️ 只有 traceback | ⚠️ 只有 `javac` stderr | ⚠️ 只有 clang stderr |
| 跳转定义 / 引用 / 重命名 | ❌ 无 LSP | ❌ | ❌ | ❌ | ❌ | ❌ |
| 断点 / 单步 / 栈 | ❌ 无调试器 | ❌ | ❌ | ❌ | ❌ | ❌ |
| 生成物治理 | ⚠️ 二进制会进链 | ❌ `node_modules/` 不受忽略 | ❌ `target/` 不受忽略 | ✅ `.venv` 点开头被排除 | ⚠️ `.class` 会进链 | ⚠️ `.o`/可执行文件会进链 |

图例：✅ 现在能用；⚠️ 能用但缺关键能力；❌ 没有。

表里的「白名单」只表示命令放行，不表示本机已经装好。当前机器上 C 只有 `cl.exe`
（先 `vcvars64.bat`，无 `clang`），TypeScript 没有全局 `tsc`（演示改用
`node --experimental-strip-types`），`python3` 是 Windows 商店占位（演示改用 `uv`）。
缺工具链时正确行为是明确报错，不是假装构建成功。

矩阵里最刺眼的两格不是「没有调试器」，而是**依赖目录会进世界**。世界只排除点开头的
路径（[`FILESYSTEM.md`](FILESYSTEM.md) §2），没有 `.gitignore` 机制；`node_modules/`
与 `target/` 不在隐藏集里，`npm install` 或 `cargo build` 之后，这些目录会被快照、
对象库与链记录一笔一笔吃进去。链因此变得又大又慢，撤销也失去意义。

## 3 每一门语言的具体缺口

### Go

- 构建与测试命令在白名单里，模块缓存默认在 `$GOMODCACHE`（世界外），属于显式残留。
- `go test` 输出是文本；失败用例、跳过、子测试只能靠模型读字符串。
- 没有 `gopls`，所以没有诊断、跳转、补全；`go vet` 也未接。

### TypeScript / JavaScript

- `tsc`、`npm`、`npx`、`pnpm`、`yarn` 都在白名单里，但**没有安装策略**：`npm install`
  会写 `node_modules/` 与锁文件，前者进世界、后者也进世界。
- 没有 `tsconfig` 感知的项目发现；多包仓库（workspace）只能靠命令自己跑。
- 没有 Node 调试器（`node --inspect` 能跑，但没有 DAP 客户端）。

### Rust

- `cargo build` / `cargo test` 可用，但 `target/` 是构建缓存也是产物，全部进世界。
- `cargo test` 的文本输出没有结构化解析；失败用例定位靠读输出。
- 没有 `rust-analyzer`。

### Python 3

- `python3`、`uv`、`pytest` 在白名单里；`pip` 不在。
- `uv` 建的 `.venv` 是点开头，**在世界之外**：这避免了污染，也意味着虚拟环境不进链、
  不可撤销、换机器不可复现。
- 没有类型检查器（`mypy`/`pyright` 未接），没有 `pdb`/DAP。

### Java

- 只有 `javac`、`java`、`jar`；没有 Maven、Gradle、`mvn`、`gradle`。
- 因此没有依赖解析、没有标准目录约定、没有 `src/test` 到 JUnit 的通道。
- 多文件工程的 classpath 要手写；大工程实际上跑不起来。

### C / C++

- `clang`、`clang++` 与 MSVC 的 `cl` 都在白名单（`TestCLIsACCompilerToolchain`）。
  前三者要求 `PATH` 里有 LLVM；`cl` 依赖 `vcvars64.bat` 提供的 `INCLUDE` / `LIB` /
  `PATH`，默认 PATH 里没有，所以**环境准备是缺口，不是白名单缺口**。
- 没有 `make`、`cmake`、`ninja`，所以没有构建图；每个编译单元要自己拼完整命令行。
- 没有调试器（`lldb`/`gdb` 未接），没有 sanitizer 策略。

## 4 缺的九类能力

| # | 能力 | 现状 | 为什么不能靠「再包一层 bash」解决 |
|---|---|---|---|
| 1 | 构建 / 包管理策略 | 白名单里有命令，没有项目模型 | 模型不知道 `package.json`/`go.mod`/`Cargo.toml` 哪个是根，也不知道先跑哪条 |
| 2 | 语言服务（LSP） | 没有 | 跳转、诊断、重命名需要长驻进程与增量协议，一次性命令给不了 |
| 3 | 调试器（DAP） | 没有 | 断点要暂停进程、读写栈帧，不是「跑完拿 stdout」 |
| 4 | 结构化测试结果 | 没有 | 文本解析在失败、并行、子测试上会错；需要 runner 的结构化输出 |
| 5 | 依赖与网络策略 | 没有 | 装依赖会出网、写缓存、改全局目录；这些都在世界外，不可撤销 |
| 6 | 工具链探测与安装 | 没有 | 命令不在 `PATH` 时只报「找不到」，没有版本、路径、缺失说明；`cl` 已白名单，但没人探测 `vcvars64.bat` 的 `INCLUDE`/`LIB` |
| 7 | 沙箱与资源上限 | 部分 | 只有快照文件数上限与 agent 步数/墙钟预算，没有单进程 CPU/内存/磁盘配额 |
| 8 | 长任务与后台 | 没有 | 一次工具调用同步等结果；没有作业号、日志尾随、取消 |
| 9 | 生成物 / 二进制治理 | 没有 | 没有 ignore 规则；二进制进对象库只是压缩，不会消失 |

## 5 最小充分接口

不要加通用 shell——那会把「可逆、可审计、可拒绝」全部绕开。要加的是**结构化工具**，
每个都走 Executor 的能力门与可逆性门，每个都开 Span：

| 工具 | 输入 | 输出 | 可逆性 |
|---|---|---|---|
| `build.run` | 工具链、目标、cwd | 退出码、诊断列表、产物路径 | 产物是 `fs.*` 写入，可逆；缓存是残留 |
| `test.run` | runner、选择器、超时 | 每条用例 `{name, status, duration, message}` | 只读，不写链 |
| `diag.list` | 文件或工程根 | `{path, line, col, severity, message, code}` | 只读 |
| `lsp.definition` / `lsp.references` | 位置 | 位置列表 | 只读 |
| `debug.*`（后置） | 断点、步进命令 | 栈帧、变量、继续 | 只读，但会暂停进程 |

共同约束：

1. **每次调用重新鉴权。** 不因为上一次 `build.run` 通过就信任下一次。
2. **可逆性分类按实际写入。** 构建产物是 `fs.*`；测试与诊断不写世界；依赖安装写世界外，
   只能记欠条。
3. **带 Trace。** 每个工具一个 Span，父是 `tool.execute`；见 [`TRACE.md`](TRACE.md) §1。
4. **不出网默认。** 依赖安装要显式放行，并说明写到哪。
5. **不伪造。** 没有 LSP 就不给「跳转定义」按钮；没有调试器就不画断点。

## 6 优先级

按「不做就做不了真实工程」排序，而不是按语言热度：

1. **忽略 / 捕获策略**：让 `node_modules/`、`target/`、`build/`、`dist/` 可排除，
   否则链会被生成物淹没。这是所有语言共同的前提。
2. **结构化测试结果**：至少覆盖 `go test -json`、`cargo test --message-format=json`、
   `pytest --json-report`、JUnit XML。
3. **工具链探测**：命令、版本、路径、缺失时的安装指引。
4. **LSP 诊断**：先只做 `diag.list`，不做全量语言服务。
5. **Java 包管理**：没有 Maven/Gradle，Java 只能算「单文件示例」。
6. **C/C++ 构建图**：没有 `make`/`cmake`，多文件工程不可用；`cl` 的 `vcvars` 环境
   也还没有人准备。
7. **调试器**：最后做；它不阻塞「改—构建—测试」的主循环。
8. **长任务**：作业号 + 日志尾随 + 取消，独立于语言。

## 7 现状与债务

| 项 | 现状 |
|---|---|
| 六语言示例工程 | 有 `demo/languages/{go,ts,rust,java,python,c}` 与 `demo/report.md`、`demo/evidence/*`；六门各跑通一个**单文件、无外部依赖**的小闭环，不是真实依赖工程，也不满足 §8 |
| 构建 / 测试工具 | 未实现，只有 `bash` 拼命令 |
| LSP / DAP | 未实现 |
| 依赖忽略 | 未实现；只有点开头路径被排除 |
| 结构化测试解析 | 未实现 |
| 工具链探测 | 未实现；不在 `PATH` 就只有 exit code 与 stderr |
| 长任务 | 未实现 |
| 沙箱配额 | 未实现；只有文件数上限 `REASSAY_MAX_FILES`（默认 20 万）与 agent 预算 |

本文不把上面任何一条写成「已支持」。改代码前先看 [`TOOLS.md`](TOOLS.md) §1.1 的
白名单与 [`FILESYSTEM.md`](FILESYSTEM.md) §2 的隐藏集规则。

## 8 验收

要宣称「支持某门语言」，至少给出：

1. 一个真实工程（有依赖、有多文件、有测试）在 `-root` 下能完成「读 → 改 → 构建 →
   测试」；
2. 依赖目录没有进链，或明确说明为什么进；
3. 测试失败能定位到具体用例，而不是只看到非零退出码；
4. 构建失败能给出文件、行、列与错误码；
5. 上述每一步都有链记录或明确的「不写世界」理由；
6. 有 Trace 时能从一个失败用例追到写它的那次调用。

现在六门语言一条都不满足第 3 条。`demo/languages` 只是最小闭环：它证明命令能跑、
世界能记，不证明真实工程可用（尤其是第 2 条依赖目录与第 3 条按用例结构化）。
