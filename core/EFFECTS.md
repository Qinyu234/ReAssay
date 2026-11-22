# 世界之外的效果

世界 = 世界根下的普通文件；点前缀（`.git/`、`.reassay/`）不在世界里。链记的是
字节的正逆对，所以下面这些东西一直没有账：

- `git commit`：工作区文件看得见，仓库状态在 `.git/` 里，看不见。
- `docker build` / `run` / `compose up`：镜像、容器、卷、网络都在 daemon 里。
- `curl` / `push`：效果在远端，本地一个字节都没变。

以前它们要么被白名单拒掉，要么跑了、改了，却一条记录都没有。现在分三档记，
每一档都说清「能补到什么程度」，不假装字节可逆。

## 三档

| 档 | 是什么 | 怎么记 | 撤销时 |
|---|---|---|---|
| 0 | 世界里的字节（`echo > f`、编译器产物） | 快照 diff → `fs.*` 正逆对 | 按字节还原，见 SEMANTICS 4.7 |
| 1 | 本机有状态资源：git 仓库、镜像、容器 | `ext.effect`，`tier=1`，带补偿命令 | **拒绝执行**，打印补偿命令 |
| 2 | 真不可逆：push、远端写 | `ext.effect`，`tier=2`，补偿为空 | **拒绝执行**，打印为什么补不了 |

`tier` 只有 1 和 2。0 档不需要 `ext.effect`：它就是链本来记的东西。

## 每类记什么

### git

跑前跑后各取一次 `git -C <cwd> rev-parse HEAD` 与 `git status --porcelain`。
HEAD 或脏集变了就是一条 `tier=1`：

```
Identity:    新 HEAD
Before/After: 旧 HEAD / 新 HEAD
Compensation: git -C <cwd> reset --hard <旧 HEAD>
```

- 第一个提交没有旧 HEAD 可 reset，补偿写成 `git -C <cwd> update-ref -d HEAD`。
- 跑之前工作区是脏的：`Why` 里必须写明 `reset --hard` 会连未提交的改动一起
  冲掉——补偿是动作，先自己 stash 或备份。
- 命令里有 `push` 这个词，再记一条 `tier=2`：HEAD 可以没变，远端已经收到了。

### docker / compose

观察点只有 daemon：`docker images --format '{{.ID}} {{.Repository}}:{{.Tag}}'` 与
`docker ps -a --format '{{.ID}} {{.Names}}'`。新增的容器/镜像 → 一条 `tier=1`：

```
Compensation: docker rm -f <id> && docker image rm <id>
```

只删不增也记一条，但补偿只能写「删掉的本地没有备份，要重新 pull/build」——
删除是补不回来的。二进制不在或 daemon 没起来 → 这次不记，且**不许**让用户的
命令失败。

### k8s（kubectl / helm / kind / k3s）

归到同一个 daemon 观察点。只有它们顺手在本地 daemon 里留下的镜像/容器会被
记下；集群内部的状态（Deployment、Service、release、节点）看不见，不记。

### 网络（curl）

一律 `tier=2`，不看本地变化。`Identity` 是命令行原文，`Compensation` 空，
`Why` 写「远端系统的改动我们既看不见也补不了」。请求失败也记：我们不知道远端
到底发生了什么。

## 规则

- 效果记录排在 diff 之后，同一次原子执行、同一个 `group`。
- 观察失败绝不让命令失败：diff 是权威，效果记录只是欠条；看不见就不记，
  不拿空值当「全没了」。
- `ext.effect` 的正元 `Apply` 是**空操作**——全仓库唯一一个。效果已经在门外
  发生了，重放就是做第二遍。
- 逆元不执行补偿：返回 `ErrIrreversible`，撤销停住。补偿是动作，可能要凭据、
  可能丢数据（`reset --hard`），不该由「撤销」偷偷跑。
- 一次撤销先撤了能撤的字节、再撞上效果时，已撤的步骤会回滚：世界与链必须
  一起走，留下的半截撤销会让下一次 undo 重做同一步。

## 诚实的边界

- **看不见 daemon 内部**：卷、网络、构建缓存的细节只以镜像/容器 id 记。
- **采样会漏**：跑得比两次 `docker ps` 还快的容器没有痕迹。
- **门外跑的 git 看不见**：IDE、另一个终端、host 侧直接跑的命令不会经过这里。
- **远端不可知**：curl 打到哪、返回什么、远端改了什么，本地一概不知。
- **集群不可知**：kubectl/helm 的集群改动基本不可见，只记本地 daemon 的痕迹。
- **只记标识，不记内容**：Compensation 是「怎么补」的描述，不是可逆的字节。
- **从不自动执行补偿**：我们只把命令原话交出来，跑不跑由人决定。
