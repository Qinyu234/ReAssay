# ReAssay

2026-11-21。基于 PI 开发。

给一份消息文件，调一次模型，拿回文本。

## 跑

```sh
cd go
go run ./cmd/ask -model gpt-5.2 "你好"
```

密钥和默认厂商/模型从环境变量读（`OPENAI_API_KEY`、`LLM_PROVIDER`、`LLM_MODEL`，见 [.env.example](.env.example)）。

```sh
# 换厂商
go run ./cmd/ask -provider anthropic -model claude-x "你好"

# 自建网关：直接给地址，按 OpenAI 形状发
go run ./cmd/ask -provider http://127.0.0.1:8000/v1 -model local "你好"

# 消息文件（或 - 表示 stdin）
go run ./cmd/ask -model gpt-5.2 msg.txt
go run ./cmd/ask -model gpt-5.2 - < msg.txt

# 会话：接着上次聊
go run ./cmd/ask -model gpt-5.2 -s work "第一句"
go run ./cmd/ask -model gpt-5.2 -s work "接着说"
```

## 会话

`sessions/work.jsonl`，一行一条消息，只追加：

```
{"role":"user","content":"记住一个数字：47。只回一个字：好"}
{"role":"assistant","content":"好"}
{"role":"user","content":"刚才那个数字是几？只回数字"}
{"role":"assistant","content":"47"}
```

没有状态机。回退就是删掉最后几行；分叉就是复制文件；看完就是 `cat`。
第一行可以是 `system`，作为这一段的系统提示，之后不再变。

消息文件是另一回事：分段的文本，续行自动接上。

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
| `go/cmd/ask/` | 命令行：消息文件 → 回答 |
| `go/watch/` | 另一个工具：盯价格页有没有变 |
| `core/WIRE-SPEC.md` | 四种 wire 的差异、厂商矩阵、出处 |
| `notes/` | 思考记录 |
| `archive/` | v1 文档 |

## 没做的

- 流式。一次拿完，简单。
- 工具调用、多模态、思考块回传。
- 重试和退避。失败就是失败。
- 密钥加密存储。现在读环境变量——它是保护密钥的，和调通无关，等需要再包。
- 缓存优化。前缀缓存是厂商自动做的，我们既看不到也影响不了，见 [WIRE-SPEC Q17](core/WIRE-SPEC.md)。
