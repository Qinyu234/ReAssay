package telemetry

import (
	"strings"
	"testing"
)

type reassayLit2a56fc02Capture struct {
	v0 *_raa29253c4Ctx
	v1 *testing.T
}

func (c *reassayLit2a56fc02Capture) reassayLit2a56fc02(t *testing.T) {
	cfg := resolveOTLPConfig(func(key string) string {
		return c.v0.v3.env[key]
	})
	if cfg.endpoint != c.v0.v3.endpoint {
		c.v1.
			Fatalf("endpoint = %q, want %q", cfg.endpoint, c.v0.v3.endpoint)
	}
	if c.v0.v3.disabled != "" {
		if !strings.Contains(cfg.disabled, c.v0.v3.disabled) {
			c.v1.
				Fatalf("disabled = %q, want it to contain %q", cfg.disabled, c.v0.v3.disabled)
		}
	} else if cfg.disabled != "" {
		c.v1.
			Fatalf("disabled = %q, want empty", cfg.disabled)
	}
	for key, want := range c.v0.v3.headers {
		if got := cfg.headers.Get(key); got != want {
			c.v1.
				Fatalf("header %s = %q, want %q", key, got, want)
		}
	}
}
