# ReAssay

2026-11-21。基于 PI 开发。

发一条消息，拿回回答，再把这一轮追加进日志。

## 跑

```sh
cd go
go run ./cmd/msg -model gpt-5.2 "你好"
```

密钥和默认厂商/模型从环境变量读（`OPENAI_API_KEY`、`LLM_PROVIDER`、`LLM_MODEL`，见 [.env.example](.env.example)）。

```sh
# 换厂商
go run ./cmd/msg -provider anthropic -model claude-x "你好"

# 自建网关：直接给地址，按 OpenAI 形状发
go run ./cmd/msg -provider http://127.0.0.1:8000/v1 -model local "你好"

# 带 bash 工具（执行器是系统 bash，临时脚手架）
go run ./cmd/msg -model gpt-5.2 -tools "看一下当前目录"

# 从文件或 stdin
go run ./cmd/msg -model gpt-5.2 msg.txt
go run ./cmd/msg -model gpt-5.2 - < msg.txt
```

输出：

```
47
— deepseek-flash [s1] | 输入 53（命中 0）输出 33 | TTFT 302ms | 总 958ms | 56 tok/s
```

`TTFT` 是首个 token 到达的耗时；`—` 表示没测到（非流式，或者这个形状还没实现流式）。

看历史：

```sh
go run ./cmd/msglog        # 各段会话：轮数、输入、命中、输出、平均 TTFT、平均耗时
go run ./cmd/msglog s3     # 某一段的全文，每轮后面跟该轮的测量值
```

## 会话

会话**不是参数，是算出来的**：日志里同一个 `provider*model` 连续出现的那一段。

```
logs/events.jsonl    一行一个事件，只追加

{"session":"s1","provider":"deepseek","model":"deepseek-flash","role":"user",...}
{"session":"s1","provider":"deepseek","model":"deepseek-flash","role":"assistant",...}
{"session":"s2","provider":"deepseek","model":"deepseek-v4-pro","role":"user",...}
```

- 接着说 → 最后一条还是同一个 `provider*model`，就接在 `s1` 上
- 换模型 → 断开了，下一段是 `s2`，历史从空开始
- 切回去 → 也是新的一段（不连续就不续）
- 回看 / 分叉 → 直接看文件，或者复制出来改 `session` 字段

按 `provider*model` 分组是因为**缓存的前缀只在同一个 provider*model 内才有意义**，
别的组合之间连比较都不成立。

消息文件是另一回事：分段的文本，续行自动接上。`-system` 只作用于这一次调用，不写进日志。

```
system: 你是助手
user: 第一问
assistant: 第一答
user: 第二问
```

没有角色前缀时，整份文件当成一条 user 消息。

## 四种形状

`openai-chat` 是基准，另外三种是偏离。加厂商是加数据，加形状才要写代码。

| wire | 路径 | 鉴权 | 谁用 |
|---|---|---|---|
| `openai-chat` | `POST /chat/completions` | `Authorization: Bearer` | OpenAI、DeepSeek、Kimi、Qwen、OpenRouter、所有自建网关 |
| `anthropic` | `POST /messages` | `x-api-key` + `anthropic-version` | Anthropic |
| `gemini` | `POST /models/{m}:generateContent` | `x-goog-api-key` | Google |
| `openai-responses` | `POST /responses` | `Authorization: Bearer` | 代码里有，默认不走 |

差异清单和厂商细节在 [core/WIRE-SPEC.md](core/WIRE-SPEC.md)。

## 目录

| 路径 | 是什么 |
|---|---|
| `go/llm/` | 调用本身：四种 wire 的编解码、厂商表、鉴权 |
| `go/agent/` | 工具循环：注册 bash、执行、把结果接回消息 |
| `go/store/` | 事件日志：追加、读取、会话推导、汇总 |
| `go/cmd/msg/` | 发一条消息，追加一轮 |
| `go/cmd/msglog/` | 看历史：列会话、看某段全文 |
| `go/watch/` | 另一个工具：盯价格页有没有变 |
| `core/WIRE-SPEC.md` | 四种 wire 的差异、厂商矩阵、出处 |
| `notes/` | 思考记录 |
| `archive/` | v1 文档 |

## 没做的

- 流式四种形状都实现了（照 PI 的实现核对），但只有 openai 形状对着真厂商跑过；Anthropic/Gemini/responses 只有假服务器验过。
- 工具调用只有 openai 形状（Anthropic/Gemini 的工具格式还没写）；多模态、思考块回传也没有。
- 重试和退避。失败就是失败。
- 密钥加密存储。现在读环境变量——它是保护密钥的，和调通无关，等需要再包。
- 缓存优化。前缀缓存是厂商自动做的，我们既看不到也影响不了，见 [WIRE-SPEC Q17](core/WIRE-SPEC.md)。
