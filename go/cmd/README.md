# go/cmd/ —— 进程入口导航

每个 `main` 只做三件事：解析参数、打开依赖、交给库运行。业务规则不在这里，
否则同一规则会在多个入口里各写一遍。

## 入口一览

| 入口 | 给谁用 | 关键参数 | 打开什么 | 备注 |
|---|---|---|---|---|
| `reassay` | **最终用户** | `-root` `-addr`（仅 loopback 路径）`-db` `-static` `-no-browser` `-browser` `-setup` | `host.Open` + `desktop.Run`（Wails；`-browser`/`-no-browser` 走 `host.Serve` + `shell.Open`） | 默认 Wails 桌面窗口，不监听回环；BYOK 可选；回退时弹系统浏览器应用窗口；`REASSAY_NO_BROWSER` 可抑制 |
| `hostserver` | 开发/检查器 | `-root` `-addr`（默认 `127.0.0.1:8787`）`-db` `-static` `-setup` | `host.Open` | 固定端口、不弹浏览器；与 `reassay` 共用 `host.Serve` |
| `msg` | CLI 发一轮 | `-provider` `-model` `-tools` `-system` `-db` `-owner` `-project` | `store` + `filesystem` + `llm` | 自己 new `llm.Client`，还没走 modelserver |
| `msglog` | CLI 看历史 | 会话 id、`-export`、`-db` | `store` | 只读 |
| `undo` | CLI 撤销 | `-n` `-last` `-g` `-list` | `world` | 与写端点共用 `world.Chain` 同一把锁；未暴露成 HTTP |
| `modelserver` | 模型微服务 | `-addr` `-seats` `-root` `-setup` `-configurations` | `modelserver.New` | 唯一出网、持 key 的进程；默认读 `~/.reassay` 的 BYOK 与 Configuration |
| `mcpserver` | MCP / 模型接口 | `-root` `-addr` `-db` `-model` `-model-token-file` `-configurations` `-allow-irreversible` `-owner` `-project` | `executor.Open` + `mcpserver.New` | 依赖 modelserver 地址；未配置则 send 503 |
| `seed` | 造演示数据 | `-root` `-db` | `world` + `filesystem` + `store` | 给界面与 `ui-check` 用；真走 filesystem/store |
| `cases` | 十二格验收 | `-only` `-json` | `cases` | 假厂商 + 真 agent 循环；不是单测，是集成用例 |
| `commentlint` | 注释门 | `-root`（默认当前目录） | `commentlint` | 只放行 `//go:build`、`//go:embed` 与 `.ps1` 首行 shebang；违规退出 1，错误退出 2 |

## 入口之间的关系

```
reassay ──┬── desktop.Run（Wails AssetServer）── host.Handler
          └── host.Serve ── host（-browser / -no-browser）

hostserver ── host.Serve ── host（kernel + store + web）

mcpserver ──HTTP── modelserver ──HTTPS── 厂商
      │
      ├── executor ── kernel / filesystem
      └── store / world（这个工程）

msg ── agent ── filesystem / llm / store（CLI 直连，不经过服务）
```

**目标**（[`../../core/DESIGN.md`](../../core/DESIGN.md) §0、[`../../core/API.md`](../../core/API.md) §0）：
`hostserver` 只做网关，`msg` 变成 modelserver
的客户端；现在两者都还各自持有依赖。

## 新增一个入口的规矩

1. 先问：它是不是只是另一个入口的别名？是 → 加 flag，不加 `main`。
2. 参数解析用标准库 `flag`；错误写到 stderr，退出码 1；用法写到 stdout。
3. 不在这里写路径解析、不在这里加锁、不在这里 `world.Op.Apply`。
4. 日志只写「监听在哪、根在哪」，不打印密钥。
5. 能被测试的 `run(args, out) error` 与 `main()` 分开（`reassay`/`msg`/`msglog`/
   `undo` 都是这个形状）。
