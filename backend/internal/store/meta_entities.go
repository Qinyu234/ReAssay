package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// PresetRow is one meta_presets row.
type PresetRow struct {
	PresetID            string
	Name                string
	SystemPrompt        string
	ToolDefsJSON        string
	EditLoweringAdapter string
	CreatedAtMs         int64
}

// EndpointRow is one meta_endpoints row.
type EndpointRow struct {
	EndpointID   string
	WireProtocol string
	BaseURL      string
	DataTier     string
	SecretRef    string
	Enabled      int
}

// AppConnectorRow is one meta_app_connectors row.
type AppConnectorRow struct {
	AppID       string
	AppKind     string
	DataTier    string
	AccessMode  string
	ConfigJSON  string
	SecretRef   string
	Enabled     int
}

// ListPresets returns every preset ordered by preset_id.
func ListPresets(ctx context.Context, q Querier) ([]PresetRow, error) {
	const query = `
SELECT preset_id, name, system_prompt, tool_defs_json, edit_lowering_adapter, created_at_ms
FROM meta_presets
ORDER BY preset_id ASC`
	return scanPresets(ctx, q, query)
}

func scanPresets(ctx context.Context, q Querier, query string, args ...any) ([]PresetRow, error) {
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: list presets: %v", ErrWorkspaceMeta, err)
	}
	defer rows.Close()
	var out []PresetRow
	for rows.Next() {
		var r PresetRow
		if err := rows.Scan(&r.PresetID, &r.Name, &r.SystemPrompt, &r.ToolDefsJSON, &r.EditLoweringAdapter, &r.CreatedAtMs); err != nil {
			return nil, fmt.Errorf("%w: scan preset: %v", ErrWorkspaceMeta, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out == nil {
		return []PresetRow{}, nil
	}
	return out, nil
}

// InsertPresetParams inserts an immutable meta_presets row.
type InsertPresetParams struct {
	PresetID            string
	Name                string
	SystemPrompt        string
	ToolDefsJSON        string
	EditLoweringAdapter string
	CreatedAtMs         int64
}

// InsertPreset appends one preset row (immutable table).
func InsertPreset(ctx context.Context, eng Engine, p InsertPresetParams) error {
	if p.PresetID == "" || p.Name == "" {
		return fmt.Errorf("%w: preset_id and name are required", ErrWorkspaceMeta)
	}
	if p.ToolDefsJSON == "" {
		p.ToolDefsJSON = "[]"
	}
	if p.EditLoweringAdapter == "" {
		p.EditLoweringAdapter = "verbatim_replace"
	}
	if p.CreatedAtMs == 0 {
		p.CreatedAtMs = 1
	}
	const q = `
INSERT INTO meta_presets (preset_id, name, system_prompt, tool_defs_json, edit_lowering_adapter, created_at_ms)
VALUES (?, ?, ?, ?, ?, ?)`
	if _, err := eng.Exec(ctx, q, p.PresetID, p.Name, p.SystemPrompt, p.ToolDefsJSON, p.EditLoweringAdapter, p.CreatedAtMs); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return fmt.Errorf("%w: preset already exists", ErrWorkspaceExists)
		}
		return fmt.Errorf("%w: insert preset: %v", ErrWorkspaceMeta, err)
	}
	return nil
}

// ListEndpoints returns enabled/disabled endpoints ordered by endpoint_id.
func ListEndpoints(ctx context.Context, q Querier) ([]EndpointRow, error) {
	const query = `
SELECT endpoint_id, wire_protocol, base_url, data_tier, COALESCE(secret_ref, ''), enabled
FROM meta_endpoints
ORDER BY endpoint_id ASC`
	rows, err := q.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: list endpoints: %v", ErrWorkspaceMeta, err)
	}
	defer rows.Close()
	var out []EndpointRow
	for rows.Next() {
		var r EndpointRow
		if err := rows.Scan(&r.EndpointID, &r.WireProtocol, &r.BaseURL, &r.DataTier, &r.SecretRef, &r.Enabled); err != nil {
			return nil, fmt.Errorf("%w: scan endpoint: %v", ErrWorkspaceMeta, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out == nil {
		return []EndpointRow{}, nil
	}
	return out, nil
}

// UpsertEndpointParams replaces or inserts one meta_endpoints row.
type UpsertEndpointParams struct {
	EndpointID   string
	WireProtocol string
	BaseURL      string
	DataTier     string
	SecretRef    string
	Enabled      *int
}

// UpsertEndpoint writes one endpoint row (mutable meta plane).
func UpsertEndpoint(ctx context.Context, eng Engine, p UpsertEndpointParams) error {
	if p.EndpointID == "" || p.WireProtocol == "" || p.BaseURL == "" || p.DataTier == "" {
		return fmt.Errorf("%w: endpoint_id, wire_protocol, base_url and data_tier are required", ErrWorkspaceMeta)
	}
	enabled := 1
	if p.Enabled != nil {
		enabled = *p.Enabled
	}
	const q = `
INSERT INTO meta_endpoints (endpoint_id, wire_protocol, base_url, data_tier, secret_ref, enabled)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(endpoint_id) DO UPDATE SET
  wire_protocol = excluded.wire_protocol,
  base_url = excluded.base_url,
  data_tier = excluded.data_tier,
  secret_ref = excluded.secret_ref,
  enabled = excluded.enabled`
	if _, err := eng.Exec(ctx, q, p.EndpointID, p.WireProtocol, p.BaseURL, p.DataTier, nullIfEmpty(p.SecretRef), enabled); err != nil {
		return fmt.Errorf("%w: upsert endpoint: %v", ErrWorkspaceMeta, err)
	}
	return nil
}

// ListAppConnectors returns connectors ordered by app_id.
func ListAppConnectors(ctx context.Context, q Querier) ([]AppConnectorRow, error) {
	const query = `
SELECT app_id, app_kind, data_tier, access_mode, config_json, COALESCE(secret_ref, ''), enabled
FROM meta_app_connectors
ORDER BY app_id ASC`
	rows, err := q.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: list app_connectors: %v", ErrWorkspaceMeta, err)
	}
	defer rows.Close()
	var out []AppConnectorRow
	for rows.Next() {
		var r AppConnectorRow
		if err := rows.Scan(&r.AppID, &r.AppKind, &r.DataTier, &r.AccessMode, &r.ConfigJSON, &r.SecretRef, &r.Enabled); err != nil {
			return nil, fmt.Errorf("%w: scan app: %v", ErrWorkspaceMeta, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out == nil {
		return []AppConnectorRow{}, nil
	}
	return out, nil
}

// UpsertAppConnectorParams writes one meta_app_connectors row.
type UpsertAppConnectorParams struct {
	AppID      string
	AppKind    string
	DataTier   string
	AccessMode string
	ConfigJSON string
	SecretRef  string
	Enabled    *int
}

// UpsertAppConnector inserts or updates a connector row.
func UpsertAppConnector(ctx context.Context, eng Engine, p UpsertAppConnectorParams) error {
	if p.AppID == "" || p.AppKind == "" || p.DataTier == "" || p.AccessMode == "" {
		return fmt.Errorf("%w: app_id, app_kind, data_tier and access_mode are required", ErrWorkspaceMeta)
	}
	cfg := p.ConfigJSON
	if cfg == "" {
		cfg = "{}"
	}
	enabled := 1
	if p.Enabled != nil {
		enabled = *p.Enabled
	}
	const q = `
INSERT INTO meta_app_connectors (app_id, app_kind, data_tier, access_mode, config_json, secret_ref, enabled)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(app_id) DO UPDATE SET
  app_kind = excluded.app_kind,
  data_tier = excluded.data_tier,
  access_mode = excluded.access_mode,
  config_json = excluded.config_json,
  secret_ref = excluded.secret_ref,
  enabled = excluded.enabled`
	if _, err := eng.Exec(ctx, q, p.AppID, p.AppKind, p.DataTier, p.AccessMode, cfg, nullIfEmpty(p.SecretRef), enabled); err != nil {
		return fmt.Errorf("%w: upsert app: %v", ErrWorkspaceMeta, err)
	}
	return nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ErrPresetImmutable reports update/delete refusal on meta_presets.
var ErrPresetImmutable = errors.New("store: preset is immutable")