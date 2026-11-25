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
				Why:      "push sends commits to a remote: we cannot see what the remote receives or who pulls it, and we cannot take it back",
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
			Why:      "changes on a remote system are neither observable nor compensable",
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
		compensation = fmt.Sprintf("git -C %s checkout -- . (discards worktree changes; confirm first)", shownCwd)
	}
	why := ""
	if strings.TrimSpace(before.dirty) != "" {
		why = "the worktree was dirty before the run: git reset --hard would also wipe those uncommitted changes; stash or back them up before compensating"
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
		compensation = []string{"this run only deleted resources; the deleted bytes have no local backup, so they must be re-pulled, re-built, or restored from a backup"}
		why = "deletion is not compensable: the image/container bytes are no longer in the daemon"
	}
	identity := append(append([]string(nil), addedContainers...), addedImages...)
	identityText := strings.Join(identity, ",")
	if identityText == "" {
		identityText = "docker daemon resource change"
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
