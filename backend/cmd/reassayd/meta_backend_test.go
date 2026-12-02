package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	"github.com/reassay/reassay/internal/gateway"
)

func TestMetaCreateWorkspaceAndAddRoot(t *testing.T) {
	dir := t.TempDir()
	host := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b, closeFn, err := openStoreBackend(context.Background(), dir, devSeedConfig{}, log)
	if err != nil {
		t.Fatalf("openStoreBackend: %v", err)
	}
	t.Cleanup(func() { _ = closeFn() })
	sb := b.(*storeBackend)
	ctx := context.Background()

	const wpID = "meta-wp"
	_, err = sb.MetaUpsert(ctx, gateway.MetaUpsertParams{
		Entity: "workspaces",
		Body:   json.RawMessage(`{"wp_id":"meta-wp","name":"Meta WP","boxfile_toml":"{}"}`),
	})
	if err != nil {
		t.Fatalf("MetaUpsert: %v", err)
	}
	_, err = sb.MetaUpsert(ctx, gateway.MetaUpsertParams{
		Entity: "workspaces",
		Body:   json.RawMessage(`{"wp_id":"meta-wp","name":"dup"}`),
	})
	if gateway.ErrCodeOf(err) != gateway.ErrInvalidParams {
		t.Fatalf("duplicate create code = %q, want %q", gateway.ErrCodeOf(err), gateway.ErrInvalidParams)
	}
	rootBody, _ := json.Marshal(map[string]string{
		"wp_id": wpID, "mount_path": "m/fs_1", "host_path": host,
	})
	_, err = sb.MetaAddRoot(ctx, gateway.MetaRootParams{
		Entity: "roots",
		Body:   rootBody,
	})
	if err != nil {
		t.Fatalf("MetaAddRoot: %v", err)
	}
	roots, err := sb.ListRoots(ctx, gateway.ListRootsParams{WPID: wpID})
	if err != nil {
		t.Fatalf("ListRoots: %v", err)
	}
	if len(roots.Roots) != 1 || roots.Roots[0].MountPath != "m/fs_1" {
		t.Fatalf("roots = %+v", roots.Roots)
	}
}

func TestMetaListWorkspaces(t *testing.T) {
	dir := t.TempDir()
	host := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b, closeFn, err := openStoreBackend(context.Background(), dir, devSeedConfig{}, log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = closeFn() })
	sb := b.(*storeBackend)
	ctx := context.Background()

	raw, err := sb.MetaList(ctx, gateway.MetaListParams{Entity: "workspaces"})
	if err != nil {
		t.Fatal(err)
	}
	var empty struct {
		Items []any `json:"items"`
	}
	if err := json.Unmarshal(raw, &empty); err != nil || len(empty.Items) != 0 {
		t.Fatalf("empty list = %s err=%v", raw, err)
	}

	_, err = sb.MetaUpsert(ctx, gateway.MetaUpsertParams{
		Entity: "workspaces",
		Body:   json.RawMessage(`{"wp_id":"l-wp","name":"Listed","created_hlc_wall_ms":1,"created_hlc_counter":0}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	rootBody, _ := json.Marshal(map[string]string{"wp_id": "l-wp", "mount_path": "m/r", "host_path": host})
	_, err = sb.MetaAddRoot(ctx, gateway.MetaRootParams{Entity: "roots", Body: rootBody})
	if err != nil {
		t.Fatal(err)
	}
	raw, err = sb.MetaList(ctx, gateway.MetaListParams{Entity: "workspaces"})
	if err != nil {
		t.Fatal(err)
	}
	var listed struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &listed); err != nil || len(listed.Items) != 1 {
		t.Fatalf("list = %s", raw)
	}
	it := listed.Items[0]
	if it["wp_id"] != "l-wp" || it["name"] != "Listed" {
		t.Fatalf("item = %+v", it)
	}
	if it["boxfile_toml"] != "{}" {
		t.Fatalf("boxfile_toml = %v", it["boxfile_toml"])
	}
	for _, k := range []string{
		"wp_id", "name", "boxfile_toml", "workspace_kind",
		"is_private", "created_hlc_wall_ms", "created_hlc_counter",
	} {
		if _, ok := it[k]; !ok {
			t.Fatalf("missing DDL key %q in %v", k, it)
		}
	}
	_, err = sb.MetaRemoveRoot(ctx, gateway.MetaRootParams{
		Entity: "roots",
		Body:   json.RawMessage(`{"wp_id":"l-wp","mount_path":"m/r"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	roots, err := sb.ListRoots(ctx, gateway.ListRootsParams{WPID: "l-wp"})
	if err != nil || len(roots.Roots) != 0 {
		t.Fatalf("roots after remove = %+v err=%v", roots.Roots, err)
	}
}

func TestMetaUpsertOtherEntitiesStillNull(t *testing.T) {
	dir := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b, closeFn, err := openStoreBackend(context.Background(), dir, devSeedConfig{}, log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = closeFn() })
	_, err = b.(*storeBackend).MetaUpsert(context.Background(), gateway.MetaUpsertParams{
		Entity: "presets",
		Body:   json.RawMessage(`{"preset_id":"p1"}`),
	})
	if gateway.ErrCodeOf(err) != gateway.ErrUnknownWorkspace {
		t.Fatalf("code = %q, want ErrUnknownWorkspace (NullBackend)", gateway.ErrCodeOf(err))
	}
}