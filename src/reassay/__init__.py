"""Reassay 核心骨架。

## 这一版（用户 2026-10-25）

> **"tick 是核心……根据 I/O 文件监听，如果 I/O 文件有变更，我们再下一步。"**
> **"这个节拍器很明显需要接入本地时钟。"** → 时间也能触发推进
> **"内置 PI 的基础指令，再加入一些常见文件操作。"** → PI bash 四指令
> **"I/O 接受的指令类型注册 PI 的这些。user_id 先保留 developer"**
> **"时间戳我一般认为使用的是看到内容的时间。"**
> **"同文件修改如果后来的先改了就需要回滚，然后裁决冲突。"** → 两者都 pending

```text
   上游（模型 / 人类 / 工具 / 环境）—— user_id="developer"
        │ 写：指令文本（带 seen_at）+ 内容
        ▼
   ┌─────────────────────────────────┐
   │ I/O 面  截取 → 切分 → 截断         │  类型注册在这里
   └──────────────┬──────────────────┘
                  ▼
            解析 → 记录 → 执行
                  │
                  ├ 文件变了 → 推进
                  └ 到点了   → 推进
                    │
        ┌───────────┴────────────┐
        ▼                        ▼
   同文件乱序                撞锁 / 越界
   两者都 pending             置 pending
        └────────────┬────────────┘
                     ▼
             裁决：rollback / baseline
```

## 模块

| 模块 | 做什么 | 不做什么 |
|---|---|---|
| ``io_gate`` | I/O 面：收、前置、注册 | 不判定权限 |
| ``metronome`` | 双触发推进；执行；校验锁 | **不碰磁盘**（但会用时钟） |
| ``record`` | 两段式历史 | 不判定真伪 |
| ``types`` | 不可变值类型 | 无逻辑 |
| ``judgment`` | 只有拒绝 | **规则未定，不实现** |
| ``kernel`` | 当前唯一的权威路径 | 不复用上面五个 |

## 这里不重导出

上面这些名字**只从各自的模块取**（`from reassay.types import Tick`、`from reassay.kernel import …`）。
这个包级名字空间以前还把 `types` 的 16 个名字再导出一遍，于是同一个 `Tick` / `Instruction`
既能从 `reassay` 拿、也能从 `reassay.kernel` 拿，**两份语义不同的同名类同时可见**。
现在只保留模块本身。
"""

from __future__ import annotations

from . import io_gate, judgment, kernel, metronome, record, types

__all__ = [
    "io_gate",
    "judgment",
    "kernel",
    "metronome",
    "record",
    "types",
]
