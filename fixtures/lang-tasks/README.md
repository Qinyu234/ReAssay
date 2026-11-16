# 5×2 单语言任务夹具

更新 2026-11-16。每语两任务：**sweet**（甜点区小项目）＋ **agent**（最小工具构建）。混合／C ABI **不在此列**。

验证层（mut／fuzz／CRAP、lint 纪律、预编译、检查点≈性能）见 [`docs/lang-verify-toolkit.md`](../../docs/lang-verify-toolkit.md)。**agent／验证脚本**自觉：少注释、一文件一责；Java **sweet** 允许 OOP 层次，**agent** 侧不示范深继承。

## Agent 契约（五语同形）

```text
read  <path>
grep  <pattern> [glob]
glob  <pattern>
write <path> <content>
```

密文路径（`.env`／`.env.*`／`credentials.json`／私钥类等）→ 退出码 2；`grep`／`glob` 结果跳过密文。

## 矩阵

| 语 | sweet | agent |
|---|---|---|
| py | `py/sweet/train.py` | `py/agent/tools.py` |
| go | `go/sweet/` | `go/agent/` |
| ts | `ts/sweet/ui.js` | `ts/agent/tools.js` |
| rs | `rs/sweet/main.rs` | `rs/agent/tools.rs` |
| jvm | `jvm/sweet/Main.java` | `jvm/agent/Tools.java` |
