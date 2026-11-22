package bash

// 世界之外的效果：git 的 .git/、docker daemon 里的镜像与容器、curl 打中的远端。
//
// 这一层只做**观察**，不做拦截：用户要跑的命令照跑，我们在跑前跑后各取一次
// 资源标识，变了就补一条 ext.effect。观察是尽力而为——二进制不在、daemon 没
// 起来、仓库还不存在，都只是「这次看不见」，绝不能让用户的命令失败：世界
// 字节的 diff 才是权威，效果记录只是欠条。
//
// 看不见的时候宁可不记，也不记一条猜的：resourceState.valid=false 表示这次
// 观察根本不成立，此时不能把「空」当成「全没了」去比。

import (
	"context"
	"fmt"
	osexec "os/exec"
	"path/filepath"
	"sort"
	"strings"

	"reassay/world"
)

// resourceState 是一次资源观察的结果。四个字段按资源类别取用，不用的留空。
type resourceState struct {
	// valid 表示这次观察成立。git 用 status 是否成功判断（仓库可能还没有
	// 提交，rev-parse 失败但状态仍可观察）；docker 用两条命令是否有一条成功。
	valid      bool
	head       string
	dirty      string
	images     string
	containers string
}

// effectKind 把程序名归到资源类：git / docker / net。第二项表示「要不要观察」。
//
// docker-compose、kubectl、helm、kind、k3s 都归 docker：它们不写世界，写的是
// daemon 或集群。观察点只有本机 daemon，所以只有它留下痕迹的那部分可见。
func effectKind(program string) (string, bool) {
	name := strings.ToLower(filepath.Base(program))
	name = strings.TrimSuffix(name, ".exe")
	switch name {
	case "git":
		return "git", true
	case "docker", "docker-compose", "kubectl", "helm", "kind", "k3s":
		return "docker", true
	case "curl":
		return "net", true
	}
	return "", false
}

// runObserve 跑一条只读观察命令。失败就返回 ok=false，错误本身不往上抛：
// 观察失败不是用户命令的失败。
func runObserve(ctx context.Context, dir, program string, args ...string) (string, bool) {
	cmd := osexec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		return "", false
	}
	return string(output), true
}

// observeResources 在 dir 里取一次资源标识。dir 是真实的宿主目录（世界根 +
// 视角），只用于观察，不会写进链。
func observeResources(ctx context.Context, resource, dir string) resourceState {
	switch resource {
	case "git":
		state := resourceState{}
		// git status 成功就说明「这里是个能观察的仓库」，即使还没有提交。
		if output, ok := runObserve(ctx, dir, "git", "-C", dir, "status", "--porcelain"); ok {
			state.valid = true
			state.dirty = output
		}
		if output, ok := runObserve(ctx, dir, "git", "-C", dir, "rev-parse", "HEAD"); ok {
			state.head = strings.TrimSpace(output)
		}
		return state
	case "docker":
		state := resourceState{}
		if output, ok := runObserve(ctx, dir, "docker", "images",
			"--format", "{{.ID}} {{.Repository}}:{{.Tag}}"); ok {
			state.valid = true
			state.images = output
		}
		if output, ok := runObserve(ctx, dir, "docker", "ps", "-a",
			"--format", "{{.ID}} {{.Names}}"); ok {
			state.valid = true
			state.containers = output
		}
		return state
	case "net":
		// 远端没有可观察的本地标识：curl 的效果永远是 tier 2，身份就是命令行。
		return resourceState{valid: true}
	}
	return resourceState{}
}

// effectFor 把「跑前/跑后的资源标识」翻成效果记录。没有变化就返回 nil。
//
// 它是纯函数：不跑命令、不碰世界，测试可以直接喂两个 resourceState。
func effectFor(program string, args []string, cwd string, before, after resourceState) []world.Effect {
	resource, ok := effectKind(program)
	if !ok {
		return nil
	}
	shown := cwd
	if shown == "" {
		shown = "."
	}
	var effects []world.Effect
	switch resource {
	case "git":
		if before.valid && after.valid && (before.head != after.head || before.dirty != after.dirty) {
			effects = append(effects, gitEffect(shown, before, after))
		}
		if hasWord(args, "push") {
			// push 是第二重效果：工作区与 HEAD 都可以没变，远端却已经收到了。
			effects = append(effects, world.Effect{
				Tier: 2, Resource: "git",
				Identity: strings.Join(args, " "),
				Why:      "push 把提交送到远端：远端收到什么、又被谁拉走，我们都看不见，也收不回",
			})
		}
	case "docker":
		if before.valid && after.valid && (before.images != after.images || before.containers != after.containers) {
			effects = append(effects, dockerEffect(before, after))
		}
	case "net":
		// curl 一律 tier 2：请求已经发出去，远端做了什么我们不知道。
		effects = append(effects, world.Effect{
			Tier: 2, Resource: "net",
			Identity: strings.Join(args, " "),
			Why:      "远端系统的改动我们既看不见也补不了",
		})
	}
	return effects
}

// gitEffect 描述一次仓库状态变化。补偿是「把 HEAD 掰回去」这个动作，不是字节。
func gitEffect(shownCwd string, before, after resourceState) world.Effect {
	compensation := ""
	switch {
	case before.head != "":
		compensation = fmt.Sprintf("git -C %s reset --hard %s", shownCwd, before.head)
	case after.head != "":
		// 第一个提交没有可 reset 的目标：删掉 HEAD 引用才是「回到没有提交」。
		compensation = fmt.Sprintf("git -C %s update-ref -d HEAD", shownCwd)
	default:
		// 只是索引/工作区脏了，没有提交可退：reset --hard 会连内容一起冲掉，
		// 所以这里只给出「看清再动」的提示，不假装一条命令能补。
		compensation = fmt.Sprintf("git -C %s checkout -- .（会丢掉工作区改动，先确认）", shownCwd)
	}
	why := ""
	if strings.TrimSpace(before.dirty) != "" {
		why = "跑之前工作区是脏的：git reset --hard 会连那些未提交的改动一起冲掉，补偿前先自己 stash 或备份"
	}
	identity := after.head
	if identity == "" {
		identity = before.head
	}
	if identity == "" {
		identity = "index/worktree"
	}
	return world.Effect{
		Tier: 1, Resource: "git", Identity: identity,
		Before: before.head, After: after.head,
		Compensation: compensation, Why: why,
	}
}

// dockerEffect 描述 daemon 里的资源变化。补偿只列「新增的那部分怎么删」：
// 删除是补不回来的，被删掉的镜像/容器只能重新 pull/build。
func dockerEffect(before, after resourceState) world.Effect {
	addedImages := addedIDs(before.images, after.images)
	addedContainers := addedIDs(before.containers, after.containers)

	var compensation []string
	for _, id := range addedContainers {
		compensation = append(compensation, "docker rm -f "+id)
	}
	for _, id := range addedImages {
		compensation = append(compensation, "docker image rm "+id)
	}
	why := ""
	if len(compensation) == 0 {
		compensation = []string{"这次只删除了资源；删掉的东西本地没有备份，只能重新 pull/build 或从备份恢复"}
		why = "删除不可补：镜像/容器的字节已经不在 daemon 里了"
	}
	identity := append(append([]string(nil), addedContainers...), addedImages...)
	identityText := strings.Join(identity, ",")
	if identityText == "" {
		identityText = "docker daemon 资源变化"
	}
	return world.Effect{
		Tier: 1, Resource: "docker", Identity: identityText,
		Before: summarizeDocker(before), After: summarizeDocker(after),
		Compensation: strings.Join(compensation, " && "), Why: why,
	}
}

// addedIDs 取「后像里有、前像里没有」的第一列（ID）。ID 是 daemon 分配的，
// 稳定且短，比名字更适合当补偿命令的参数。
func addedIDs(before, after string) []string {
	seen := make(map[string]bool)
	for _, line := range strings.Split(before, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 {
			seen[fields[0]] = true
		}
	}
	var added []string
	for _, line := range strings.Split(after, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || seen[fields[0]] {
			continue
		}
		added = append(added, fields[0])
	}
	sort.Strings(added)
	return added
}

// summarizeDocker 把一次观察压成「几个镜像、几个容器」；只进 Note，给人看。
func summarizeDocker(state resourceState) string {
	return fmt.Sprintf("images=%d containers=%d",
		countLines(state.images), countLines(state.containers))
}

func countLines(text string) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

// hasWord 判断 argv 里有没有这个独立的词。`git push` 认，分支名叫
// `push-notifications` 不认。
func hasWord(args []string, word string) bool {
	for _, arg := range args {
		if arg == word {
			return true
		}
	}
	return false
}
