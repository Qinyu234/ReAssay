# data/ — registered world assets (not source)

Opposite `src/` / `crates/`: this directory holds only static assets for registered entities such as **FS / SQL**.

| Path | Entity | Content |
|---|---|---|
| `fs/tools/base/` | FS | Preset MCP tool JSON |
| `fs/tools/append/` | FS | Appended / same-name overrides |
| `sql/schema/` | SQL | sqlite / pgsql isomorphic DDL |
| `model/pricing/` | Model | inference pricing SQL; synced from the public feed (see SOURCE.md) |

The runtime user tree stays at repo root `user/` (gitignored) and does not go in this directory.
