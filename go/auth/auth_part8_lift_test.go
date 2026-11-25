package auth

import (
	"reflect"
	"strings"
	"testing"
)

type reassayLit36cf8c60Capture struct {
	v0 Rights
}

func (__liftctx *reassayLit36cf8c60Capture) reassayLit36cf8c60(t *testing.T, child Rights, wantInError string) {
	t.Helper()
	got, err := Attenuate(__liftctx.v0, child)
	if err == nil {
		t.Fatalf("Attenuate should reject widening, but returned %+v", got)
	}
	if !reflect.DeepEqual(got, Rights{}) {
		t.Fatalf("on failure it must return zero-value rights, got %+v", got)
	}
	if !strings.Contains(err.Error(), wantInError) {
		t.Fatalf("error should mention the difference at %q, got: %v", wantInError, err)
	}
	if err := child.Within(__liftctx.v0); err == nil {
		t.Fatal("Within and Attenuate must agree")
	}
}
