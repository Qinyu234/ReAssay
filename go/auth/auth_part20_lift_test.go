package auth

import (
	"strings"
	"testing"
)

type reassayLitd070e847Capture struct {
	v0 Rights
	v1 struct {
		name string

		child Options
	}
}

func (__liftctx *reassayLitd070e847Capture) reassayLitd070e847(t *testing.T) {
	child := mustGrant(t, __liftctx.v1.child)
	err := child.Within(__liftctx.v0)
	if err == nil {
		t.Fatal("a finite parent must not contain unlimited child rights")
	}
	if !strings.Contains(err.Error(), "unlimited") {
		t.Fatalf("error should mention the unlimited difference, got: %v", err)
	}
	if _, err := Attenuate(__liftctx.v0, child); err == nil {
		t.Fatal("Attenuate must reject as well")
	}
}
