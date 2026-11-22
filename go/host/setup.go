// setup.go 是本地注册与 BYOK 的 HTTP 面。
//
// 它只做三件事：把「有没有注册、有没有密钥」摊成状态；把注册/密钥写进
// setup.Store；给出可选的厂商目录。它不验证密钥能不能真的用——那要花钱、
// 要出网，属于 /v1/chat 接线之后的事，这里只做格式检查并如实说明。
package host

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"reassay/setup"
)

type setupProfileRequest struct {
	Name      string `json:"name"`
	Owner     string `json:"owner"`
	Project   string `json:"project"`
	Workspace string `json:"workspace"`
}

type setupProviderRequest struct {
	Vendor string `json:"vendor"`
	Model  string `json:"model"`
	APIKey string `json:"api_key"`
}

type setupCheck struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

type setupCheckResponse struct {
	OK     bool         `json:"ok"`
	Mode   string       `json:"mode"`
	Checks []setupCheck `json:"checks"`
	Note   string       `json:"note"`
}

// handleSetup 返回当前注册状态；不含密钥，只给 KeySet 与 KeyHint。
func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	state, err := s.setup.State()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读注册状态失败："+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, state)
}

// handleSetupProviders 返回已知厂商；密钥环境变量名可以公开，值不行。
func (s *Server) handleSetupProviders(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"providers": setup.ProviderCatalogue(),
	})
}

// handleSetupProfile 是本地注册：显示名 + 挂载名 + 世界根。
func (s *Server) handleSetupProfile(w http.ResponseWriter, r *http.Request) {
	var req setupProfileRequest
	if err := decodeSetupBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Workspace) == "" {
		req.Workspace = s.root
	}
	state, err := s.setup.Register(setup.Profile{
		Name: req.Name, Owner: req.Owner, Project: req.Project, Workspace: req.Workspace,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, state)
}

// handleSetupProvider 是 BYOK：厂商/模型/密钥。空 api_key 只在同厂商时沿用旧密钥。
func (s *Server) handleSetupProvider(w http.ResponseWriter, r *http.Request) {
	var req setupProviderRequest
	if err := decodeSetupBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	state, err := s.setup.SetProvider(setup.Provider{
		Vendor: req.Vendor, Model: req.Model,
	}, req.APIKey)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, state)
}

// handleSetupCheck 是「能不能开始」的格式检查，不是厂商连通性测试。
//
// 它故意不向厂商发请求：这里没有出网、没有计费、没有把密钥交给任何远端。
// 真实验证在 /v1/chat 接线后做，返回里写清楚 mode=format。
func (s *Server) handleSetupCheck(w http.ResponseWriter, r *http.Request) {
	state, err := s.setup.State()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读注册状态失败："+err.Error())
		return
	}
	checks := []setupCheck{
		{Name: "profile", OK: state.Registered, Detail: "本地账户已注册（显示名 + owner/project + 世界根）"},
		{Name: "workspace", OK: state.Profile != nil && strings.TrimSpace(state.Profile.Workspace) != "", Detail: "世界根已记录"},
		{Name: "provider", OK: state.Provider != nil, Detail: "厂商与模型已选择"},
		{Name: "key", OK: state.KeySet, Detail: "密钥已落盘（只显示后四位）"},
	}
	ok := true
	for _, check := range checks {
		if !check.OK {
			ok = false
		}
	}
	note := "只做格式检查：没有向厂商发请求，也没有出网。"
	if !ok {
		note = "还差一步；按 checks 里 OK=false 的项补齐。"
	}
	writeJSON(w, http.StatusOK, setupCheckResponse{
		OK: ok, Mode: "format", Checks: checks, Note: note,
	})
}

func decodeSetupBody(w http.ResponseWriter, r *http.Request, value any) error {
	if r.Body == nil {
		return errors.New("请求体为空")
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		return errors.New("读请求体失败")
	}
	if len(raw) == 0 {
		return errors.New("请求体为空")
	}
	if err := json.Unmarshal(raw, value); err != nil {
		return errors.New("请求体不是合法 JSON")
	}
	return nil
}
