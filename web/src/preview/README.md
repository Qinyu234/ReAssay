# Preview 骨架

`/preview` 是纯前端骨架，**不调用后端 API，也不访问外网**。它的作用是把主流 agent 工作台的结构先定下来：

- 左侧 project / session / 新建会话；另可切到**工作区时间线**（按 metronome tick，最近 20 拍，搜索 task/intent，按日期与类型筛选，点开看改动与读取）；
- 中间消息流 + composer（provider / model / 思考强度 / 附件）；
- 右侧浏览器、任务追踪、任务发布；
- 顶部切换对话 / IDE。

## 稳定边界

- `types.ts` 里的 `PreviewState` 是渲染层唯一输入；
- 组件只通过 `PreviewStore.dispatch(PreviewAction)` 改变状态，不直接碰 DOM 数据；
- `createPreviewStore()` 目前读 `fixtures.ts`。以后接后端时，只替换这个实现（或提供同签名的 API store），渲染层不改；
- `setDraft` / `setQuery` / `setTickQuery` 只用于输入框的高频局部状态，不触发整页重绘。

## 不是

- 不是真实模型调用、真实会话存储或真实任务执行；
- 不是 `tasks.jsonl` / `Instruction` 的第二套语义；
- 不是最终视觉，先把结构跑通。
