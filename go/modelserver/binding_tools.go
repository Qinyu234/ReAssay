package modelserver

import (
	"sort"
	"strings"

	"reassay/configuration"
)

func selectTools(tools []Tool, revision configuration.Revision) []Tool {
	if hasPersonaBinding(revision) {
		return tools
	}
	return filterTools(tools, revision)
}

func filterTools(tools []Tool, revision configuration.Revision) []Tool {
	selected := make([]Tool, 0, len(tools))
	for _, tool := range tools {
		if hasToolComponent(revision, tool.Name) {
			selected = append(selected, tool)
		}
	}
	return selected
}

func unavailableTools(tools []Tool, revision configuration.Revision) []string {
	if hasPersonaBinding(revision) {
		return []string{}
	}
	return missingTools(tools, revision)
}

func missingTools(tools []Tool, revision configuration.Revision) []string {
	requested := map[string]bool{}
	for _, tool := range tools {
		requested[tool.Name] = true
	}
	seen := map[string]bool{}
	unavailable := make([]string, 0, len(revision.Components))
	for _, component := range revision.Components {
		if componentPending(component, requested, seen) {
			seen[component.ID] = true
			unavailable = append(unavailable, component.ID)
		}
	}
	sort.Strings(unavailable)
	return unavailable
}

func componentPending(component configuration.Component, requested, seen map[string]bool) bool {
	if component.Kind != "tool" {
		return false
	}
	if requested[component.ID] {
		return false
	}
	return !seen[component.ID]
}

func hasPersonaBinding(revision configuration.Revision) bool {
	if strings.TrimSpace(revision.Persona) != "" {
		return true
	}
	for _, component := range revision.Components {
		if personaComponent(component.Kind) {
			return true
		}
	}
	return false
}

func personaComponent(kind string) bool { return kind == "persona" || kind == "skill" }

func hasToolComponent(revision configuration.Revision, id string) bool {
	for _, component := range revision.Components {
		if component.Kind == "tool" && component.ID == id {
			return true
		}
	}
	return false
}
