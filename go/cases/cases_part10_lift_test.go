package cases

import (
	"context"
	"errors"
	"io"
	"testing"
)

type reassayLit27431b23Capture struct {
	v0 *_ra61f244c6Ctx
	v1 *testing.T
}

func (c *reassayLit27431b23Capture) reassayLit27431b23(t *testing.T) {
	report, err := Run(context.Background(), c.v0.v3, io.Discard)
	if errors.Is(err, ErrSkipped) {
		c.v1.
			Skip(err)
	}
	if err != nil {
		c.v1.
			Fatalf("%+v: %v", report.Commands, err)
	}
	if report.Status != "passed" {
		c.v1.
			Fatalf("unexpected status %q", report.Status)
	}
	for _, command := range report.Commands {
		if command.Status == "failed" {
			c.v1.
				Errorf("command %s failed", command.Name)
		}
	}
}
