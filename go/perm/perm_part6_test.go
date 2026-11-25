package perm

import (
	"reassay/auth"
	"testing"
)

func TestAttenuateRejectsBudgetWidening(t *testing.T) {
	parent := mustGrant(t, testOptions())
	cases := []struct {
		name   string
		mutate func(*Options)
	}{{"larger bytes", func(o *Options) {
		o.MaxBytes = 2048
	}}, {"unlimited bytes", func(o *Options) {
		o.MaxBytes = -1
	}}, {"larger atoms", func(o *Options) {
		o.MaxAtoms = 32
	}}, {"unlimited atoms", func(o *Options) {
		o.MaxAtoms = -1
	}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := testOptions()
			tc.mutate(&opts)
			child := mustGrant(t, opts)
			if _, err := Attenuate(parent, child); err == nil {
				t.Fatalf("widening the budget via %s should be rejected", tc.name)
			}
		})
	}
	opts := testOptions()
	opts.MaxBytes = 100
	opts.MaxAtoms = 4
	child := mustGrant(t, opts)
	if _, err := Attenuate(parent, child); err != nil {
		t.Fatalf("tightening the budget should not fail: %v", err)
	}
}
func TestAttenuateRejectsRightsOrKindsWidening(t *testing.T) {
	parent := mustGrant(t, testOptions())
	cases := []struct {
		name   string
		mutate func(*Options)
	}{{"read wildcard", func(o *Options) {
		o.Read = []string{"**"}
	}}, {"write outside", func(o *Options) {
		o.Write = []string{"src/**", "lib/**"}
	}}, {"exec extra", func(o *Options) {
		o.Exec = []string{"go", "git", "sh"}
	}}, {"net on", func(o *Options) {
		o.Net = true
	}}, {"kind extra", func(o *Options) {
		o.Kinds = append(o.Kinds, KindConfigure)
	}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := testOptions()
			tc.mutate(&opts)
			child := mustGrant(t, opts)
			if _, err := Attenuate(parent, child); err == nil {
				t.Fatalf("%s should be rejected", tc.name)
			}
		})
	}
}
func TestReadOnlyCapabilityRejectsWriteAndExecute(t *testing.T) {
	__ractx := &_rac148807eCtx{v0: t}
	defer func() {
		value := recover()
		_rac148807eRecoverReturn(value)
	}()
	defer func() {
		_rac148807eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac148807eCtx struct {
	v0     *testing.T
	v1     Capability
	v2     error
	v3     error
	v4     error
	v5     error
	v6     error
	v7     error
	v8     error
	defers []func()
}

func (__ractx *_rac148807eCtx) _rac148807eStep1() {
	__ractx.v1 = mustGrant(__ractx.v0, Options{Options: auth.Options{Read: []string{"**"}}, Kinds: []Kind{KindRead}})
}
func (__ractx *_rac148807eCtx) _rac148807eCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rac148807eCtx) _rac148807eIfInit4() {
	__ractx.v2 = __ractx.v1.Allows(KindRead, Scope{})
}
func (__ractx *_rac148807eCtx) _rac148807eStep6() {
	__ractx.v0.Fatalf("read permission should be allowed: %v", __ractx.v2)
}
func (__ractx *_rac148807eCtx) _rac148807eThen5() {
	__ractx._rac148807eStep6()
}
