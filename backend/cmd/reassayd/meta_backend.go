package main

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

// metaCreateWorkspaceBody is the DDL column set for meta.workspaces.create.
type metaCreateWorkspaceBody struct {
	WpID              string `json:"wp_id"`
	Name              string `json:"name"`
	BoxfileTOML       string `json:"boxfile_toml"`
	CreatedHlcWallMs  *int64 `json:"created_hlc_wall_ms"`
	CreatedHlcCounter *int64 `json:"created_hlc_counter"`
	IsPrivate         *int   `json:"is_private"`
}

// metaAddRootBody is the DDL column set for meta.roots.add.
type metaAddRootBody struct {
	WpID      string `json:"wp_id"`
	MountPath string `json:"mount_path"`
	HostPath  string `json:"host_path"`
	MountMode string `json:"mount_mode"`
}

// MetaUpsert implements meta.workspaces.create and meta.*.upsert for presets, endpoints, app_connectors.
func (b *storeBackend) MetaUpsert(ctx context.Context, p gateway.MetaUpsertParams) (json.RawMessage, error) {
	switch p.Entity {
	case "workspaces":
		return b.metaUpsertWorkspace(ctx, p)
	case "presets":
		return b.metaUpsertPreset(ctx, p)
	case "endpoints":
		return b.metaUpsertEndpoint(ctx, p)
	case "app_connectors":
		return b.metaUpsertAppConnector(ctx, p)
	default:
		return b.NullBackend.MetaUpsert(ctx, p)
	}
}

func (b *storeBackend) metaUpsertWorkspace(ctx context.Context, p gateway.MetaUpsertParams) (json.RawMessage, error) {
	body, err := decodeMetaCreateWorkspace(p.Body)
	if err != nil {
		return nil, err
	}
	wall, counter := body.createdHlc()
	params := store.CreateWorkspaceParams{
		WpID:              body.WpID,
		Name:              body.Name,
		BoxfileTOML:       body.BoxfileTOML,
		CreatedHlcWallMs:  wall,
		CreatedHlcCounter: counter,
		IsPrivate:         body.IsPrivate,
	}
	if err := store.CreateWorkspace(ctx, b.sql, params); err != nil {
		b.log.Warn("meta.workspaces.create failed", "wp_id", body.WpID, "err", err)
		return nil, mapStoreMetaErr(err)
	}
	return mustMetaOK(body.WpID), nil
}

func (b *storeBackend) metaUpsertPreset(ctx context.Context, p gateway.MetaUpsertParams) (json.RawMessage, error) {
	var body struct {
		PresetID            string `json:"preset_id"`
		Name                string `json:"name"`
		SystemPrompt        string `json:"system_prompt"`
		ToolDefsJSON        string `json:"tool_defs_json"`
		EditLoweringAdapter string `json:"edit_lowering_adapter"`
		CreatedAtMs         int64  `json:"created_at_ms"`
	}
	if err := json.Unmarshal(p.Body, &body); err != nil {
		return nil, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"reason": "invalid preset body"})
	}
	if err := store.InsertPreset(ctx, b.sql, store.InsertPresetParams{
		PresetID: body.PresetID, Name: body.Name, SystemPrompt: body.SystemPrompt,
		ToolDefsJSON: body.ToolDefsJSON, EditLoweringAdapter: body.EditLoweringAdapter,
		CreatedAtMs: body.CreatedAtMs,
	}); err != nil {
		if errors.Is(err, store.ErrWorkspaceExists) {
			return nil, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"reason": "preset already exists"})
		}
		b.log.Warn("meta.presets.upsert failed", "preset_id", body.PresetID, "err", err)
		return nil, gateway.NewError(gateway.ErrInternal, nil)
	}
	return mustMetaOK(body.PresetID), nil
}

func (b *storeBackend) metaUpsertEndpoint(ctx context.Context, p gateway.MetaUpsertParams) (json.RawMessage, error) {
	var body struct {
		EndpointID   string `json:"endpoint_id"`
		WireProtocol string `json:"wire_protocol"`
		BaseURL      string `json:"base_url"`
		DataTier     string `json:"data_tier"`
		SecretRef    string `json:"secret_ref"`
		Enabled      *int   `json:"enabled"`
	}
	if err := json.Unmarshal(p.Body, &body); err != nil {
		return nil, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"reason": "invalid endpoint body"})
	}
	if err := store.UpsertEndpoint(ctx, b.sql, store.UpsertEndpointParams{
		EndpointID: body.EndpointID, WireProtocol: body.WireProtocol, BaseURL: body.BaseURL,
		DataTier: body.DataTier, SecretRef: body.SecretRef, Enabled: body.Enabled,
	}); err != nil {
		b.log.Warn("meta.endpoints.upsert failed", "endpoint_id", body.EndpointID, "err", err)
		return nil, mapStoreMetaErr(err)
	}
	return mustMetaOK(body.EndpointID), nil
}

func (b *storeBackend) metaUpsertAppConnector(ctx context.Context, p gateway.MetaUpsertParams) (json.RawMessage, error) {
	var body struct {
		AppID      string `json:"app_id"`
		AppKind    string `json:"app_kind"`
		DataTier   string `json:"data_tier"`
		AccessMode string `json:"access_mode"`
		ConfigJSON string `json:"config_json"`
		SecretRef  string `json:"secret_ref"`
		Enabled    *int   `json:"enabled"`
	}
	if err := json.Unmarshal(p.Body, &body); err != nil {
		return nil, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"reason": "invalid app_connector body"})
	}
	if err := store.UpsertAppConnector(ctx, b.sql, store.UpsertAppConnectorParams{
		AppID: body.AppID, AppKind: body.AppKind, DataTier: body.DataTier, AccessMode: body.AccessMode,
		ConfigJSON: body.ConfigJSON, SecretRef: body.SecretRef, Enabled: body.Enabled,
	}); err != nil {
		b.log.Warn("meta.app_connectors.upsert failed", "app_id", body.AppID, "err", err)
		return nil, mapStoreMetaErr(err)
	}
	return mustMetaOK(body.AppID), nil
}

// MetaList implements meta.*.list for workspaces, presets, endpoints, app_connectors.
func (b *storeBackend) MetaList(ctx context.Context, p gateway.MetaListParams) (json.RawMessage, error) {
	switch p.Entity {
	case "workspaces":
		return b.metaListWorkspaces(ctx)
	case "presets":
		return b.metaListPresets(ctx)
	case "endpoints":
		return b.metaListEndpoints(ctx)
	case "app_connectors":
		return b.metaListAppConnectors(ctx)
	default:
		return b.NullBackend.MetaList(ctx, p)
	}
}

func (b *storeBackend) metaListWorkspaces(ctx context.Context) (json.RawMessage, error) {
	rows, err := store.ListWorkspaces(ctx, b.sql)
	if err != nil {
		b.log.Warn("meta.workspaces.list failed", "err", err)
		return nil, gateway.NewError(gateway.ErrInternal, nil)
	}
	items := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		items = append(items, map[string]any{
			"wp_id":               r.WpID,
			"name":                r.Name,
			"boxfile_toml":        r.BoxfileTOML,
			"workspace_kind":      r.WorkspaceKind,
			"is_private":          r.IsPrivate,
			"created_hlc_wall_ms": r.CreatedHlcWallMs,
			"created_hlc_counter": r.CreatedHlcCounter,
		})
	}
	raw, err := json.Marshal(map[string]any{"items": items})
	if err != nil {
		return nil, gateway.NewError(gateway.ErrInternal, nil)
	}
	return raw, nil
}

func (b *storeBackend) metaListPresets(ctx context.Context) (json.RawMessage, error) {
	rows, err := store.ListPresets(ctx, b.sql)
	if err != nil {
		b.log.Warn("meta.presets.list failed", "err", err)
		return nil, gateway.NewError(gateway.ErrInternal, nil)
	}
	items := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		items = append(items, map[string]any{
			"preset_id": r.PresetID, "name": r.Name, "system_prompt": r.SystemPrompt,
			"tool_defs_json": r.ToolDefsJSON, "edit_lowering_adapter": r.EditLoweringAdapter,
			"created_at_ms": r.CreatedAtMs,
		})
	}
	raw, err := json.Marshal(map[string]any{"items": items})
	if err != nil {
		return nil, gateway.NewError(gateway.ErrInternal, nil)
	}
	return raw, nil
}

func (b *storeBackend) metaListEndpoints(ctx context.Context) (json.RawMessage, error) {
	rows, err := store.ListEndpoints(ctx, b.sql)
	if err != nil {
		b.log.Warn("meta.endpoints.list failed", "err", err)
		return nil, gateway.NewError(gateway.ErrInternal, nil)
	}
	items := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		item := map[string]any{
			"endpoint_id": r.EndpointID, "wire_protocol": r.WireProtocol,
			"base_url": r.BaseURL, "data_tier": r.DataTier, "enabled": r.Enabled,
		}
		if r.SecretRef != "" {
			item["secret_ref"] = r.SecretRef
		}
		items = append(items, item)
	}
	raw, err := json.Marshal(map[string]any{"items": items})
	if err != nil {
		return nil, gateway.NewError(gateway.ErrInternal, nil)
	}
	return raw, nil
}

func (b *storeBackend) metaListAppConnectors(ctx context.Context) (json.RawMessage, error) {
	rows, err := store.ListAppConnectors(ctx, b.sql)
	if err != nil {
		b.log.Warn("meta.app_connectors.list failed", "err", err)
		return nil, gateway.NewError(gateway.ErrInternal, nil)
	}
	items := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		item := map[string]any{
			"app_id": r.AppID, "app_kind": r.AppKind, "data_tier": r.DataTier,
			"access_mode": r.AccessMode, "config_json": r.ConfigJSON, "enabled": r.Enabled,
		}
		if r.SecretRef != "" {
			item["secret_ref"] = r.SecretRef
		}
		items = append(items, item)
	}
	raw, err := json.Marshal(map[string]any{"items": items})
	if err != nil {
		return nil, gateway.NewError(gateway.ErrInternal, nil)
	}
	return raw, nil
}

// MetaAddRoot implements meta.roots.add via store.AddWorkspaceRoot.
func (b *storeBackend) MetaAddRoot(ctx context.Context, p gateway.MetaRootParams) (json.RawMessage, error) {
	body, err := decodeMetaAddRoot(p.Body)
	if err != nil {
		return nil, err
	}
	if err := store.AddWorkspaceRoot(ctx, b.sql, store.AddWorkspaceRootParams{
		WpID:      body.WpID,
		MountPath: body.MountPath,
		HostPath:  body.HostPath,
		MountMode: body.MountMode,
	}); err != nil {
		b.log.Warn("meta.roots.add failed", "wp_id", body.WpID, "mount_path", body.MountPath, "err", err)
		return nil, mapStoreMetaErr(err)
	}
	return mustMetaOK(body.WpID), nil
}

// metaRemoveRootBody is the DDL key for meta.roots.remove.
type metaRemoveRootBody struct {
	WpID      string `json:"wp_id"`
	MountPath string `json:"mount_path"`
}

// MetaRemoveRoot implements meta.roots.remove via store.RemoveWorkspaceRoot.
func (b *storeBackend) MetaRemoveRoot(ctx context.Context, p gateway.MetaRootParams) (json.RawMessage, error) {
	body, err := decodeMetaRemoveRoot(p.Body)
	if err != nil {
		return nil, err
	}
	if err := store.RemoveWorkspaceRoot(ctx, b.sql, body.WpID, body.MountPath); err != nil {
		b.log.Warn("meta.roots.remove failed", "wp_id", body.WpID, "mount_path", body.MountPath, "err", err)
		return nil, mapStoreMetaRemoveErr(err)
	}
	return mustMetaOK(body.WpID), nil
}

func decodeMetaCreateWorkspace(raw json.RawMessage) (metaCreateWorkspaceBody, error) {
	var body metaCreateWorkspaceBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return metaCreateWorkspaceBody{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{
			"reason": "meta.workspaces.create body is invalid",
		})
	}
	if body.WpID == "" {
		return metaCreateWorkspaceBody{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{
			"field": "wp_id", "reason": "required",
		})
	}
	return body, nil
}

func (b metaCreateWorkspaceBody) createdHlc() (int64, int64) {
	if b.CreatedHlcWallMs != nil && b.CreatedHlcCounter != nil {
		return *b.CreatedHlcWallMs, *b.CreatedHlcCounter
	}
	if b.CreatedHlcWallMs != nil {
		counter := int64(0)
		if b.CreatedHlcCounter != nil {
			counter = *b.CreatedHlcCounter
		}
		return *b.CreatedHlcWallMs, counter
	}
	now := time.Now().UnixMilli()
	counter := int64(0)
	if b.CreatedHlcCounter != nil {
		counter = *b.CreatedHlcCounter
	}
	return now, counter
}

func decodeMetaAddRoot(raw json.RawMessage) (metaAddRootBody, error) {
	var body metaAddRootBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return metaAddRootBody{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{
			"reason": "meta.roots.add body is invalid",
		})
	}
	if body.WpID == "" || body.MountPath == "" || body.HostPath == "" {
		return metaAddRootBody{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{
			"reason": "wp_id, mount_path and host_path are required",
		})
	}
	return body, nil
}

func decodeMetaRemoveRoot(raw json.RawMessage) (metaRemoveRootBody, error) {
	var body metaRemoveRootBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return metaRemoveRootBody{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{
			"reason": "meta.roots.remove body is invalid",
		})
	}
	if body.WpID == "" || body.MountPath == "" {
		return metaRemoveRootBody{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{
			"reason": "wp_id and mount_path are required",
		})
	}
	return body, nil
}

func mapStoreMetaRemoveErr(err error) error {
	if errors.Is(err, store.ErrWorkspaceRootNotFound) {
		return gateway.NewError(gateway.ErrInvalidParams, map[string]any{
			"reason": "mount not found",
		})
	}
	return mapStoreMetaErr(err)
}

func mapStoreMetaErr(err error) error {
	switch {
	case errors.Is(err, store.ErrWorkspaceExists):
		return gateway.NewError(gateway.ErrInvalidParams, map[string]any{
			"reason": "workspace already exists",
		})
	case errors.Is(err, store.ErrWorkspaceMeta):
		return gateway.NewError(gateway.ErrInvalidParams, map[string]any{
			"reason": err.Error(),
		})
	default:
		return gateway.NewError(gateway.ErrInternal, nil)
	}
}

func mustMetaOK(wpID string) json.RawMessage {
	raw, err := json.Marshal(map[string]any{"ok": true, "wp_id": wpID})
	if err != nil {
		return json.RawMessage(`{"ok":true}`)
	}
	return raw
}
