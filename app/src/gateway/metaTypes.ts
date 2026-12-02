/**
 * `meta_*` row shapes — DDL column names (`schema_and_contracts.md` §1.1).
 * Wire params for `api_contract.md` §1.6.
 */

export interface MetaWorkspaceRow {
  wp_id: string;
  name: string;
  workspace_kind: 'standard' | 'quarantine' | 'skills';
  is_private: 0 | 1;
  boxfile_toml: string;
  created_hlc_wall_ms: number;
  created_hlc_counter: number;
}

export interface MetaWorkspaceCreateArgs {
  name: string;
  workspace_kind?: MetaWorkspaceRow['workspace_kind'];
  is_private?: 0 | 1;
  boxfile_toml: string;
}

export interface MetaRootRow {
  wp_id: string;
  mount_path: string;
  host_path: string;
  mount_mode: 'live' | 'copy';
  last_synced_snap_id?: string;
}

export interface MetaRootsAddArgs {
  wp_id: string;
  mount_path: string;
  host_path: string;
  mount_mode?: 'live' | 'copy';
}

export interface MetaRootsRemoveArgs {
  wp_id: string;
  mount_path: string;
}

export interface MetaPresetRow {
  preset_id: string;
  name: string;
  system_prompt: string;
  tool_defs_json: string;
  edit_lowering_adapter: string;
  created_at_ms: number;
}

export type MetaPresetUpsertArgs = Omit<MetaPresetRow, 'created_at_ms' | 'preset_id'> & {
  preset_id?: string;
};

export interface MetaEndpointRow {
  endpoint_id: string;
  wire_protocol:
    | 'openai_chat'
    | 'openai_responses'
    | 'anthropic_messages'
    | 'gemini_generate_content'
    | 'custom_adapter';
  base_url: string;
  data_tier: 'local_only' | 'private_approved' | 'public_only';
  secret_ref?: string;
  enabled: 0 | 1;
}

export type MetaEndpointUpsertArgs = MetaEndpointRow;

export interface MetaAppConnectorRow {
  app_id: string;
  app_kind: 'browser_search' | 'mcp' | 'desktop_app' | 'saas_api';
  data_tier: 'local_only' | 'private_approved' | 'public_only';
  access_mode: 'read_only' | 'mutating';
  config_json: string;
  secret_ref?: string;
  enabled: 0 | 1;
}

export type MetaAppConnectorUpsertArgs = MetaAppConnectorRow;
