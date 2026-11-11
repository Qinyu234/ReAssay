# tools/ — MCP 格式自定义工具

更新 2026-11-11。

每个 `*.json`＝[MCP Tool](https://modelcontextprotocol.io/specification/2025-03-26/server/tools) 描述：

- `name` / `description` / `inputSchema`（通用 MCP）
- 可选 `annotations`
- 扩展 `x-reassay.bash`：参数代入后走**同一套拦截 bash → Engine**（与 MCP/`complete` 同形）

```bash
cargo run -p reassay-model -- tools-list
cargo run -p reassay-model -- tools-call <root> fs_write '{"path":"a.txt","content":"hi"}'
```

新增工具：复制一份 JSON，改 `name`/`inputSchema`/`x-reassay.bash`（`{arg}` 占位）。无 bash 映射的不要进本目录（sql/api 走 External Adapter）。
