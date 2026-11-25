package bash

import (
	"strings"
	"testing"
)

type reassayLit6aac1974Capture struct {
	v0 untyped
	v1 untyped
	v2 struct {
		name string

		text  string
		want  string
		noRaw bool
	}
}

func (__liftctx *reassayLit6aac1974Capture) reassayLit6aac1974(t *testing.T) {
	out := replaceHostRoot(__liftctx.v2.text, __liftctx.v0, __liftctx.v1)
	if out != __liftctx.v2.want {
		t.Fatalf("replaceHostRoot(%q) = %q, want %q", __liftctx.v2.text, out, __liftctx.v2.want)
	}
	if __liftctx.v2.noRaw && strings.Contains(strings.ToLower(out), strings.ToLower(__liftctx.v0)) {
		t.Fatalf("output still contains host root %q: %q", __liftctx.v0, out)
	}
}
