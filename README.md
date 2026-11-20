# ReAssay

2026-11-21。基于 PI 开发。

给一份消息文件，调一次模型，拿回文本。

## 跑

```sh
cd go
go run ./cmd/ask -model gpt-5.2 msg.txt
```

密钥从环境变量读（`OPENAI_API_KEY` 等，见 [.env.example](.env.example)）。

```sh
# 换厂商
go run ./cmd/ask -provider anthropic -model claude-x msg.txt

# 自建网关：直接给地址，按 OpenAI 形状发
go run ./cmd/ask -provider http://127.0.0.1:8000/v1 -model local msg.txt

# 从标准输入
echo "在吗" | go run ./cmd/ask -model gpt-5.2 -
```

消息文件就是分段的文本，续行自动接上：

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
