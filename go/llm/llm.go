package llm

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"
)

type Client struct {
	HTTP *http.Client
	Key  func(provider string) (string, error)
}

func NewClient() *Client {
	return &Client{HTTP: &http.Client{Timeout: 180 * time.Second}}
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

func (c *Client) key(provider string, v Vendor) (string, error) {
	if c.Key != nil {
		return c.Key(provider)
	}
	if v.Env == "" {
		return "", fmt.Errorf("vendor %s has no conventional key environment variable", provider)
	}
	k := os.Getenv(v.Env)
	if k == "" {
		return "", fmt.Errorf("%s is not set (vendor %s)", v.Env, provider)
	}
	return k, nil
}

func Call(ctx context.Context, c *Client, req Request) (*Response, error) {
	v, httpReq, err := prepare(ctx, c, req, false)
	if err != nil {
		return nil, err
	}
	raw, err := exchange(httpReq, httpClient(c), req.Provider)
	if err != nil {
		return nil, err
	}
	reply, err := decode(v.Wire, raw)
	if err != nil {
		return nil, err
	}
	reply.Raw = raw
	return reply, nil
}
