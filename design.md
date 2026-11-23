ReAssay

用户态，视图有三个 Edit，Brief，Assay，UI 参考具体文件。
Edit 的常见对象是 Workspace，Brief 的常见对象是 Project，Assay 的常见对象是
Experiment。
内核态，设计起点为 File，Session，Configuration。

# ReAssay — 设计定义

## 1 六个弱联系概念

ReAssay 有六个概念，分属两层：

| 层 | 概念 |
|---|---|
| 用户态 | Workspace / Project / Experiment |
| 内核态 | File / Session / Configuration |

六个概念互相是**弱联系**：每个概念有自己的身份和生命周期；概念之间可以显式引用，
但引用可选、非包含、非级联，也不继承权限。

常见搭配是：

- Edit — Workspace — File
- Brief — Project — Session
- Assay — Experiment — Configuration

搭配只是常见使用场景，不是强制映射，不是外键，也不是生命周期绑定。可以只有
Workspace 和 File，不创建 Project；可以直接对 Session 追加，不挂 Project；可以
只比较 Configuration，不创建 Experiment。

删除用户态对象不删除内核态对象：删 Workspace 不删 File，归档 Project 不删
Session，放弃 Experiment 不删 Configuration 版本。目标被删除后，引用可以悬空，
但必须标成「未解析」，不能静默改写或自动补建。

## 2 三个视图（用户态）

- **Edit**：以 Workspace 为入口，直接操作文件；内核对象是 File。
- **Brief**：以 Project 为入口，组织和执行模型交互；内核对象是 Session。
- **Assay**：以 Experiment 为入口，配置、扩展和比较模型环境；内核对象是
  Configuration。

Trace 系列贯穿三个视图，不属于某一个视图的专属功能。

三个视图是同一个系统的三种视角，不是三个应用。切换视图不改变系统状态，不重载
数据，不重建进程。

## 3 三个内核对象

- **File**：世界根下的路径、字节与行视图。文件操作由 `executor`（工具调用与鉴权）、
  `filesystem`（脚本解析与执行）和 `kernel`（写门）分担；文件修改必须能够追踪和
  复现，用户可以查看历史状态并恢复到被承诺的状态。
- **Session**：append-only 的事件日志，表示一次模型交互及其上下文历史。基础
  操作只有 `new` / `send` / `append` / `kill`；模型响应通过 `receive` 自动追加，
  工具、MCP 和其他执行结果通过 `append` 写入。Session 必须支持并发，并遵守
  Provider 的 API 限制；用有限的可复用位置管理活动状态。
- **Configuration**：Provider、Persona、Instructions、MCP、Skill 与组件版本的持久
  配置。Configuration 有稳定身份和不可变版本；Context 是它某一轮编译后实际生效的
  环境。密钥只在内核侧存在，模型不能读取。

## 4 从功能推导机制

| 功能 / 需求 | 机制 |
|---|---|
| 多用户、多人机协作 | 并发控制 |
| 数据安全与隔离 | Permission System |
| 历史保留与实验复现 | Event Sourcing |
| 控制历史存储成本 | Checkpoints |
| 用户脚本与模型操作等价 | 统一的操作接口与执行语义 |
| 文件及外部操作的恢复 | Reversibility Analysis |
| 模型交互的上下文组织 | MCP Server |
| Context 到实际操作的转换 | Executor |

用户脚本、界面按钮、模型工具调用，最终都落到同一个 Operation 信封：

```
Operation → 解析为原子指令 → 权限检查 → 可逆性分析 → 门 → 事件
```

模型不能注册指令或组件，不能读密钥，不能跳过已生效的 Context，也不能绕过门。

## 5 可逆性分析

可逆性不是二元的：

- **可逆**：执行前能算出逆操作；逆元重放。
- **条件可逆**：需要前像、快照或前置条件；用 checkpoint / 前像恢复。
- **不可逆**：信息损失或外部副作用；只能 checkpoint、补偿，或明确接受无法恢复。

Event Sourcing 只保证「记录过」，不保证「能回滚」。`git push`、`docker run`、
外部 HTTP 写等效果，只能记欠条与补偿，不能假装字节可逆。逆元有粒度；粒度外
不恢复的东西是残留，必须显式声明。

## 6 MCP Server、Model Server 与 Executor

MCP Server 是模型接口，不是执行器。它承担：

- Context 组织：从 Session、File 读凭据、Configuration 版本编译这一轮的 Context；
- Session 四操作：`new` / `append` / `send` / `kill`；模型响应自动 append；
- 把模型产生的 `tool_calls` 交给 Executor，并把结果 append 回 Session。

Model Server 是 Provider 网关，不组织 Context，也不写世界。它承担：

- Provider 适配：统一消息形状、流式、重试、限流、用量与错误；
- 能力目录：按 Configuration 过滤可用 Provider / Model；
- 输出规范化：把模型输出分成文本、工具调用、停止原因；
- 绑定与记账：座位、幂等、用量。

Executor 把工具调用解析成受控 Operation，再经过权限检查、可逆性分析与门。
MCP Server 不直接写世界；门不信任模型，只认权限与操作语义。

## 7 组件与认证

组件可以通过组合形成新的能力。

- Composition：尚未完成认证的组合。
- Certified Component：经过规定的验证、形式化检查和编译流程后，允许正式注册的
  组件。

未经认证的组合不能作为 Certified Component 注册。组件必须有明确版本；认证结果
不能无条件继承到修改后的版本。

## 8 横向能力

### Trace

记录系统运行时的实际过程，包括操作、输入输出、上下文变化和执行结果。实际发生、
模型声称、用户操作、系统推导必须分源，不能混成一条 Activity Feed。

### Bench

使用历史场景或指定场景重新执行实验，评估不同配置和能力的实际表现。Bench 依赖
Trace 和版本化的 Configuration；没有这两样，回测只是重新聊天。

## 9 设计原则

1. 用户控制权：用户能够管理自己的模型、Provider、凭据、上下文和执行能力。
2. 版本化：重要配置、组件和实验结果具有明确版本。
3. 可追溯：系统操作和运行结果具有可检查的历史记录，可以回溯被承诺区域任意
   时间的状态。
4. 可验证：正式组件必须通过规定的认证流程。
5. 可组合：能力可以组合，但组合不自动获得认证。
