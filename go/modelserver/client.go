package modelserver

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"reassay/telemetry"
)

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

const maxErrorBody = 8 << 10

const maxErrorChars = 400

func NewRequestID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return fmt.Sprintf("%016x%08x", time.Now().UnixNano(), time.Now().Unix())
	}
	return hex.EncodeToString(raw[:])
}

func (c *Client) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if c == nil || strings.TrimSpace(c.BaseURL) == "" {
		return nil, errors.New("modelserver: no service address configured")
	}
	if strings.TrimSpace(req.ID) == "" {
		return nil, errors.New("modelserver: request must carry an id (it is the idempotency key; without it a resend may be billed twice)")
	}
	req.Stream = false

	raw, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("modelserver: failed to serialize request: %w", err)
	}
	url := strings.TrimRight(c.BaseURL, "/") + "/v1/chat"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("modelserver: failed to build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.Token)
	}
	if sessionID := telemetry.SessionID(ctx); sessionID != "" {
		httpReq.Header.Set("X-ReAssay-Session", sessionID)
	}
	telemetry.From(ctx).Inject(ctx, httpReq.Header)

	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("modelserver: call to %s failed: %w", url, err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBody))
		return nil, fmt.Errorf("modelserver: /v1/chat returned %s: %s", response.Status, errorSnippet(body))
	}

	var reply ChatResponse
	if err := json.NewDecoder(response.Body).Decode(&reply); err != nil {
		return nil, fmt.Errorf("modelserver: receipt is not valid JSON: %w", err)
	}
	return &reply, nil
}

func errorSnippet(body []byte) string {
	message := ""
	var payload struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		message = payload.Error
	}
	if strings.TrimSpace(message) == "" {
		message = strings.TrimSpace(string(body))
	}
	if message == "" {
		message = "(no error body)"
	}
	runes := []rune(message)
	if len(runes) > maxErrorChars {
		return string(runes[:maxErrorChars]) + "…"
	}
	return message
}
