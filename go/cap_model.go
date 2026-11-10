package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// model is a Network event: an outbound request whose request/response bytes
// enter history. It is not a separate "model plane" (docs/specs/spaces-v1.md).
//
// Configure with REASSAY_MODEL_URL (OpenAI-compatible chat/completions). Optional
// REASSAY_MODEL_KEY and REASSAY_MODEL_NAME. Without a URL the capability refuses
// loudly — never pretends a model answered.

const (
	defaultModelTimeout = 120 * time.Second
	maxModelPrompt      = 32 << 10
	maxModelResponse    = 64 << 10
)

func init() {
	registerCapability("model", &Capability{
		Prefix: "model", Tool: "Model", Permission: PermExecute, Name: "model",
		External: true, AuthRef: "network:model",
		Summary:  `model "<prompt>": Network event — POST to REASSAY_MODEL_URL (OpenAI-compatible); records reply bytes`,
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) != 1 {
				return Request{}, fmt.Errorf(`usage: model "<prompt>"`)
			}
			_ = meta
			if len(args[0]) > maxModelPrompt {
				return Request{}, fmt.Errorf("prompt is %d bytes, the limit is %d", len(args[0]), maxModelPrompt)
			}
			return Request{Args: []Arg{{Name: "prompt", Value: args[0]}}}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			url := strings.TrimSpace(os.Getenv("REASSAY_MODEL_URL"))
			if url == "" {
				return CapResult{}, fmt.Errorf("%w: model is a Network event — set REASSAY_MODEL_URL", ErrNoImpl)
			}
			prompt := j.Request.Get("prompt")
			body, status, err := postChatCompletion(url, prompt)
			reply := extractChatContent(body)
			if reply == "" {
				reply = string(body)
			}
			text := fmt.Sprintf("network=model status=%d url=%s\n%s", status, redactURL(url), trimOutput(reply))
			if err != nil {
				return CapResult{Out: []byte(text + "\n" + err.Error())}, fmt.Errorf("model network event failed: %w", err)
			}
			return CapResult{Out: []byte(text)}, nil
		},
	})
}

// extractChatContent pulls the assistant text from an OpenAI-compatible body.
func extractChatContent(raw []byte) string {
	var envelope struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return ""
	}
	if len(envelope.Choices) == 0 {
		return ""
	}
	return envelope.Choices[0].Message.Content
}

func postChatCompletion(endpoint, prompt string) ([]byte, int, error) {
	name := os.Getenv("REASSAY_MODEL_NAME")
	if name == "" {
		name = "gpt-4o-mini"
	}
	payload, err := json.Marshal(map[string]any{
		"model": name,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	})
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if key := strings.TrimSpace(os.Getenv("REASSAY_MODEL_KEY")); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := &http.Client{Timeout: defaultModelTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxModelResponse))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return raw, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return raw, resp.StatusCode, nil
}

func redactURL(raw string) string {
	if i := strings.Index(raw, "://"); i >= 0 {
		rest := raw[i+3:]
		if slash := strings.IndexByte(rest, '/'); slash >= 0 {
			return raw[:i+3] + rest[:slash] + "/…"
		}
		return raw[:i+3] + rest + "/…"
	}
	return "…"
}
