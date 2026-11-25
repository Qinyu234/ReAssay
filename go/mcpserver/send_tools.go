package mcpserver

import (
	"encoding/json"
	"strings"

	"reassay/modelserver"
)

func boundPrefix(bound *boundConfiguration) string {
	if bound == nil {
		return ""
	}
	parts := make([]string, 0, len(bound.Instructions)+1)
	if strings.TrimSpace(bound.Prompt) != "" {
		parts = append(parts, strings.TrimSpace(bound.Prompt))
	}
	for _, instruction := range bound.Instructions {
		if strings.TrimSpace(instruction) != "" {
			parts = append(parts, strings.TrimSpace(instruction))
		}
	}
	return strings.Join(parts, "\n\n")
}

func (s *Server) execTools(bound *boundConfiguration, capability *capabilityOps, depth int) []modelserver.Tool {
	tools := s.executor.Tools()
	out := make([]modelserver.Tool, 0, len(tools)+1)
	for _, tool := range tools {
		if bound != nil && bound.RestrictTools && !bound.ToolIDs[tool.Name] {
			continue
		}
		out = append(out, modelserver.Tool{
			Name: tool.Name, Description: tool.Description, Parameters: tool.Parameters,
		})
	}
	delegate := capability != nil && capability.Delegate() && depth < defaultMaxDepth
	allowed := bound == nil || !bound.RestrictTools || bound.ToolIDs["subagent"]
	if delegate && allowed {
		out = append(out, modelserver.Tool{
			Name:        "subagent",
			Description: "Spawn a child session for an independent task; a subagent cannot widen permissions, at most 4.",
			Parameters: json.RawMessage(`{"type":"object","properties":{` +
				`"prompt":{"type":"string","description":"task to hand to the subagent"},` +
				`"persona":{"type":"string","description":"optional persona id"},` +
				`"max_steps":{"type":"integer","description":"maximum number of steps for the subagent"}},"required":["prompt"]}`),
		})
	}
	return out
}
