# 工具端口：12 指令的六种语言实现

唯一运行引擎是仓库根 `src/`（Rust，零依赖，含真实 tombstone 对象库与 append-only 重放）。其余五种是**同一份契约**的端口，但形态分两类：py3 已是**拦截式 shim**（源码变换提取路径），其余四种仍是镜像参考实现，待按 ADR-0012 重构。

## 契约

- 8 条可变：`write` `edit` `insert` `append` `delete_path` `restore_path` `copy_path` `move_path`
- 4 条只读观测：`read` `list_dir` `stat_path` `stat_blob`
- 每条可变指令带逆元；`delete_path` = 墓碑（字节留对象库、文件不可见），`restore_path` = 解墓碑。
- 文法与字段以 Rust `src/instruction.rs` 的 `Command` 枚举为准；各端口用同名结构/类映射。

## 拦截式 shim（源码变换，ADR-0012）

py3 端口已实现「标准库实现 + 前置逻辑检查层」：

- `execute(ws, command, policy)`：唯一门，先跑权限函数 `policy(kind, path)`，再算逆元、再应用，返回逆元供记录。默认 `allow_all`，示例 `deny_all` 证明 precheck 生效。
- 检查版函数 `checked_write_text/checked_write_bytes/checked_remove/checked_move/checked_copy`：路由到默认工作区的 `execute` 门。
- `transform_source(src)`：AST 重写，把脚本里的 `os.remove`/`os.rename`/`os.replace`/`shutil.copy`/`shutil.copyfile` 与 `Path(...).write_text/write_bytes/unlink/rename` 替换为 `_ra.checked_*`，实现「编译前函数替换」。`run_checked(script, ws)` 端到端执行替换后的脚本。`tools/py3/test_reassay_fs.py` 验证 precheck 拦截、逆元回放与变换正确性。

## 文件

| 文件 | 语言 | 说明 |
|---|---|---|
| `py3/reassay_fs.py` | Python 3 | 拦截式 shim：`Workspace` + `execute` 门 + `transform_source` |
| `py3/test_reassay_fs.py` | Python 3 | shim 测试（precheck / 逆元 / 变换） |
| `go/reassay_fs.go` | Go | `go.mod` 同目录，stdlib only（待重构为 shim） |
| `ts/reassay_fs.ts` | TypeScript | Node stdlib，ESM（待重构） |
| `java/ReassayFs.java` | Java | `ReassayFs.Command` + `Workspace`（待重构） |
| `c/reassay_fs.c` | C (C99/POSIX) | `Workspace` + `Command`（待重构） |
| `desktop/` | Wails + htmx | 桌面壳骨架：Go 后端作 Rust CLI sidecar 桥，htmx 片段、无 SSR |

## 运行

- py3：`cd tools/py3 && python test_reassay_fs.py`
- go：`cd tools/go && go build ./...`
- ts：`cd tools/ts && npx tsx reassay_fs.ts`
- java：`javac tools/java/ReassayFs.java`
- c：`cc -std=c99 -o /tmp/ra tools/c/reassay_fs.c`
- desktop：`cd tools/desktop && wails build`（需先 `go install github.com/wailsapp/wails/v3/cmd/wails@latest`；vendor `frontend/htmx.min.js`）

这些端口是**参考/骨架实现**，不是构建系统的一部分；CI 不编译它们。

## 已知偏差（文档对照）

- C 端口 `ws_stat_blob` 是占位实现，返回 `len=<字节数>` 而非 SHA-256；其余 4 个端口与 Rust `src/` 均返回真 SHA-256。
- 本机有 go/py3/node，无 javac/cc/wails/tsx：go 端口 `go build` 通过、py3 测试通过；java/c 端口未编译验证，ts 与 desktop 未运行。
- 注释已最小化：`src/` 零注释，端口已清除文件头与段落注释。「单文件单函数」为后续偏好，端口目前仍是单文件多函数，未拆分。
