# Pricing data source

**Do not hand-author model price tables.** Refresh from the public unified feed:

- Project: [aicostbudget/ai-api-pricing-data](https://github.com/aicostbudget/ai-api-pricing-data)
- JSON: `https://aicostbudget.github.io/ai-api-pricing-data/api/v1/prices.json`
- License: **CC BY 4.0** (data) / MIT (code)
- Scope here: **LLM inference** only (text token in/out/cache/batch). Skip OCR, TTS, image-gen, embeddings.

```bash
cargo run -p reassay-model -- pricing-sync
```

Writes `pricing.sqlite` next to this file (gitignored if large; regenerate in CI/dev).

Schema: [`schema.sql`](schema.sql). Tracks `effective_from`/`effective_to`, `underlying_revision` (e.g. deepseek-flash → V4.1-Flash-1017), batch + output components.

百炼 / DashScope: import feed 中的 `alibaba-qwen` 行即可。按 key 的 MaaS 可见性/配额**暂不考虑**，以后用到再补。
