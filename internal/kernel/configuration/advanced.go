package configuration

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

var (
	ErrWorkflow   = errors.New("configuration: invalid workflow")
	ErrSecretRef  = errors.New("configuration: invalid secret reference")
	ErrHostCall   = errors.New("configuration: unmediated host call")
	ErrPersonaRef = errors.New("configuration: invalid persona or skill reference")
)

type SkillRef struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
}

type PersonaRef struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
}

type Skill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Instructions string  `json:"instructions"`
	Tools       []string `json:"tools,omitempty"`
	Revision    int      `json:"revision"`
}

type Persona struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Prompt      string     `json:"prompt"`
	Skills      []SkillRef `json:"skills,omitempty"`
	Revision    int        `json:"revision"`
}

type SecretRef struct {
	Name  string `json:"name"`
	Host  string `json:"host,omitempty"`
	Env   string `json:"env,omitempty"`
	Scope string `json:"scope,omitempty"`
}

type WorkflowNode struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"`
	Action    string   `json:"action,omitempty"`
	DependsOn []string `json:"depends_on,omitempty"`
	Mediated  bool     `json:"mediated,omitempty"`
}

type Workflow struct {
	Nodes []WorkflowNode `json:"nodes"`
}

func validRefID(value string) bool {
	if value == "" || utf8.RuneCountInString(value) > 64 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return value[0] >= 'a' && value[0] <= 'z'
}

func ValidateSkill(skill Skill) error {
	if !validRefID(skill.ID) || strings.TrimSpace(skill.Name) == "" || strings.TrimSpace(skill.Instructions) == "" {
		return fmt.Errorf("%w: skill requires a valid id, name and instructions", ErrPersonaRef)
	}
	if skill.Revision < 1 {
		return fmt.Errorf("%w: skill revision must be at least one", ErrPersonaRef)
	}
	return nil
}

func ValidatePersona(persona Persona) error {
	if !validRefID(persona.ID) || strings.TrimSpace(persona.Name) == "" || strings.TrimSpace(persona.Prompt) == "" {
		return fmt.Errorf("%w: persona requires a valid id, name and prompt", ErrPersonaRef)
	}
	if persona.Revision < 1 {
		return fmt.Errorf("%w: persona revision must be at least one", ErrPersonaRef)
	}
	seen := make(map[string]struct{}, len(persona.Skills))
	for _, ref := range persona.Skills {
		if !validRefID(ref.ID) || ref.Revision < 1 {
			return fmt.Errorf("%w: skill reference must have an id and revision", ErrPersonaRef)
		}
		if _, duplicate := seen[ref.ID]; duplicate {
			return fmt.Errorf("%w: duplicate skill reference %q", ErrPersonaRef, ref.ID)
		}
		seen[ref.ID] = struct{}{}
	}
	return nil
}

func ValidateSecretRef(ref SecretRef) error {
	if strings.TrimSpace(ref.Name) == "" || !validEnvName(ref.Name) {
		return fmt.Errorf("%w: name must be an environment variable name", ErrSecretRef)
	}
	if ref.Host != "" && !validHostRef(ref.Host) {
		return fmt.Errorf("%w: host is not a valid origin", ErrSecretRef)
	}
	return nil
}

func validHostRef(host string) bool {
	if host == "" || len(host) > 253 || strings.TrimSpace(host) != host {
		return false
	}
	for _, c := range host {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '*') {
			return false
		}
	}
	return true
}

func ValidateWorkflow(workflow Workflow) error {
	if len(workflow.Nodes) == 0 {
		return fmt.Errorf("%w: workflow requires at least one node", ErrWorkflow)
	}
	ids := make(map[string]int, len(workflow.Nodes))
	for _, node := range workflow.Nodes {
		if node.ID == "" {
			return fmt.Errorf("%w: node id is required", ErrWorkflow)
		}
		if _, duplicate := ids[node.ID]; duplicate {
			return fmt.Errorf("%w: duplicate node id %q", ErrWorkflow, node.ID)
		}
		ids[node.ID] = 0
	}
	for _, node := range workflow.Nodes {
		kind := strings.ToLower(strings.TrimSpace(node.Kind))
		if kind == "" {
			return fmt.Errorf("%w: node %q has no kind", ErrWorkflow, node.ID)
		}
		if (kind == "host_call" || kind == "shell" || kind == "exec") && !node.Mediated {
			return fmt.Errorf("%w: node %q requires a trusted mediator", ErrHostCall, node.ID)
		}
		ids[node.ID] = len(node.DependsOn)
		for _, dependency := range node.DependsOn {
			if dependency == node.ID {
				return fmt.Errorf("%w: node %q depends on itself", ErrWorkflow, node.ID)
			}
			if _, ok := ids[dependency]; !ok {
				return fmt.Errorf("%w: node %q has an unknown dependency %q", ErrWorkflow, node.ID, dependency)
			}
		}
	}
	queue := make([]string, 0, len(ids))
	for id, degree := range ids {
		if degree == 0 {
			queue = append(queue, id)
		}
	}
	visited := 0
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		visited++
		for _, node := range workflow.Nodes {
			for _, dependency := range node.DependsOn {
				if dependency == current {
					ids[node.ID]--
					if ids[node.ID] == 0 {
						queue = append(queue, node.ID)
					}
				}
			}
		}
	}
	if visited != len(workflow.Nodes) {
		return fmt.Errorf("%w: workflow contains a cycle", ErrWorkflow)
	}
	return nil
}

func validateAdditive(in RevisionInput) error {
	if in.Persona != nil {
		if !validRefID(in.Persona.ID) || in.Persona.Revision < 1 {
			return fmt.Errorf("%w: persona reference requires an id and revision", ErrPersonaRef)
		}
	}
	seen := make(map[string]struct{}, len(in.Skills))
	for _, ref := range in.Skills {
		if !validRefID(ref.ID) || ref.Revision < 1 {
			return fmt.Errorf("%w: skill reference requires an id and revision", ErrPersonaRef)
		}
		if _, duplicate := seen[ref.ID]; duplicate {
			return fmt.Errorf("%w: duplicate skill reference %q", ErrPersonaRef, ref.ID)
		}
		seen[ref.ID] = struct{}{}
	}
	for _, ref := range in.Secrets {
		if err := ValidateSecretRef(ref); err != nil {
			return err
		}
	}
	if in.Workflow != nil {
		if err := ValidateWorkflow(*in.Workflow); err != nil {
			return err
		}
	}
	return nil
}
