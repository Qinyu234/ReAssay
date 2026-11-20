# ReAssay

2026-11-20。基于 PI 开发。

## 当前状态

- **核心**：`packages/core/` —— 用 PI 自己的 `@earendil-works/pi-schema`。合同、记录、承诺表是 schema；注册门槛是编译后的检查。核心唯一做的事是**拒绝**。
- **第一个原型**：`bin/call.ts` —— 给一个 message 文件，从 `api_keys` 块里取 key（磁盘上只有 ECC 密文），按厂商的形状发出去，拿回文本。
- **协议层**：`packages/core/src/wire/` —— 四种请求形状（openai-chat / openai-responses / anthropic-messages / gemini）自己写，抄 PI 的分层，不依赖 pi-ai。
- **厂商**：`packages/core/src/catalog.ts` —— 19 家，全是数据。加一家厂商 = 加一条记录。

## 目录

| 路径 | 是什么 |
|---|---|
| `packages/core/src/wire/` | 四种请求形状的适配器 + 共用的 HTTP 层 |
| `packages/core/src/catalog.ts` | 厂商表：形状、baseUrl、环境变量提示、模型提示 |
| `packages/core/src/api-keys.ts` | 密钥信封 + CredentialStore（read/list/modify/delete） |
| `packages/core/src/bin/call.ts` | 原型入口：identity / seal / list / vendors / call |
| `packages/core/test/` | 10 个测试：门槛会拒什么、记录必须带哪些字段 |
| `core/PROCEDURE.md` | 改核心的三样交付物与驳回条件 |
| `core/versions.sha256` | 核心摘要账，只追加 |
| `notes/` | 从零开始的思考记录（01–07） |
| `archive/` | v1 文档 |
| `research/` | 外部参考代码，不入库 |

## 跑

```sh
npm install
npm test

# 1. 造私钥（只造一次，覆盖等于废掉所有已封的信封）
npm run model identity

# 2. 把 key 封进 api_keys 块。key 从 stdin 进，不走命令行
echo $DEEPSEEK_API_KEY | npm run model seal -- --provider deepseek --model deepseek-flash

# 3. 看封了什么（不解密）、看有哪些厂商
npm run model list
npm run model vendors

# 4. 把 message 文件发出去
npm run model call -- --message msg.txt
npm run model call -- --message msg.txt --provider anthropic --model claude-haiku-4-5
```

## 厂商与形状

请求形状只有四种，都是自己写的、约 330 行：

| wire | 路径 | 鉴权 | 谁用 |
|---|---|---|---|
| `openai-chat` | `POST /chat/completions` | `Authorization: Bearer` | DeepSeek、Kimi、Qwen、智谱、火山、xAI、Mistral、OpenRouter、硅基流动、Groq、Together、Cerebras |
| `openai-responses` | `POST /responses` | `Authorization: Bearer` | OpenAI |
| `anthropic-messages` | `POST /v1/messages` | `x-api-key`（或 Bearer） | Anthropic、OpenRouter 的 Anthropic 形状 |
| `gemini` | `POST /models/{m}:generateContent` | `x-goog-api-key` | Google Gemini |

厂商表在 [catalog.ts](packages/core/src/catalog.ts)，19 条记录。加一家厂商是加一行数据；加形状才要写代码。

模型 id 不做硬校验——只给提示。硬校验的代价是「新模型上线那天你就用不了」。

## 密钥怎么放

- 私钥 `secrets/identity.pem`（PKCS8 PEM，0600），`secrets/` 不入库。
- `secrets/api_keys.json` 里每个 provider 一个信封：一次性 ECDH(P-256) → HKDF-SHA256 → AES-256-GCM，AAD 绑定 provider 名。挪一个信封到别的 provider 名下会解不开，而不是「解开了但用错」。
- 文件本身不是凭据：偷到 `api_keys.json` 还需要私钥。
- 存储接口照抄 PI 的 `CredentialStore`（read / list / modify / delete），类型与实现是自己的。
- 不做环境变量兜底：key 只从 `api_keys` 块来。

## 下一步

把门槛接到记录层：让 `model.call` 的每次调用在链上留一条 `instruction`（attempt → reply → usage）。
