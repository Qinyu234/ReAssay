# Reassay 模块地图

更新 2026-11-08。一份仓库、一个执行核心、一条产品面。

## 主干

`go/` 是**一个 package**（`main`），按文件分组而非按包分组。理由：单 exe、无外部依赖、无复用方；拆包只会制造导出面，而导出面一出现就会有人从"不该走的路"调进来。**边界靠文件职责与测试守，不靠 import 图**。

目录即注册表的时代结束了：现在**能力表即注册表**（`capabilityTable` 一个 `impl` 一个条目），一个前缀一个文件的分法保留在 `cap_*.go` 里。

模型调用不在本仓库：`model.call` / `tool.fetch` 只作为外部实体声明，内核不代发请求。编译器、exec 这类外部实体按注册项进入世界；落盘数据仍走 fs 指令。

`static/` 与 `go:embed` 是唯一的产品面资源；htmx 与设计 token 都在里面，没有 npm。

## 实现

| 组 | 文件 |
|---|---|
| 入口 / 装配 | `main.go`（`Server`、路由、`-smoke`、`-read`） |
| 存储 / 历史 | `store.go`（格式、Journal、Verify、投影、Seek、池、墓碑） |
| 模块 | `world.go` 的 Module 契约（`Name` / `Validate` / `Snapshot` / `Apply` / `Digest`）、`world_disk.go`（fs 模块：目录树、写穿、冲突、`.gitignore`） |
| 世界 / 变更 | `world.go`（投影、`commitFrame`、seed、demo grants） |
| 执行 | `exec.go`（executor）、`command.go`（指令文法与门 `Admit`）、`retry.go`（失败分类与退避）、`hlc.go`（消息 id） |
| 能力 | `cap_core.go`（闭表与文法）、`cap_observe.go`、`cap_write.go`、`cap_edit.go`、`cap_path.go`（三个 read 臂在 `cap_observe.go`）、`cap_exec.go`（唯一会跑进程的原子） |
| 注册 | `registry_skel.go`（manifest schema / 继承 / T3 `EmitTemplate`）、`registry_persist.go`、`registry_ui.go` |
| 闭环 | `backtest.go`（双臂、divergence、report）、`replay.go`（反事实重放）、`brief.go` |
| 界面 | `ui.go`、`static/*.html`、`static/style.css`、`static/htmx.min.js`、`static/theme.js` |
| 其它 | `kernel.go`（ID 派生、Tool 抽象、Authorizer）、`edit.go`（编辑/撤销/checkpoint/dispatch）、`backtest.go` 的 variants、`ui.go` 的 fixtures、`version.go` 的 stubs、`smoke.go` |

依赖方向（靠测试守，不靠跨包可见性）：`cap_*.go` 不认识 `Server`（只拿 `Job`）；`exec.go` 是唯一调 `cap.Exec` 的地方；`store.go` 不认识能力；`ui.go` 只读投影与记录，不写。

大文件：`store.go` 约 1.1k 行是首要瘦身对象（格式、日志、池、墓碑、校验挤在一起）；`main.go` 约 900 行里装配与 handler 混在一处。

## 分支细节

Python 时代的模块图（`api` / `session` / `interface` / `command` / `tick` / `pulse` ……）随 `src/` 归档在 `archive/python-kernel.tar.gz`；那份依赖方向表（`api` 不碰 socket、`rows` 不认识 `Gateway`）作为设计判断仍可读，但不再是本仓库的结构。删除记录见 git 历史。
