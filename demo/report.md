# ReAssay 六语言端到端演示

- 生成时间：2026-11-23 03:34:25
- 耗时：8.039s
- 世界根：`C:/Users/Public/WorkPlace/ReAssay/.tmp/langdemo/world`
- 完整 trace：`C:/Users/Public/WorkPlace/ReAssay/.tmp/langdemo/world/.reassay/traces/19224-1795376057654269300.jsonl`
- trace id：`b4b2433f60a15d915e3cd7c53407adc2`
- 根 span id：`639dc883009a00b3`
- 指令链：`13` 条记录，`Verify()` = true
- 证据：`demo/evidence/trace-head.jsonl`、`demo/evidence/chain-tail.jsonl`

## 汇总

| 语言 | 源文件 | 命令数 | 全部 exit 0 | 可逆性 | 残差 |
| --- | --- | --- | --- | --- | --- |
| Go | 4 | 3 | true | reversible | - |
| TypeScript | 1 | 1 | true | reversible | - |
| Rust | 1 | 2 | true | reversible | - |
| Java | 1 | 2 | true | reversible | - |
| Python | 1 | 1 | true | reversible | - |
| C | 1 | 2 | true | reversible | - |

## Go

源文件：

- `demo/languages/go/go.mod`
- `demo/languages/go/wordcount.go`
- `demo/languages/go/wordcount_test.go`
- `demo/languages/go/main.go`

命令与结果：

| # | 命令 | exit | 可逆性 | 残差 | seq | trace id | span id |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `cd go && go test ./...` | 0 | reversible | - | 0 | `b4b2433f60a15d915e3cd7c53407adc2` | `aa3013d4346aaccd` |
| 2 | `cd go && go build -o go-app.exe .` | 0 | reversible | - | 5 | `b4b2433f60a15d915e3cd7c53407adc2` | `7673919ee454de84` |
| 3 | `cd go && ./go-app.exe main.go` | 0 | reversible | - | 0 | `b4b2433f60a15d915e3cd7c53407adc2` | `71586631a75f6993` |

关键输出：

1. `cd go && go test ./...`

```text
ok  	demo/wordcount	(cached)
```

2. `cd go && go build -o go-app.exe .`

```text
(no output)
```

3. `cd go && ./go-app.exe main.go`

```text
GO_OK total=76 unique=36 top=os:6
```


## TypeScript

源文件：

- `demo/languages/ts/app.ts`

命令与结果：

| # | 命令 | exit | 可逆性 | 残差 | seq | trace id | span id |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `cd ts && node --experimental-strip-types app.ts` | 0 | reversible | - | 0 | `b4b2433f60a15d915e3cd7c53407adc2` | `206854718d19cbc6` |

关键输出：

1. `cd ts && node --experimental-strip-types app.ts`

```text
TS_OK hits=1 misses=1 evictions=1 keys=a,c total=5
```


## Rust

源文件：

- `demo/languages/rust/main.rs`

命令与结果：

| # | 命令 | exit | 可逆性 | 残差 | seq | trace id | span id |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `cd rust && rustc main.rs -O -o rust-app.exe` | 0 | reversible | - | 8 | `b4b2433f60a15d915e3cd7c53407adc2` | `9547dd6cafb93eef` |
| 2 | `cd rust && ./rust-app.exe` | 0 | reversible | - | 0 | `b4b2433f60a15d915e3cd7c53407adc2` | `e8d7ff0aa680a52c` |

关键输出：

1. `cd rust && rustc main.rs -O -o rust-app.exe`

```text
(no output)
```

2. `cd rust && ./rust-app.exe`

```text
RUST_OK words=6 chunks=3 bytes=35
```


## Java

源文件：

- `demo/languages/java/Main.java`

命令与结果：

| # | 命令 | exit | 可逆性 | 残差 | seq | trace id | span id |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `cd java && javac Main.java` | 0 | reversible | - | 10 | `b4b2433f60a15d915e3cd7c53407adc2` | `e710edf507d2497f` |
| 2 | `cd java && java Main` | 0 | reversible | - | 0 | `b4b2433f60a15d915e3cd7c53407adc2` | `a88602d58a978184` |

关键输出：

1. `cd java && javac Main.java`

```text
(no output)
```

2. `cd java && java Main`

```text
JAVA_OK tasks=3 cost=60 workers=3
```


## Python

源文件：

- `demo/languages/python/app.py`

命令与结果：

| # | 命令 | exit | 可逆性 | 残差 | seq | trace id | span id |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `cd python && uv run --no-project --python 3.12 app.py` | 0 | reversible | - | 0 | `b4b2433f60a15d915e3cd7c53407adc2` | `a58136d12a9b6a18` |

关键输出：

1. `cd python && uv run --no-project --python 3.12 app.py`

```text
PY_OK jobs=3 total=15
```


## C

源文件：

- `demo/languages/c/app.c`

命令与结果：

| # | 命令 | exit | 可逆性 | 残差 | seq | trace id | span id |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `cd c && cl /nologo /W4 /O2 /Fe:c-app.exe app.c` | 0 | reversible | - | 13 | `b4b2433f60a15d915e3cd7c53407adc2` | `de1905be7b9f58cd` |
| 2 | `cd c && ./c-app.exe` | 0 | reversible | - | 0 | `b4b2433f60a15d915e3cd7c53407adc2` | `0a583a160fa9e4c9` |

关键输出：

1. `cd c && cl /nologo /W4 /O2 /Fe:c-app.exe app.c`

```text
app.c
```

2. `cd c && ./c-app.exe`

```text
C_OK words=12 unique=9 top=the:3
```

## 断言说明

- 每次调用都断言 `op.Denied == false` 且 `res.ExitCode == 0`。
- 测试与运行命令还断言输出包含固定 marker；构建命令没有稳定文本输出，由退出码和后续运行成功共同证明。
- `TraceID`、`SpanID` 来自每次 `tool.execute` 的 trace span，`seq` 来自指令链记录序号；`seq=0` 表示该命令没有写入世界，链没有新增记录。
- `demo/evidence/chain-tail.jsonl` 保留链尾记录的元数据、hash 以及每对前向/逆向操作的路径和内容字节数，省略大块二进制内容。

## 缺口

- TypeScript：通过 Node `--experimental-strip-types` 直接运行，未运行 `tsc`，因此没有类型检查；类型错误不会被这次演示发现。
- C：依赖本机 MSVC `cl` 和 `vcvars64.bat` 注入的 `INCLUDE`、`LIB`、`PATH`；编译器缓存、Windows SDK 系统头文件和系统库都在世界外，ReAssay 不记录也无法撤销这些变化。
- Go/Rust/Java/Python：Go build cache、Rust 编译临时目录、JVM 运行时缓存、uv/Python 解释器与包缓存都在世界外；世界内只记录源码和编译产物，外部缓存变化没有指令链记录。演示把 `UV_CACHE_DIR` 固定到 `.tmp/langdemo/uv-cache`，并用 `UV_PYTHON` 指向本机已缓存的 CPython 3.12，避免污染全局 uv 缓存。
- 没有 LSP、调试器、测试发现或覆盖率的端到端支持；测试只通过退出码和文本 marker 断言，不包含 IDE 诊断。
