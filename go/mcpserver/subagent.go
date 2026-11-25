package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"

	"reassay/modelserver"
	"reassay/store"
)

type subagentTree struct {
	remaining int
}

type subagentArgs struct {
	Prompt   string `json:"prompt"`
	Persona  string `json:"persona"`
	MaxSteps int    `json:"max_steps"`
}

type subagentOutcome struct {
	Text      string
	Exit      int
	Spawn     *store.Event
	Result    *store.Event
	Usage     sendUsage
	ModelMs   int
	ModelTTFT int
	Reads     int
	Children  []string
}

func parseSubagent(call modelserver.ToolCall) (subagentArgs, string) {
	var args subagentArgs
	if strings.TrimSpace(call.Arguments) != "" {
		if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
			return args, "subagent arguments are not valid JSON: " + err.Error()
		}
	}
	args.Prompt = strings.TrimSpace(args.Prompt)
	if args.Prompt == "" {
		return args, "subagent prompt is missing"
	}
	return args, ""
}

func validateSubagent(parent *store.Session, capability *capabilityOps, tree *subagentTree) string {
	if tree.remaining <= 0 {
		return fmt.Sprintf("this send may spawn at most %d subagents", maxChildren)
	}
	if capability == nil || !capability.Delegate() {
		return "current capability cannot delegate agents"
	}
	if parent.Header.Depth >= defaultMaxDepth {
		return fmt.Sprintf("subagent depth %d reaches the limit %d", parent.Header.Depth, defaultMaxDepth)
	}
	return ""
}

func subagentSteps(parentSteps, requested int) int {
	steps := parentSteps
	if steps > maxChildSteps {
		steps = maxChildSteps
	}
	if requested > 0 && requested < steps {
		steps = requested
	}
	if steps < 1 {
		steps = 1
	}
	return steps
}
