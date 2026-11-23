package host

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
)

const maxProxyBodyBytes = 1 << 20

var sessionIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func (s *Server) handleSessionCreate(w http.ResponseWriter, r *http.Request) {
	s.proxyMCP(w, r, "/v1/sessions", false)
}

func (s *Server) handleSessionSend(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !sessionIDPattern.MatchString(id) {
		writeError(w, http.StatusBadRequest, "bad session id")
		return
	}
	s.proxyMCP(w, r, "/v1/sessions/"+url.PathEscape(id)+"/send", true)
}

func (s *Server) handleSessionCompact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !sessionIDPattern.MatchString(id) {
		writeError(w, http.StatusBadRequest, "bad session id")
		return
	}
	s.proxyMCP(w, r, "/v1/sessions/"+url.PathEscape(id)+"/compact", false)
}

func (s *Server) handleSessionClear(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !sessionIDPattern.MatchString(id) {
		writeError(w, http.StatusBadRequest, "bad session id")
		return
	}
	s.proxyMCP(w, r, "/v1/sessions/"+url.PathEscape(id)+"/clear", false)
}

func (s *Server) proxyMCP(w http.ResponseWriter, r *http.Request, suffix string, validateJSON bool) {
	base := strings.TrimRight(s.mcpURL, "/")
	if base == "" {
		writeError(w, http.StatusServiceUnavailable, "未配置 MCP 服务（-mcp）")
		return
	}
	token, err := s.mcpBearerToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取 MCP token 文件失败")
		return
	}
	if token == "" {
		writeError(w, http.StatusServiceUnavailable, "未配置 MCP token（-mcp-token 或 -mcp-token-file）")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxProxyBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "request too large")
			return
		}
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if len(bytes.TrimSpace(body)) == 0 {
		body = []byte("{}")
	}
	if validateJSON && !json.Valid(body) {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	request, err := http.NewRequestWithContext(r.Context(), http.MethodPost, base+suffix, bytes.NewReader(body))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "MCP 请求构造失败")
		return
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := s.client.Do(request)
	if err != nil {
		writeError(w, http.StatusBadGateway, "无法连接 MCP 服务")
		return
	}
	defer response.Body.Close()
	upstream, err := io.ReadAll(response.Body)
	if err != nil {
		writeError(w, http.StatusBadGateway, "读取 MCP 响应失败")
		return
	}
	header := w.Header()
	header.Set("Content-Type", "application/json; charset=utf-8")
	header.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(response.StatusCode)
	w.Write(upstream)
}

func (s *Server) mcpBearerToken() (string, error) {
	if s.mcpToken != "" {
		return s.mcpToken, nil
	}
	if s.mcpTokenFile == "" {
		return "", nil
	}
	raw, err := os.ReadFile(s.mcpTokenFile)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}
