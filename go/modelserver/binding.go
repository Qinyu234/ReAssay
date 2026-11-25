package modelserver

import "reassay/configuration"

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

func (s *Server) bindChat(req *ChatRequest) error {
	if req.Configuration == nil {
		return nil
	}
	revision, binding, err := s.resolveConfiguration(req.Configuration)
	if err != nil {
		return err
	}
	if err := validateBindingIdentity(req, revision); err != nil {
		return err
	}
	applyBindingIdentity(req, revision)
	applyBindingParams(req, revision)
	req.Tools = selectTools(req.Tools, revision)
	req.binding = binding
	return nil
}

func validateBindingIdentity(req *ChatRequest, revision configuration.Revision) error {
	if providerMismatch(req.Provider, revision.Provider) {
		return fail(errConflict, "provider conflicts with configuration %s", revision.Provider)
	}
	if modelMismatch(req.Model, revision.Model) {
		return fail(errConflict, "model conflicts with configuration %s", revision.Model)
	}
	return nil
}

func providerMismatch(requested, bound string) bool {
	return requested != "" && bound != "" && requested != bound
}

func modelMismatch(requested, bound string) bool {
	return requested != "" && bound != "" && requested != bound
}

func applyBindingIdentity(req *ChatRequest, revision configuration.Revision) {
	if req.Provider == "" {
		req.Provider = revision.Provider
	}
	if req.Model == "" {
		req.Model = revision.Model
	}
}

func applyBindingParams(req *ChatRequest, revision configuration.Revision) {
	if req.MaxTokens == 0 && revision.Params.MaxOutput > 0 {
		req.MaxTokens = int(revision.Params.MaxOutput)
	}
	if req.Temperature == nil && revision.Params.Temperature > 0 {
		temperature := revision.Params.Temperature
		req.Temperature = &temperature
	}
}
