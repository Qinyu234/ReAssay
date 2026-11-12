# AgentFS `fs_whiteout` 契约摘要（单向）

一手：AgentFS 内容寻址对象层用语 `fs_whiteout`（与 zcode-rewind 去重叙事同族；详见历史 `docs/11-build-or-reuse` / `09-prior-art` 在 git `270c9df`）。

**借语义：**

- 删除不是「抹掉对象字节」 alone，而是留下可识别的 **whiteout** 标记，使叠层/回放能区分「从未存在」与「曾存在后删除」。  
- 对象可按内容寻址去重；whiteout 参与可见性，不另起第二真相库。

**我们落点：** `FsWorkspace` + `Command::delete` 逆元；trial/checkpoint 比世界用路径→字节映射。不引入独立 CAS 服务（STOP：第二对象库）。
