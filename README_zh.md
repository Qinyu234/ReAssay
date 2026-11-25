# ReAssay

ReAssay 正在探索 coding agent 与 harness 之下的架构方向。它不是操作系统，也暂不假设要重做一个 coding agent。

设计起点、已表达的偏好、未决问题和工作原则见 [Project Description](docs/README.md)。

核心抽象的技术合同见 [Core Abstractions](docs/CORE_ABSTRACTIONS.md)：Workspace 的注册、受限操作与组合语法，Project 对 Workspace 的组织，Session 的追加式上下文带，Configuration 与 checkpoint 的关系，以及并发、偏序、HLC 和时间上限的建议方案。

当前与历史的技术/UI 选型记录见 [Technology and Design Choices](docs/TECH_CHOICES.md)，其中区分已选标准、工作性选择和开放问题。

文档规定抽象和操作边界，不预设编程语言、数据库、进程结构、协议或界面选型。
