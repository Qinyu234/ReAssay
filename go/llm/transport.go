package llm

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func httpClient(c *Client) *http.Client {
	if c == nil {
		return http.DefaultClient
	}
	return c.httpClient()
}

func exchange(httpReq *http.Request, hc *http.Client, provider string) ([]byte, error) {
	resp, err := hc.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s %s: %s", provider, resp.Status, snippet(raw))
	}
	return raw, nil
}

func resolve(provider string) (Vendor, error) {
	if v, ok := Vendors[provider]; ok {
		return v, nil
	}
	if strings.HasPrefix(provider, "http://") || strings.HasPrefix(provider, "https://") {
		return Vendor{BaseURL: provider, Wire: OpenAIChat, Auth: authBearer, Env: "LLM_API_KEY"}, nil
	}
	return Vendor{}, fmt.Errorf("unknown vendor %q: either add it to Vendors or pass an http(s) URL directly", provider)
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}
