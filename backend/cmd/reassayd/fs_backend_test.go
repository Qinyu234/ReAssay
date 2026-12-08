package main

import (
	"testing"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

func TestStripMountPrefixStaysInsideRegisteredMount(t *testing.T) {
	roots := []store.WorkspaceRootRow{
		{MountPath: "mount/fs_1"},
		{MountPath: "mount/fs_2"},
	}
	cases := []struct {
		name    string
		wire    string
		wantRel string
		wantErr bool
	}{
		{name: "mounted file", wire: "mount/fs_1/proj/a.txt", wantRel: "proj/a.txt"},
		{name: "nested mount wins", wire: "mount/fs_2/deep/b.txt", wantRel: "deep/b.txt"},
		{name: "outside every mount fails closed", wire: "other/proj/a.txt", wantErr: true},
		{name: "bare relative path fails closed", wire: "proj/a.txt", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rel, err := stripMountPrefix(tc.wire, roots)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("stripMountPrefix(%q) = %q, want an error", tc.wire, rel)
				}
				if got := gateway.AsError(err); got == nil || got.Code != "ErrPathRejected" {
					t.Fatalf("error code = %+v, want ErrPathRejected", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("stripMountPrefix(%q): %v", tc.wire, err)
			}
			if rel != tc.wantRel {
				t.Fatalf("stripMountPrefix(%q) = %q, want %q", tc.wire, rel, tc.wantRel)
			}
		})
	}
}
