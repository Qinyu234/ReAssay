# Setup API：本地注册与 BYOK

> 2026-11-22。**这一层是后端接口，不是完整产品**。界面先用 stub 展示，不保证
> 能直接开始做项目；`POST /api/ask`、审批、真实模型连通性都还没接。
>
> 一句话：注册是**本地**的，不是云账户；BYOK 的密钥只落盘、不回读；所有端点
> 只监听回环，写端点要 `X-Reassay: 1`。

## 0 为什么是本地注册

这个软件是单机工具，没有账号服务器。所以「注册」不是 sign-up，而是三件
必须一次说清的事：

1. **显示名**：界面上叫你什么；
2. **挂载名**（`owner` / `project`）：模型看到的虚拟根 `/<owner>/<project>`；
3. **世界根**：这个工程在磁盘上的真实目录。

没有密码、没有邮箱、没有找回——也**没有**把任何注册信息发到远端。将来若要做
多设备同步，注册会变成「本地 profile + 可选的远端身份」，那是另一层，不在
这一版假装有。

## 1 状态

`GET /api/setup`：

```json
{
  "registered": true,
  "profile": {
    "name": "Alice",
    "owner": "alice",
    "project": "reassay",
    "workspace": "C:\\Users\\Alice\\Work\\reassay",
    "created_at": 1795210725056
  },
  "provider": {
    "vendor": "openai",
    "model": "gpt-5.2",
    "key_hint": "…abcd",
    "updated_at": 1795210725056
  },
  "key_set": true,
  "config_path": "C:\\Users\\Alice\\.reassay\\setup.json"
}
```

未注册时 `registered:false`，没有 `profile` / `provider`。**任何响应都不含密钥**；
`key_hint` 只是后四位，用来让人确认「保存的是哪一把」。

## 2 端点

| 方法 | 路径 | 作用 | 鉴权 |
|---|---|---|---|
| GET | `/api/setup` | 当前注册状态（无密钥） | 回环 |
| GET | `/api/setup/providers` | 已知厂商目录（vendor/wire/base/env） | 回环 |
| POST | `/api/setup/profile` | 本地注册 / 更新 profile | 回环 + `X-Reassay: 1` |
| POST | `/api/setup/provider` | 保存 BYOK（厂商/模型/密钥） | 回环 + `X-Reassay: 1` |
| POST | `/api/setup/check` | **格式**检查，不出网 | 回环 + `X-Reassay: 1` |

### 2.1 `POST /api/setup/profile`

```json
{"name":"Alice","owner":"alice","project":"reassay","workspace":"C:\\Work\\reassay"}
```

- `workspace` 空 → 用 host 启动时的 `-root`；
- `owner` 空 → 当前操作系统用户名（去 `DOMAIN\` 前缀，不合法退回 `me`）；
- `project` 空 → `workspace` 的 base name；
- `name` 空 → 用 `owner`。

校验：`workspace` 必须存在且是目录；`owner` / `project` 必须满足
[`NAMESPACE.md`](NAMESPACE.md) 的路径段规则（字母数字、`-`、`_`，不能是 `.`
或 `..`）；`name` ≤ 80 字符。

错误 `400`：JSON 坏了、世界根不存在/不是目录、名字不合法。
成功 `200`：返回与 `GET /api/setup` 同形状的状态。

### 2.2 `POST /api/setup/provider`

```json
{"vendor":"openai","model":"gpt-5.2","api_key":"sk-..."}
```

- `vendor` 可以是 `llm.Vendors` 里的名字（openai / anthropic / gemini /
  openrouter / deepseek / moonshot / kimi / qwen），也可以是 `http(s)://` 网关地址；
- `model` 必填，原样传给厂商；
- `api_key` 为空表示**沿用**已保存的密钥，但必须同 vendor；换 vendor 必须重填。

错误 `400`：未注册、vendor 未知、model 为空、没有可沿用的密钥。
成功 `200`：状态（含 `key_set:true` 与 `key_hint`）。

### 2.3 `POST /api/setup/check`

请求体为空对象即可。返回：

```json
{
  "ok": true,
  "mode": "format",
  "checks": [
    {"name":"profile","ok":true,"detail":"本地账户已注册…"},
    {"name":"workspace","ok":true,"detail":"世界根已记录"},
    {"name":"provider","ok":true,"detail":"厂商与模型已选择"},
    {"name":"key","ok":true,"detail":"密钥已落盘（只显示后四位）"}
  ],
  "note": "只做格式检查：没有向厂商发请求，也没有出网。"
}
```

**它不测试密钥是否有效。** 真实连通性要等 `/v1/chat` 接线，且会产生费用；
这一版不在注册页偷偷发请求，也不把「格式对」说成「能用了」。

## 3 存储

```
<Home>/reassay/
  setup.json       0600  显示名、owner/project、世界根；不含密钥
  credential.json  0600  当前厂商 + 密钥
```

- `<Home>` 默认 `~/.reassay`；`REASSAY_HOME` 可以改；
- 目录 `0700`，文件 `0600`；写入用 temp + rename，半截文件不会变成「注册成功」；
- 密钥按**单厂商**保存：换厂商会覆盖上一条；这是「BYOK 一把 key」的最简模型；
- 没有 `GET` 密钥的端点，也没有「导出密钥」。忘了就重新填。

**这不是密钥保险箱。** 同机的其它进程、拿到你用户目录的人都能读它；Windows
上 0600 的语义也弱于 Linux。真正的保护是 OS 账户与磁盘加密，代码不假装
自己能把明文密钥变成密文。

## 4 与界面的关系

- 界面是 **stub**：`?setup=1`（或顶栏「设置」）打开一个面板，显示状态、表单、
  端点清单；注册与保存会真的打上面两个 POST，但**不会**因此就能发消息/做项目。
- `cmd/reassay` 启动时如果发现未注册，会把浏览器指到 `?setup=1`；已注册则开
  正常界面。这只是入口顺序，不代表写操作已接线。
- `GET /api/setup/providers` 里的 `env` 只是环境变量**名**，不是值；厂商目录
  里没有密钥。

## 5 安全边界

| 风险 | 现在怎么处理 | 没做什么 |
|---|---|---|
| 任意网页 POST 回环 | `X-Reassay: 1` + `Origin` 同源检查；`OPTIONS` 不回应 | 没有 token；同机进程可直接调 |
| 密钥出现在日志/响应 | 响应只有 `key_hint`；`setup.json` 不含密钥 | 没有内存擦除；没有加密存储 |
| 路径穿越 | `owner`/`project` 用 `world.ValidSegment`；`workspace` 只记录，不拼虚拟路径 | 没有校验 workspace 是否可写 |
| 误把格式检查当连通测试 | `mode:"format"` + `note` 明说没出网 | 没有真实连通性测试 |

## 6 还没接的（诚实清单）

- `POST /api/ask`、`/api/approve`、`/api/undo` 都不存在；注册完还不能真正发一轮。
- `POST /api/file` 已存在，但界面保存按钮还没接；`?setup=1` 也不会打开工程。
- 没有从 `setup.json` 自动打开世界：`reassay -root` 仍由命令行决定。
- 没有多厂商并存、没有环境变量与配置的优先级说明（`llm.Client.Key` 目前还没有
  接 `setup.Store.Key`；接的时候应定「显式配置 > 环境变量」）。
- 没有远端身份、同步、团队；这一层刻意不做。

## 7 怎么验

```sh
cd go
go test ./setup ./host -run 'TestSetup|TestProvider|TestCatalogue' -count=1 -v
```

用例覆盖：未注册状态、缺省值、落盘后重开、坏 workspace/owner/project、未注册
先配 key、空 key 沿用、换厂商拒绝、key 不进 `setup.json`、`KeyHint` 不泄漏、
`X-Reassay` 缺失 403、`/api/setup/check` 只做格式检查。

---

**下一步（按顺序）**：`POST /api/ask` 接 agent 循环 → 界面 brief 输入框 → 真实
模型连通性测试（带费用提示）→ `POST /api/undo`。在这些之前，注册页只是
「把必要的选择记下来」，不是「软件能用了」。
