# data/ — 已注册世界资产（非源码）

与 `src/` / `crates/` 对立：这里只放 **FS / SQL** 等已登记实体的静态资产。

| 路径 | 实体 | 内容 |
|---|---|---|
| `fs/tools/base/` | FS | 预置 MCP 工具 JSON |
| `fs/tools/append/` | FS | 追加/同名覆盖 |
| `sql/schema/` | SQL | sqlite / pgsql 同构 DDL |
| `model/pricing/` | Model | inference 计价 SQL；公开 feed 同步（见 SOURCE.md） |

运行期用户树仍在仓库根 `user/`（gitignore），不进本目录。
