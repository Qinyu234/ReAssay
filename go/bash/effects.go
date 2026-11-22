package bash

import (
	"context"
	"fmt"
	osexec "os/exec"
	"path/filepath"
	"sort"
	"strings"

	"reassay/world"
)

type resourceState struct {
	valid      bool
	head       string
	dirty      string
	images     string
	containers string
}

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

func runObserve(ctx context.Context, dir, program string, args ...string) (string, bool) {
	cmd := osexec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		return "", false
	}
	return string(output), true
}

func observeResources(ctx context.Context, resource, dir string) resourceState {
	switch resource {
	case "git":
		state := resourceState{}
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
		return resourceState{valid: true}
	}
	return resourceState{}
}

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
		effects = append(effects, world.Effect{
			Tier: 2, Resource: "net",
			Identity: strings.Join(args, " "),
			Why:      "远端系统的改动我们既看不见也补不了",
		})
	}
	return effects
}

func gitEffect(shownCwd string, before, after resourceState) world.Effect {
	compensation := ""
	switch {
	case before.head != "":
		compensation = fmt.Sprintf("git -C %s reset --hard %s", shownCwd, before.head)
	case after.head != "":
		compensation = fmt.Sprintf("git -C %s update-ref -d HEAD", shownCwd)
	default:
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

func hasWord(args []string, word string) bool {
	for _, arg := range args {
		if arg == word {
			return true
		}
	}
	return false
}
