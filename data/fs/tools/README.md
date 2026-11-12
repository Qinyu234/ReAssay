# data/fs/tools — MCP 工具描述（FS 树内）

- `base/`：预置工具（入库）
- `append/`：本地/实验追加或同名覆盖（可 gitignore 部分文件）

加载顺序：`base` → `append`（同名后者覆盖）。`x-reassay.bash` 代入后走 FS 图 SM 或 `sql` 子语法。

```bash
cargo run -p reassay-model -- tools-list
cargo run -p reassay-model -- tools-call <root> fs_write '{"path":"a.txt","content":"hi"}'
```
