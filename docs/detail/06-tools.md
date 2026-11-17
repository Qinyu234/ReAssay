# 工具：分类与指令集

更新 2026-11-14。排序见 [`02-priority.md`](../02-priority.md)；机制见 [`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)。

## 三层，不是一层

指令分三处，别混：

| 面 | 归谁 | 里面有什么 |
|---|---|---|
| **FS** | 内核原语，受保护 | `cat`/`ls`/`rm`/`cp`/`mv`/`grep`/…，世界 = (path, bytes)。**只有 fs 相关的词** |
| **SQL** | 内核原语，受保护 | `sql` 子语法 |
| **可注册指令集** | [`ServiceTable`](../../src/kernel/registry.rs) | 语言工具链、包管理、浏览器、网络。一条条登记的**适配器** |

工具链不在 FS 面里。它们不是 fs 指令，是登记项；`Role::Adapter`——能产指令、不写受保护内容。
一张表，**model server 与 human server 共用，没有谁多一份、也没有谁少一份**。

这批工具是**第一轮预先构建好**的：它们自己的文件也是 FS+SQL 的形式，于是有个元构建的
循环——要写 FS 得先有工具，而工具又要靠写 FS 才建得出来。所以第一轮不进受保护内容，作为已登记
的适配器先在场；把工具自己建出来是后面的事。

## 保护的部分

只有**被保护的部分**值得逐条记录：它才是世界，才是 `verify` 与 `undo` 覆盖的范围。保护之外的东西——内存、缓存、构建产物、依赖树、工具链、网络、界面——不拍快照，只往 append-only 里写事件。

这条不是优化，是记录的边界。全记的代价马上就能看见：一次 `cargo build` 是几千条指令加前像，一次模型调用变成一次全量快照。append-only 是**事件 I/O**，不是全世界的时间机器。

声明在 `<state>/surface`，一行一条，`#` 开头是注释，`!` 表示反向保留；**行序即优先级**，最后一条命中的胜。工具的派生面（`cargo`＝`target/`、`python`＝`__pycache__/`）排在文件规则之前，所以文件里的 `!` 能把它翻回来。空目录不在(path, bytes) 内容模型里，`!` 只能保住有字节的东西——要占位就得有个文件，和 `.gitkeep` 同理，不自造标记。

## 三种处置

| 处置 | 做法 | 代价 | 何时用 |
|---|---|---|---|
| **自己实现** | 用已有的 `fs.*` 原语与链直接做 | O(影响面) | 这条命令的效果已经有等价原语 |
| **拦截+使用** | 在世界的副本里跑真工具，差异合并成 `fs.*` | 一次 O(受保护树) 复制 | 效果是「工作树里文件的新增/改动/删除」，但算法不该我们重写 |
| **拒** | 入口拒，写 denial | — | 没有记账出口；效果不在世界；会起关不掉的进程 |

判据按顺序问四句：

1. **它的效应有记账出口吗？** 写受保护内容 → 落成 `fs.*`；出站 → 落成 `external` 事件。两个出口都没有 → 拒。
2. **对受保护内容的影响是「工作树里文件的新增/改动/删除」吗？** 不是 → 只记事件，不保证。
3. **这条命令的效果我们已经有原语吗？** 有 → 自己实现，别为了像它而绕一圈。
4. 都不是 → 拦截+使用。

第 1 句是唯一的硬门，而且它**不禁止网络**——网络有出口（事件），所以能过。它禁的是没有出口的效应：起一个我们看不见边界的进程、写一个我们不知道路径的地方、连一个我们说不出对端的环境。

第 3 句是最容易被跳过的一句：外部工具里有一部分功能，我们的链本来就承担着。

## git

### 一个结构性事实

`.git` 进不了世界（世界拒绝点开头的路径段），也拉不下来（网络被拒）。所以 git 的对象库里**只可能有我们自己写进去的东西**——它是链的一个派生视图，不是独立的历史来源。

推论：

- `git log` / `git show` 能看到的提交，全是我们自己的 `commit` 造出来的；
- `git checkout <sha>` 取回的内容，链里本来就有前像；
- 因此 git **不承担历史职责**。历史在链里，`records`/`undo`/`copy_workspace_at` 才是历史。

所以 git 这一层没有「自己实现」的项：它的语义绑在索引和对象库上，自己实现等于重写 git；而唯一值得自己实现的那部分（历史）已经不在它身上。

### 拦截时必须关掉的面

宿主机的 system config 常见 `core.autocrlf=true`，这样 git 存进去的字节和检出来的字节不是同一份，差分就会凭空多出改动，「精确还原前像」当场不成立。所以这些开关不是可选的：

| 面 | 关法 | 为什么 |
|---|---|---|
| 钩子 | `-c core.hooksPath=` 指向空目录 | 钩子是任意进程 |
| 换行转换 | `-c core.autocrlf=false -c core.safecrlf=false -c core.eol=lf` | 存进去的字节 ≠ 检出来的字节 |
| 过滤器 / LFS | `GIT_CONFIG_NOSYSTEM=1`，`GIT_CONFIG_GLOBAL` 指向空文件 | 过滤器是任意进程 |
| 分页器 / 编辑器 | `--no-pager`、`GIT_PAGER=cat`、`EDITOR=true` | 会起进程 |
| 凭证 / 协议 | `GIT_TERMINAL_PROMPT=0`、`GIT_ASKPASS=`、`GIT_ALLOW_PROTOCOL=https:git:file`、`-c protocol.ext.allow=never`、`-c credential.helper=` | 网络与交互 |
| 提交身份 | `GIT_AUTHOR_*` / `GIT_COMMITTER_*` 固定 | 同样的世界产出同样的字节 |
| 全局选项 | 调用方不得传 `-c`、`-C`、`--git-dir`、`--work-tree`、`--exec-path`、`--upload-pack`、`--receive-pack`、`--config-env` | 不能换掉库目录和执行体 |

库目录固定在 `<state>/vcs/`，工作树永远是影子；这两个位置由 wrapper 写死，调用方改不了。

### 命令集

| 命令 | 写什么 | 处置 | 备注 |
|---|---|---|---|
| `status` `diff` `log` `show` `grep` `blame` `describe` `rev-parse` `rev-list` `ls-files` `ls-tree` `cat-file` `show-ref` `merge-base` `reflog` | 无 | 拦截+使用 | 只读；不产指令，只产文本 |
| `checkout -- <path>` `restore` `clean` | 工作树 | 拦截+使用 | 纯写入/纯删除，差分即逆元 |
| `reset --hard` `checkout <branch>` `switch` `merge` `stash` `rebase` `cherry-pick` `revert` `apply` | 工作树＋索引/引用 | 拦截+使用 | 工作树那半可逆，其余是 git 自己的状态 |
| `rm` `mv` | 工作树＋索引 | 拦截+使用 | 删/改名是 `fs.rm`/`fs.mv`，索引更新归 git |
| `add` `commit` `branch` `tag` `hash-object` `update-index` `write-tree` `commit-tree` `update-ref` `symbolic-ref` | 索引/对象/引用 | 拦截+使用 | 受保护内容不变，合并通常为空；`commit` 只推 git 自己的状态 |
| `format-patch` `checkout-index` `merge-file` | 工作树 | 拦截+使用 | 新增文件，或单文件三方合并 |
| `init` | `.git` 骨架 | 拦截+使用 | 只建库，受保护内容不变 |
| `gc` `prune` `repack` `fsck` | 对象库 | 拒 | 只动 git 自己的库，没有世界收益；`prune` 且不可逆 |
| `worktree` `submodule` | 第二个工作树 / 嵌套库 | 拒 | 世界只有一个工作树；子模块要嵌套库且带 gitlink |
| `difftool` `mergetool` `gui` `help` `bisect run` `rebase --exec` | 起任意进程 | 拒 | 起什么由配置决定，我们关不掉 |
| `clone` | 工作树整份 | 拦截+使用 | 需 `Net`；对受保护内容的影响是整批 `fs.redirect` |
| `fetch` `ls-remote` | 对象库 / 无 | 拦截+使用 | 需 `Net`；受保护内容不变，只有出站 |
| `pull` | 工作树＋对象库 | 拦截+使用 | 需 `Net`；出站记账 + merge 的差分 |
| `push` | 远端 | 拦截+使用 | 需 `Net`，且过 0034 五步：后果在远端 |
| `remote` `submodule` `lfs` `send-email` `imap-send` | 配置 / 嵌套库 | 拒 | 对受保护内容的影响不在「工作树增删改」这一档里 |

### 代码在哪

`src/surface.rs`：保护面的解析与判定（`Surface::protects`）。

`src/external/`：`mod.rs` 是共用机制——准入骨架（`classify_*`）、影子（`Shadow`）、差分（`merge`）、入口（`run_in_shadow`）；`git.rs`、`cargo.rs`、`go.rs`、`node.rs`、`python.rs`、`java.rs` 各管一门工具的动词表与开关；`curl.rs` 是网络的唯一出口；`browser.rs` 是 `start URL`。

已跑通的两条往返：

- git：`init → add → commit → checkout -- <path>`，合并出来的每条指令都能 `undo` 回去。
- cargo：`cargo build --offline` 只合并 `Cargo.lock` 一条，`target/` 不进受保护内容。

## 外部与批准

网络和界面都是明显的外部，也都是要用的。默认信任，不需要每次证明。

批准分三层，从宽到严：

| 层 | 形式 | 用于 |
|---|---|---|
| **一次授予** | `Caps` 开一项能力：`Fs`·`Exec`·`Rust`·`Sql`·`Model`·`Net` | 常规外部：写受保护内容、跑脚本、编译、出站调用、界面 |
| **单次确认** | 0034 五步（风险清单 + 人类承诺） | 开了口子仍然危险：`push --force`、删远端引用、`vacuum`、截断历史 |
| **拒** | 入口拒，写 denial | 没有出口的效应 |

网络落在第一层：一次授予 `Net`，之后每次调用落一条 `external` 事件（目标、摘要、长度），**不记内容**，和 `read/1` 同一个原则。`git push` 落在第二层，因为它的后果在远端，开关关不住。

授予得有个**能敲的地方**，否则「一次授予」只是张纸：

```bash
reassay mcp-run <root> script.sh            # 只开 Fs + Exec（默认）
reassay mcp-run <root> script.sh net        # 再加 Net
reassay mcp-run <root> script.sh net,rust   # 再加 Rust
```

**关键不是拦住网络，而是每次都能说出发生了什么。** 所以能力门拒了也会写 denial：静默拒绝会让人看日志时以为脚本什么都没做。

### 网络只有一个出口：`curl`

`curl` 收的是**只读子集**：GET/HEAD、恰好一个 http/https URL。拒的形状是「效应没有记账出口」的那些：

| 拒什么 | 为什么 |
|---|---|
| `-d` `--data*` `-F` `-T` `-X` | 上传：远端收到了什么，我们这边没有记录 |
| `-u` `-H` `-b` `-c` `--netrc` | 凭证与会话：把宿主的身份带出去，日志里还得记密文 |
| `-k` `--cacert` `--cert` `--key` | 换 TLS 判定：连的是谁变得不可说 |
| `--proxy` `--resolve` `--connect-to` `--unix-socket` | 换对端：目标就不是 URL 里写的那个了 |
| `-K` `--config` | 读配置文件：命令行不再等于实际请求 |

允许的形状都只影响输出（`-s` `-S` `-f` `-L` `-i` `-I` `--compressed`）或落点（`-o FILE`、`-O`）。`-o` 写的是影子，差异照样合并成 `fs.*`——下载回来的文件是可逆的受保护内容。

### 界面：`start URL`

界面同样是外部，走同一层（`Caps` + 事件），不回到核心里。0038 删掉的是仓库里那套渲染层，不是「界面只能是内部的」。

`start URL` 把 URL 交给默认浏览器：要 `Cap::Exec`（它起一个进程），落一条 `ui/open` 事件，不写受保护内容。动词不造新词——Windows 的 shell 内建就是 `start`，Linux 是 `xdg-open`，macOS 是 `open`。

批准按**目标**分，不按 URL 形式分：

| 目标 | 要什么 | 为什么 |
|---|---|---|
| 回环（`localhost`、`127/8`、`[::1]`） | `Exec` | 本地开发：起个 dev server 再开自己的页面，不出网 |
| 其他主机 | `Exec` + `Net` | 机器真的发了 DNS 与请求，和 `curl` 是同一件事 |

判不出来就当外部（`user@host` 形状一律算外部），宁可多要一次授权，也不让出站从边角漏过去。

两条硬限制：只收 http/https（它不是文件打开器，也不是命令启动器），URL 里不许有 shell 元字符（`&` `|` `^` `%` `!` 引号空白）——`cmd /c start` 会把参数重新拼成一条命令行，拼进去的 `&` 就是第二条命令。

一句必须说清的话：**浏览器交出去之后，页面里的子请求（CDN 字体、外部接口）我们看不见也拦不住**。所以「回环就不碰网」只是通常成立，不是保证——浏览器是我们承认的外部面，它内部不是我们的世界。日志记的是「谁在何时开了哪个地址」，页面内容属于 `read` 那一档：读不需要出站处理。

## 语言

六种语言问同一组问题：构建、运行、格式化、依赖。**分类不等于可用**，先记本机事实（2026-11-14 实测）：

| 语言 | 本机情况 |
|---|---|
| Rust | `cargo`/`rustc`/`rustfmt` 在；`clippy` 组件没装 |
| Go | `go`/`gofmt` 在 |
| Python | PATH 上的 `python`/`py`/`pip` 全是坏的（Store 别名，退出码 9009）；只有 uv 管的 3.12 与仓内 `.venv` 可用 |
| JS/TS | `node`/`npm`/`pnpm` 在；`tsc` 不在；`vite` 8.3.8 已装在宿主全局（2026-11-14） |
| Java | `javac`/`jar`/`java` 在；`mvn`/`gradle` 不在 |
| C/C++ | `clang`/`cmake`/`ninja` 只在 msys 里、不在 PATH；`make`/`gcc` 没有；`cl.exe` 要 vcvars |

### 三条共同的规则

1. **派生面不进保护面。** 每个工具先声明自己写哪儿：`cargo`＝`target/`、`python`＝`__pycache__/`、`javac -d`＝输出目录、`clang`＝`.o` 与可执行文件；`npm` 更彻底——依赖树整个不进受保护内容，落在 `<state>/deps`（见下面「依赖树是工具链缓存」）。声明面里的差异不合并、不入链，只记一条 `external` 事件。**不搞名字黑名单**——那是在猜，声明才是确定的。
2. **字节一致靠开关。** 默认都不一致，实测：Rust 两次 release 构建差 20 字节（未定位）；`jar` 带条目时间戳（`--date` 可固定）；`clang` 链接带 PE 时间戳（`-Wl,--no-insert-timestamp` 可固定）；`.pyc` 默认嵌 mtime（`compileall --invalidation-mode checked-hash` 可固定）。`go build`、`javac`、`clang -c` 实测字节一致。
3. **会起子进程的构建走单次确认。** `build.rs`、proc-macro、`go generate`、npm 的 install 钩子、`make`、注解处理器——跑什么由源码决定，我们看不见边界。判据第 1 句：没有出口 → 五步。

### 逐语言

| 语言 | 构建 | 运行 | 格式化 | 依赖 |
|---|---|---|---|---|
| Rust | `cargo build` | `cargo run` | `cargo fmt`（`rustfmt` 不单独接） | `cargo add` 入站：授予 + 锁 |
| Go | `go build` | `go run .` | `go fmt`（`gofmt` 是另一个程序，不接） | `go get`/`go mod tidy` 入站：`go.sum` |
| Python | 没有构建步骤 | `python FILE`；本机走 `uv run python FILE` | `ruff` 未接 | `pip`/`uv` 入站：授予 + 锁；`uv python find`/`pin` 收，`install` 拒 |
| JS/TS | `vite build`（`node node_modules/vite/bin/vite.js build`） | `node FILE` | `prettier` 未接 | `npm install`/`ci` 入站：只把清单写回世界，依赖树进工具链缓存（见下） |
| Java | `javac` | `java -cp` | — | `mvn`/`gradle` 拒：插件是任意代码 |
| C/C++ | **禁止纳入**（[`ROADMAP`](../../ROADMAP.md)） | — | — | — |

「未接」不是漏写：本机也没有那些程序（`tsc`、`ruff`、`prettier`、`clang` 都不在 PATH）。接了就是接一个跑不起来的命令。

Python 那一行要说明白：本机 PATH 上的 `python`/`python3`/`py` 全是 0 字节的 Store 别名（退出码 9009），**能跑的是 uv 管的 3.12**。所以 `uv` 不是可选装饰：`uv python find` 是「解释器在哪」的唯一答案，`uv run python FILE` 是唯一真的能跑起来的形态。这两条都有真跑过的集成测试。

### 依赖树是工具链缓存，不是受保护内容

`npm install` 不在影子里跑，跑在 `<state>/deps`：

```
package.json + lockfile  →  世界（真相，进链、可逆）
node_modules             →  <state>/deps（缓存，由清单唯一确定，不进链）
```

理由和 `cargo` 的 registry、`target/` 同一档：**一个 Dockerfile 里只有 `RUN npm ci`，镜像里没有清单的副本**——清单是声明，树是声明的产物。所以：

- 进受保护内容只有两份文件：`package.json`、`package-lock.json`（`install --save-dev` 改前者，`install` 写后者）。每份都是一条 `fs.*`，有前像，能 `undo`。
- 跑的时候才把树接进影子：`<shadow>/work/node_modules` 是指向缓存的 junction。`collect` 跳过链接，所以合并时它既不是新增也不是删除。
- 不读宿主的 `~/.npmrc`（registry 与凭证），缓存也不落 `%LOCALAPPDATA%`——和 `curl` 拒收 `-u/-H` 同一条理由。

这条也顺手解掉了原来那个死结：(path, bytes) 内容模型不收点开头的路径段，而 `node_modules/.bin`、`.package-lock.json` 正是点开头——以前 `npm install` 一定会合并失败。现在依赖树根本不进受保护内容，那个冲突不存在了。

实测（2026-11-14）：`npm install --save-dev vite` 在缓存里跑 98s，世界只多出 `package-lock.json` 与改过的 `package.json`（`merged=2`）；随后 `node node_modules/vite/bin/vite.js build` 84ms 出 `dist/`，`dist/` 两条进受保护内容，`node_modules` 一条没有。

进受保护内容的脚本要扫逃逸 API；**缓存里的不扫**（几万个文件、每次安装都变，也没有前像可比）。世界自己写了 `node_modules/` 下的同名文件，照样扫——那不是缓存，那是受保护内容。

拒的：`make`、`go generate`（起任意命令）、`node --test`（让 node 自己发现文件，指认不出要扫的那个）；`npx`、`pnpm`（下载并跑生命周期）；`mvn`、`gradle`（插件 + 网络）；`gofmt`（另一个程序，用 `go fmt`）。`npm run` 只在能查表展开成**一条** argv 时收：带 shell 语法、环境赋值、或展开后常驻（`dev`/`serve`/`watch`/`preview`）的拒。

## 缺口：真实工作里常用、这道面没有的

按「模型真的会敲」列的，不是按 bash 手册列的。**没有**＝解析期就拒（写 denial），不是静默失败。

| 面 | 缺什么 | 现在只能 |
|---|---|---|
| FS 读 | `awk`、`xargs`、`printf`、`head -f`、`stat`（世界没有 mode/owner/时间戳） | `find [DIR] -name`、`grep -rn`/`-v`（工作区就是递归的）、`cat a b`、`cat f \| sort/uniq/cut`、`sed -n p`、`glob` |
| FS 写 | `sed` 的正则地址与 `y`/`r`/`w`、`tee` 写在管道中间 | `mkdir -p`、`tee [-a] a b`（多目标）、`sed -i`（`s`/`d`/`c`/`a`/`i`，`-e` 或 `;` 多条）、`echo >>` |
| 变量与配置 | `export`、`$VAR` 展开、`source`、`which`/`command -v`、`env` | 无（`echo $HOME` 会原样打印 `$HOME`） |
| SQL | `sqlite3`、`psql`、`mysql` 这类**真 CLI** | 只有 `sql` 白名单动词，且要 `reassay-sql` 边车挂上 EventStore |
| 前端 | `tsc`、`next build`、`npm run dev`（常驻进程）、headless 浏览器/截图 | `vite build`（走 `node node_modules/vite/bin/vite.js`）、`node`、`npm`（含查表展开的 `npm run`）、`curl` 取 HTML、`start URL` 开浏览器 |
| 包管理 | `yarn`、`pnpm`、`npx`、`pip` 的远端索引开关 | `npm`（`ls`/`view`/`install`/`ci`/`add`/`publish`/`update`）、`uv`、`go get`、`cargo add` |
| git | `remote`、`config`、`worktree`、`submodule`、`gc`、`bisect`、交互式 `rebase -i` | 其余约 40 个子命令，见上面的表 |
| 环境 | `.venv`、`node_modules` 的**产物**不进受保护内容（这是设计），但 `export PATH=` 之类完全不可用 | `uv venv`（`.venv` 是派生面）、`npm install` |

「变量不展开」不是漏做，是刻意的：展开 `$VAR` 等于让脚本读宿主环境，那条路径没有记账出口。要传值就写进文件。

## docker

docker 有两种身分，别混：

1. **用户可以敲的命令**——和 git 同类，只能记账，写不进受保护内容。
2. **我们自己的隔离垫**——影子如果跑在容器里，进程逃逸这个洞就真的关上了。

### 常见命令与影响

| 命令 | 常见用法 | 写什么 | 网络 | 世界 |
|---|---|---|---|---|
| `build` | `docker build -t app .` | 镜像层进 daemon 存储；读取构建上下文 | 要（基础镜像） | 不写受保护内容；入站锁 digest |
| `run` | `docker run --rm -v $PWD:/w -w /w app cmd` | 容器内文件系统是临时的；**挂载点的写入落在宿主上** | 按需 | 只有挂载点的写入能回来 |
| `exec` | `docker exec -it c sh` | 同 `run`，交互 | 否 | 同上 |
| `cp` | `docker cp c:/a ./b` | 容器 → 宿主的一个路径 | 否 | **可合并**：一次普通外部写入 |
| `pull` / `push` | | 镜像 | 要 | 入站 / 出站，记账 |
| `ps` / `images` / `logs` / `inspect` | | 无 | 否 | 只读 |
| `compose up` | `docker compose up -d` | 一组容器 + 卷 | 要 | 同 `run` 的集合 |
| `volume` | | 卷在 daemon 存储里 | 否 | 世界外 |
| `system prune` | | 删镜像/卷/网络 | 否 | 不可逆，且在世界外 |

### 造还是用

**用。不造。** 三条理由：

1. 容器运行时是 namespace/cgroup/联合文件系统，自己造等于造一个 OS——这正是本仓明确不做的那类轮子。
2. 我们要的是它的**边界**，不是它的功能。
3. 它的边界正好补上 [`0043`](../adr/0043-reversibility-model-boundary.md) 里唯一关不掉的那个洞。

第 3 条是关键，值得说清楚：现在影子只是**观测**，进程照样能写影子外。如果影子跑在容器里、只挂载影子目录，那么容器对挂载点的所有写入都落在影子目录里，**差分照常可见**；容器内其他路径（`/tmp`、`/root`）看不见，但那些本来就不在模型里。于是「进程逃逸」从「无法关闭」变成「可关闭」——这是 docker 对本项目唯一真正重要的价值，比它本身的命令有用得多。

代价与反例：

- Windows 上的 docker 要走 WSL2 或 Hyper-V 后端，daemon 是特权面。挂 `docker.sock`、`--privileged`、`--pid=host`、`--network=host` 任何一个都把这层边界重新打穿。
- 容器里跑构建，得把工具链也装进镜像；镜像本身就是一份要锁定的入站依赖（digest）。
- 容器内的时钟、随机数、网络仍然不在模型里，仍然只记账。

所以：`docker` 命令按判据只能「事件 + 批准」；而**用 docker 承载影子**是另一件事，属于运行时选型，等影子这条路真要走通时再动。



