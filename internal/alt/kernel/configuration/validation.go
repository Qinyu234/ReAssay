package configuration

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"net"
	"net/url"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	maxNameRunes   = 120
	maxPromptBytes = 64 << 10
	maxSourceBytes = 256 << 10
	maxExtensions  = 64
	maxToolRounds  = 16
)

func ValidateRevisionInput(input RevisionInput) (RevisionInput, error) {
	if utf8.RuneCountInString(input.Persona) > 4096 || len(input.SystemPrompt) > maxPromptBytes {
		return RevisionInput{}, ErrInvalidInput
	}
	if len(input.Skills) > 64 {
		return RevisionInput{}, ErrInvalidInput
	}
	skills := make([]string, 0, len(input.Skills))
	seenSkills := make(map[string]struct{})
	for _, skill := range input.Skills {
		if !validSkill(skill) {
			return RevisionInput{}, ErrInvalidInput
		}
		if _, exists := seenSkills[skill]; exists {
			continue
		}
		seenSkills[skill] = struct{}{}
		skills = append(skills, skill)
	}
	provider, err := validateProvider(input.Provider)
	if err != nil {
		return RevisionInput{}, err
	}
	tools, err := validateTools(input.Tools)
	if err != nil {
		return RevisionInput{}, err
	}
	workflow, err := ValidateWorkflow(input.Workflow)
	if err != nil {
		return RevisionInput{}, err
	}
	extensions, err := validateExtensions(input.Extensions)
	if err != nil {
		return RevisionInput{}, err
	}
	return RevisionInput{Persona: input.Persona, Skills: skills, SystemPrompt: input.SystemPrompt, Provider: provider, Tools: tools, Workflow: workflow, Extensions: extensions}, nil
}

func ValidateWorkflow(workflow WorkflowSpec) (WorkflowSpec, error) {
	if workflow.Language == "" && workflow.Source == "" && len(workflow.Nodes) == 0 {
		return WorkflowSpec{}, nil
	}
	if workflow.Language != "declarative" && workflow.Language != "bash.registered" && workflow.Language != "ts.async" && workflow.Language != "py.async" {
		return WorkflowSpec{}, ErrInvalidInput
	}
	if len(workflow.Source) > maxSourceBytes || len(workflow.Nodes) > 256 {
		return WorkflowSpec{}, ErrInvalidInput
	}
	digest := sha256.Sum256([]byte(workflow.Source))
	workflow.SourceHash = hex.EncodeToString(digest[:])
	if workflow.SourceHash != "" && containsHostCall(workflow.Source) {
		return WorkflowSpec{}, ErrInvalidInput
	}
	nodes := make(map[string]WorkflowNode, len(workflow.Nodes))
	for _, node := range workflow.Nodes {
		if !validNodeID(node.ID) || len(node.Label) > 200 || !validPrimitive(node.Kind, node.Primitive) {
			return WorkflowSpec{}, ErrInvalidInput
		}
		if _, exists := nodes[node.ID]; exists {
			return WorkflowSpec{}, ErrInvalidInput
		}
		if len(node.DependsOn) > len(workflow.Nodes) {
			return WorkflowSpec{}, ErrInvalidInput
		}
		dependencies := append([]string(nil), node.DependsOn...)
		sort.Strings(dependencies)
		unique := dependencies[:0]
		for _, dependency := range dependencies {
			if dependency == node.ID {
				return WorkflowSpec{}, ErrInvalidInput
			}
			if len(unique) == 0 || unique[len(unique)-1] != dependency {
				unique = append(unique, dependency)
			}
		}
		node.DependsOn = unique
		nodes[node.ID] = node
	}
	for _, node := range workflow.Nodes {
		for _, dependency := range node.DependsOn {
			if _, exists := nodes[dependency]; !exists {
				return WorkflowSpec{}, ErrInvalidInput
			}
		}
	}
	if hasCycle(workflow.Nodes, nodes) {
		return WorkflowSpec{}, ErrInvalidInput
	}
	workflow.Nodes = append([]WorkflowNode(nil), workflow.Nodes...)
	return workflow, nil
}

func validateProvider(provider ProviderSettings) (ProviderSettings, error) {
	switch provider.Provider {
	case "mock":
		if provider.SecretRef.Name != "" || provider.APIKeyEnv != "" {
			return ProviderSettings{}, ErrInvalidInput
		}
	case "openai", "anthropic", "custom":
		if strings.TrimSpace(provider.Model) == "" {
			return ProviderSettings{}, ErrInvalidInput
		}
		if provider.BaseURL == "" || !validBaseURL(provider.BaseURL) {
			return ProviderSettings{}, ErrInvalidInput
		}
		if provider.APIKeyEnv == "" && provider.SecretRef.Name == "" {
			return ProviderSettings{}, ErrInvalidInput
		}
		if provider.APIKeyEnv != "" && provider.SecretRef.Name != "" {
			return ProviderSettings{}, ErrInvalidInput
		}
	default:
		return ProviderSettings{}, ErrInvalidInput
	}
	if provider.BaseURL != "" && !validBaseURL(provider.BaseURL) {
		return ProviderSettings{}, ErrInvalidInput
	}
	if provider.APIKeyEnv != "" && !validEnvName(provider.APIKeyEnv) {
		return ProviderSettings{}, ErrInvalidInput
	}
	if provider.SecretRef.Name != "" || provider.SecretRef.Key != "" {
		if err := provider.SecretRef.Validate(); err != nil {
			return ProviderSettings{}, ErrInvalidInput
		}
	}
	output := provider
	if provider.Temperature != nil {
		value := *provider.Temperature
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 2 {
			return ProviderSettings{}, ErrInvalidInput
		}
		output.Temperature = &value
	}
	if provider.MaxTokens != nil {
		value := *provider.MaxTokens
		if value < 1 || value > 1000000 {
			return ProviderSettings{}, ErrInvalidInput
		}
		output.MaxTokens = &value
	}
	return output, nil
}

func validateTools(tools ToolPolicy) (ToolPolicy, error) {
	if tools.MaxToolRounds < 0 || tools.MaxToolRounds > maxToolRounds || tools.AllowWorkspaceTools && tools.MaxToolRounds == 0 {
		return ToolPolicy{}, ErrInvalidInput
	}
	if len(tools.RegisteredAtoms) > 32 || len(tools.RegisteredGrammars) > 8 {
		return ToolPolicy{}, ErrInvalidInput
	}
	for _, atom := range tools.RegisteredAtoms {
		if !registeredAtom(atom) {
			return ToolPolicy{}, ErrInvalidInput
		}
	}
	for _, grammar := range tools.RegisteredGrammars {
		if grammar != "bash.registered" && grammar != "ts.async" && grammar != "py.async" && grammar != "browser.subset" {
			return ToolPolicy{}, ErrInvalidInput
		}
	}
	tools.RegisteredAtoms = uniqueStrings(tools.RegisteredAtoms)
	tools.RegisteredGrammars = uniqueStrings(tools.RegisteredGrammars)
	return tools, nil
}

func validateExtensions(extensions map[string]string) (map[string]string, error) {
	if len(extensions) > maxExtensions {
		return nil, ErrInvalidInput
	}
	if len(extensions) == 0 {
		return nil, nil
	}
	output := make(map[string]string, len(extensions))
	for key, value := range extensions {
		if len(key) == 0 || len(key) > 64 || len(value) > 4096 || credentialKey(key) || credentialValue(value) {
			return nil, ErrInvalidInput
		}
		output[key] = value
	}
	return output, nil
}

func validBaseURL(raw string) bool {
	if strings.TrimSpace(raw) != raw || strings.ContainsAny(raw, "?#") {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return false
	}
	if strings.EqualFold(parsed.Scheme, "https") {
		return true
	}
	if !strings.EqualFold(parsed.Scheme, "http") {
		return false
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if host == "localhost" {
		return true
	}
	if index := strings.LastIndex(host, "%"); index >= 0 {
		host = host[:index]
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func validEnvName(value string) bool {
	if len(value) == 0 || len(value) > 128 || value[0] < 'A' || value[0] > 'Z' {
		return false
	}
	for index := 1; index < len(value); index++ {
		character := value[index]
		if !(character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' || character == '_') {
			return false
		}
	}
	return true
}

func validSkill(value string) bool {
	return len(value) > 0 && len(value) <= 128 && strings.TrimSpace(value) == value && !strings.ContainsAny(value, "/\\\x00\r\n")
}

func validNodeID(value string) bool {
	if len(value) == 0 || len(value) > 128 || !strings.HasPrefix(value, "step_") {
		return false
	}
	for _, character := range value {
		if !(character >= 'a' && character <= 'z' || character >= '0' && character <= '9' || character == '_' || character == '-') {
			return false
		}
	}
	return true
}

func validPrimitive(kind, primitive string) bool {
	switch kind {
	case "await_tape_send":
		return primitive == "tape.send"
	case "await_tape_read":
		return primitive == "tape.read"
	case "await_fs_exec":
		return primitive == "filesystem.execute"
	case "await_fs_read":
		return primitive == "filesystem.read"
	case "parallel_all":
		return primitive == "workflow.parallel_all"
	case "branch":
		return primitive == "workflow.branch"
	default:
		return false
	}
}

func registeredAtom(atom string) bool {
	switch atom {
	case "splice", "unlink_quarantine", "mkdir", "rename", "list_dir", "read_file", "stat":
		return true
	default:
		return false
	}
}

func hasCycle(nodes []WorkflowNode, lookup map[string]WorkflowNode) bool {
	visiting := make(map[string]bool, len(nodes))
	visited := make(map[string]bool, len(nodes))
	var visit func(string) bool
	visit = func(nodeID string) bool {
		if visiting[nodeID] {
			return true
		}
		if visited[nodeID] {
			return false
		}
		visiting[nodeID] = true
		for _, dependency := range lookup[nodeID].DependsOn {
			if visit(dependency) {
				return true
			}
		}
		visiting[nodeID] = false
		visited[nodeID] = true
		return false
	}
	for _, node := range nodes {
		if visit(node.ID) {
			return true
		}
	}
	return false
}

func containsHostCall(source string) bool {
	lower := strings.ToLower(source)
	blocked := []string{"os/exec", "subprocess", "child_process", "os.system", "syscall.exec", "eval(", "new function", "fetch(", "requests.", "httpx.", "curl ", "wget ", "net/http", "socket.", "urllib", "http.client", "process.binding", "require(\"http", "require('http"}
	for _, token := range blocked {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

func credentialKey(key string) bool {
	lower := strings.ToLower(key)
	for _, token := range []string{"key", "secret", "token", "password", "passwd", "credential"} {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

func credentialValue(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	for _, prefix := range []string{"sk-", "pk-", "ghp_", "gho_", "github_pat_", "xoxb-", "xoxp-"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func uniqueStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	values = append([]string(nil), values...)
	sort.Strings(values)
	output := values[:0]
	for _, value := range values {
		if len(output) == 0 || output[len(output)-1] != value {
			output = append(output, value)
		}
	}
	return output
}

func invalidProjection() error {
	return errors.New("configuration: invalid journal projection")
}
