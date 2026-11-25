package executor

import (
	"reassay/agent"
	"reassay/perm"
	"reassay/world"
)

func (e *Executor) World() *world.World { return e.world }

func (e *Executor) Chain() *world.Chain { return e.chain }

func (e *Executor) Capability(sessionID string) (perm.Capability, error) {
	if e.capability != nil {
		return *e.capability, nil
	}
	return localCapability(sessionID)
}

func (e *Executor) Tools() []Tool {
	tools := agent.Tools()
	out := make([]Tool, 0, len(tools))
	for _, tool := range tools {
		out = append(out, Tool{
			Name: tool.Name, Description: tool.Description, Parameters: tool.Parameters,
		})
	}
	return out
}
