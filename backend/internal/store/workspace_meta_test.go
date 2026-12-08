package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestCreateWorkspaceAndAddRoot(t *testing.T) {
	ctx := context.Background()
	path, err := ResolveSchemaDoc("")
	if err != nil {
		t.Fatal(err)
	}
	s, err := OpenSQLiteFile(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := Bootstrap(ctx, s, path); err != nil {
		t.Fatal(err)
	}

	const wpID = "dev"
	if err := CreateWorkspace(ctx, s, CreateWorkspaceParams{
		WpID: wpID, Name: wpID, CreatedHlcWallMs: 1, CreatedHlcCounter: 0,
	}); err != nil {
		t.Fatal(err)
	}
	if err := CreateWorkspace(ctx, s, CreateWorkspaceParams{
		WpID: wpID, CreatedHlcWallMs: 1,
	}); !errors.Is(err, ErrWorkspaceExists) {
		t.Fatalf("want ErrWorkspaceExists, got %v", err)
	}
	if err := AddWorkspaceRoot(ctx, s, AddWorkspaceRootParams{
		WpID: wpID, MountPath: "dev/fs_1", HostPath: `D:\ReAssay`,
	}); err != nil {
		t.Fatal(err)
	}
	roots, err := LoadWorkspaceRoots(ctx, s, wpID)
	if err != nil {
		t.Fatal(err)
	}
	if len(roots) != 1 || roots[0].MountPath != "dev/fs_1" || !roots[0].Live {
		t.Fatalf("roots = %+v", roots)
	}

	all, err := ListWorkspaces(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].WpID != wpID {
		t.Fatalf("ListWorkspaces = %+v", all)
	}
	if err := RemoveWorkspaceRoot(ctx, s, wpID, "dev/fs_1"); err != nil {
		t.Fatal(err)
	}
	roots, err = LoadWorkspaceRoots(ctx, s, wpID)
	if err != nil || len(roots) != 0 {
		t.Fatalf("after remove roots = %+v err=%v", roots, err)
	}
	if err := RemoveWorkspaceRoot(ctx, s, wpID, "missing"); !errors.Is(err, ErrWorkspaceRootNotFound) {
		t.Fatalf("remove missing: %v", err)
	}
}
