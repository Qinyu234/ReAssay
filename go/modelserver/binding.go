package modelserver

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"reassay/configuration"
)

type ConfigurationRef struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Digest   string `json:"digest,omitempty"`
}

type ConfigurationBinding struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Digest   string `json:"digest"`
}

type bindingError struct {
	status  int
	message string
}

func (e *bindingError) Error() string { return e.message }

func (s *Server) resolveConfiguration(ref *ConfigurationRef) (configuration.Revision, *ConfigurationBinding, error) {
	if ref == nil {
		return configuration.Revision{}, nil, &bindingError{status: http.StatusBadRequest, message: "缺 configuration"}
	}
	if strings.TrimSpace(ref.ID) == "" {
		return configuration.Revision{}, nil, &bindingError{status: http.StatusBadRequest, message: "configuration.id 不能为空"}
	}
	if s.configurations == nil {
		return configuration.Revision{}, nil, &bindingError{status: http.StatusInternalServerError, message: "配置库没有打开"}
	}
	if err := s.configurations.Reload(); err != nil {
		return configuration.Revision{}, nil, &bindingError{
			status:  http.StatusInternalServerError,
			message: fmt.Sprintf("重新加载配置库失败：%v", err),
		}
	}
	var revision configuration.Revision
	var err error
	if ref.Revision > 0 {
		revision, err = s.configurations.Revision(ref.ID, ref.Revision)
	} else {
		_, revision, err = s.configurations.Get(ref.ID)
	}
	if err != nil {
		if errors.Is(err, configuration.ErrNotFound) {
			return configuration.Revision{}, nil, &bindingError{
				status:  http.StatusNotFound,
				message: fmt.Sprintf("找不到 configuration %s（revision %d）", ref.ID, ref.Revision),
			}
		}
		return configuration.Revision{}, nil, &bindingError{
			status:  http.StatusInternalServerError,
			message: fmt.Sprintf("读 configuration %s 失败：%v", ref.ID, err),
		}
	}
	digest, err := configuration.Digest(revision)
	if err != nil {
		return configuration.Revision{}, nil, &bindingError{
			status:  http.StatusInternalServerError,
			message: fmt.Sprintf("算 configuration %s 的摘要失败：%v", ref.ID, err),
		}
	}
	if ref.Digest != "" && ref.Digest != digest {
		return configuration.Revision{}, nil, &bindingError{
			status:  http.StatusConflict,
			message: fmt.Sprintf("configuration 摘要不符：请求给 %s，实际是 %s；修订内容已经变了，请重新读取后再发", ref.Digest, digest),
		}
	}
	return revision, &ConfigurationBinding{ID: ref.ID, Revision: revision.Revision, Digest: digest}, nil
}

func (s *Server) bindChat(req *ChatRequest) error {
	if req.Configuration == nil {
		return nil
	}
	revision, binding, err := s.resolveConfiguration(req.Configuration)
	if err != nil {
		return err
	}
	if req.Provider != "" && revision.Provider != "" && req.Provider != revision.Provider {
		return &bindingError{
			status:  http.StatusConflict,
			message: fmt.Sprintf("provider 与 configuration 冲突：请求给 %q，configuration 绑定 %q", req.Provider, revision.Provider),
		}
	}
	if req.Model != "" && revision.Model != "" && req.Model != revision.Model {
		return &bindingError{
			status:  http.StatusConflict,
			message: fmt.Sprintf("model 与 configuration 冲突：请求给 %q，configuration 绑定 %q", req.Model, revision.Model),
		}
	}
	if req.Provider == "" {
		req.Provider = revision.Provider
	}
	if req.Model == "" {
		req.Model = revision.Model
	}
	if req.MaxTokens == 0 && revision.Params.MaxOutput > 0 {
		req.MaxTokens = int(revision.Params.MaxOutput)
	}
	if req.Temperature == nil && revision.Params.Temperature > 0 {
		temperature := revision.Params.Temperature
		req.Temperature = &temperature
	}
	req.Tools = selectTools(req.Tools, revision)
	req.binding = binding
	return nil
}

func selectTools(tools []Tool, revision configuration.Revision) []Tool {
	if hasPersonaBinding(revision) {
		return tools
	}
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
	requested := make(map[string]bool, len(tools))
	for _, tool := range tools {
		requested[tool.Name] = true
	}
	seen := map[string]bool{}
	unavailable := make([]string, 0, len(revision.Components))
	for _, component := range revision.Components {
		if component.Kind != "tool" || requested[component.ID] || seen[component.ID] {
			continue
		}
		seen[component.ID] = true
		unavailable = append(unavailable, component.ID)
	}
	sort.Strings(unavailable)
	return unavailable
}

func hasPersonaBinding(revision configuration.Revision) bool {
	if strings.TrimSpace(revision.Persona) != "" {
		return true
	}
	for _, component := range revision.Components {
		if component.Kind == "persona" || component.Kind == "skill" {
			return true
		}
	}
	return false
}

func hasToolComponent(revision configuration.Revision, id string) bool {
	for _, component := range revision.Components {
		if component.Kind == "tool" && component.ID == id {
			return true
		}
	}
	return false
}

func validContextDigest(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func writeBindingError(w http.ResponseWriter, err error) {
	var boundary *bindingError
	if errors.As(err, &boundary) {
		writeError(w, boundary.status, boundary.message)
		return
	}
	writeError(w, http.StatusInternalServerError, err.Error())
}
