package llm

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"

	"reassay/telemetry"
)

func prepare(ctx context.Context, c *Client, req Request, stream bool) (Vendor, *http.Request, error) {
	if c == nil {
		c = NewClient()
	}
	if req.Model == "" {
		return Vendor{}, nil, fmt.Errorf("no model")
	}
	if len(req.Messages) == 0 && req.System == "" {
		return Vendor{}, nil, fmt.Errorf("no messages to send")
	}
	v, err := resolve(req.Provider)
	if err != nil {
		return Vendor{}, nil, err
	}
	body, path, err := encode(v.Wire, req, stream)
	if err != nil {
		return Vendor{}, nil, err
	}
	url := strings.TrimRight(v.BaseURL, "/") + path
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return Vendor{}, nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if stream {
		httpReq.Header.Set("Accept", "text/event-stream")
	}
	key, err := c.key(req.Provider, v)
	if err != nil {
		return Vendor{}, nil, err
	}
	switch v.Auth {
	case authBearer:
		httpReq.Header.Set("Authorization", "Bearer "+key)
	case authAnthropic:
		httpReq.Header.Set("x-api-key", key)
		httpReq.Header.Set("anthropic-version", "2023-06-01")
	case authGoogle:
		httpReq.Header.Set("x-goog-api-key", key)
	default:
		return Vendor{}, nil, fmt.Errorf("unknown auth method %q", v.Auth)
	}
	telemetry.From(ctx).Inject(ctx, httpReq.Header)
	return v, httpReq, nil
}
