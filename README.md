# ReAssay

2026-11-20。基于 PI 开发。

## 当前状态

- **核心**：`packages/core/` —— PI 的一个包（`@reassay/core`），用 PI 自己的 `@earendil-works/pi-schema` 和 `@earendil-works/pi-ai`。合同、记录、承诺表是 schema；注册门槛是编译后的检查。核心唯一做的事是**拒绝**。
- **第一个原型**：`bin/call.ts` —— 给一个 message 文件，从 `api_keys` 块里取 key（磁盘上只有 ECC 密文），交给 pi-ai 发出去，拿回文本。
- **参考代码**：`research/` 不入版本库。PI 源码文档在 `research/pi-docs/pi-mono/`。
- **历史**：v1 全部代码在 git tag `pre-erase`；v1 全部文档在 `archive/`。

## 目录

| 路径 | 是什么 |
|---|---|
| `packages/core/src/` | 核心：合同、门槛、记录、承诺、ECC 信封、模型调用 |
| `packages/core/src/bin/call.ts` | 原型入口：identity / seal / list / call |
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

# 3. 看封了什么（不解密）
npm run model list

# 4. 把 message 文件发出去
npm run model call -- --message msg.txt
```

## 密钥怎么放

- 私钥 `secrets/identity.pem`（PKCS8 PEM，0600），`secrets/` 不入库。
- `secrets/api_keys.json` 里每个 provider 一个信封：一次性 ECDH(P-256) → HKDF-SHA256 → AES-256-GCM，AAD 绑定 provider 名。挪一个信封到别的 provider 名下会解不开，而不是「解开了但用错」。
- 文件本身不是凭据：偷到 `api_keys.json` 还需要私钥。
- `api_keys.json` 就是 PI 的 `CredentialStore`。PI 调 `store.read(provider)` 拿 key，请求、重试、计费都是 pi-ai 的。

## 下一步

把门槛接到记录层：PI 的 `durable` jsonl 存储，让 `model.call` 的每次调用在链上留一条 `instruction`（attempt → reply → usage）。
