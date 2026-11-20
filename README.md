# ReAssay

2026-11-20。基于 PI 开发。

## 当前状态

- **核心**：`packages/core/` —— PI 的一个包（`@reassay/core`），用 PI 自己的 `@earendil-works/pi-schema` 写。合同、记录、承诺表是 schema；注册门槛是编译后的检查。核心唯一做的事是**拒绝**。
- **参考代码**：`research/` 不入版本库。PI 源码在 `research/pi-src/`（16.7 MB，tarball 展开）。
- **历史**：v1 全部代码在 git tag `pre-erase`；v1 全部文档在 `archive/`。

## 目录

| 路径 | 是什么 |
|---|---|
| `packages/core/src/` | 核心五个文件（承诺的 SSOT） |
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
```

## 下一步

把门槛接到真实注册路径：PI 的 `chord` 合同 + `durable` 的 jsonl 存储。