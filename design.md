ReAssay
用户态，视图有三个Edit，Brief，Assay，UI参考具体文件
内核态，设计起点分别为，file，session，configuration

# ReAssay — 设计定义

## 1. 产品结构

ReAssay 是一个由人和模型共同使用的工作环境，提供三个平行视图：

- Edit 以文件为中心，负责阅读、编辑和管理文件。
- Brief 以会话为中心，负责组织和执行模型交互。
- Assay 以上下文为中心，负责配置、扩展和验证模型与人的工作环境。

Trace系列是贯穿三个视图的系统能力，不属于某一个视图的专属功能。

## 2. Edit — File

File 是 Edit 的基本对象。

文件系统以 Path、File 和 Line 组织内容。系统提供 Context Server，将用户操作解析为受控的原子指令，并支持部分 Bash 能力。

文件修改必须能够追踪和复现。用户可以查看历史状态、比较差异，并恢复到指定状态。

## 3. Brief — Session

Session 是 Brief 的基本对象，表示一次模型交互及其上下文历史。

Session 采用追加式记录（append-only）。其基础操作只有四个：

- `new`：创建 Session。
- `send`：将当前 Context 发送给指定的 Provider 和 Model。
- `append`：向 Session 追加内容。
- `kill`：终止 Session。

模型响应通过 `receive` 自动追加到 Session，不作为独立的基础操作。

工具、MCP 和其他执行结果也通过 `append` 写入 Session。

Session 必须支持并发操作，并遵守 Provider 的 API 限制。

Session 使用有限的可复用位置管理活动状态。位置被释放后可以重新分配，但历史记录不删除。位置不足时，优先复用已终止的空闲位置；需要回收时，优先回收上次启用时间最早的位置。

## 4. Assay — Context

Context 是 Assay 的基本对象。

Assay 负责配置和扩展模型的工作环境，包括：

- Persona：针对特定模型Provider工作的预设，包含相应的提示词和工具组合，应用场景主力包含subagent。
- Instructions：指令及注册。

Persona 是预设（Preset）。其他配置属于 Runtime，或遵循具体项目的本地规则。此类规则属于需要显式管理的 Tribal Knowledge，不假设存在统一规范。

各 Project 可以独立组织自己的 Context、Instructions、MCP 和 Skills。

### 组件与认证

组件可以通过组合形成新的能力。

- Composition：尚未完成认证的组合。
- Certified Component：经过规定的验证、形式化检查和编译流程后，允许正式注册的组件。

未经认证的组合不能作为 Certified Component 注册。组件必须有明确版本；认证结果不能无条件继承到修改后的版本。

## 5. 横向能力

### Trace

记录系统运行时的实际过程，包括操作、输入输出、上下文变化和执行结果。

### Bench

使用历史场景或指定场景重新执行实验，评估不同配置和能力的实际表现。

## 6. 设计原则

1. 用户控制权：用户能够管理自己的模型、Provider、凭据、上下文和执行能力。
2. 版本化：重要配置、组件和实验结果具有明确版本。
3. 可追溯：系统操作和运行结果具有可检查的历史记录，可以回溯被承诺区域任意时间的状态。
4. 可验证：正式组件必须通过规定的认证流程。
5. 可组合：能力可以组合，但组合不自动获得认证。
