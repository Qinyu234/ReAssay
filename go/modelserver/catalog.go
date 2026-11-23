package modelserver

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"reassay/localtoken"
)

type catalogRequest struct {
	Configuration *ConfigurationRef `json:"configuration"`
	Tools         []Tool            `json:"tools"`
}

type catalogResponse struct {
	Configuration *ConfigurationBinding `json:"configuration"`
	Tools         []Tool                `json:"tools"`
	Unavailable   []string              `json:"unavailable"`
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "/v1/catalog 只接受 POST")
		return
	}
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "要带 Authorization: Bearer <token>；令牌在状态目录的 token 文件里")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "读请求体失败："+err.Error())
		return
	}
	if len(raw) > maxBody {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("请求体超过 %d 字节；这不是一次正常调用", maxBody))
		return
	}
	var req catalogRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体不是合法 JSON："+err.Error())
		return
	}
	if req.Configuration == nil {
		writeError(w, http.StatusBadRequest, "缺 configuration：目录只列出 configuration 绑定的工具")
		return
	}
	revision, binding, err := s.resolveConfiguration(req.Configuration)
	if err != nil {
		writeBindingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, catalogResponse{
		Configuration: binding,
		Tools:         selectTools(req.Tools, revision),
		Unavailable:   unavailableTools(req.Tools, revision),
	})
}
