import type {
  MetaAppConnectorRow,
  MetaAppConnectorUpsertArgs,
  MetaEndpointRow,
  MetaEndpointUpsertArgs,
  MetaPresetRow,
  MetaPresetUpsertArgs,
  MetaRootRow,
  MetaRootsAddArgs,
  MetaRootsRemoveArgs,
  MetaWorkspaceCreateArgs,
  MetaWorkspaceRow,
} from './metaTypes';
import type { Page } from './client';
import { WP_ID } from './mockWorld';

export interface MetaStore {
  workspaces: MetaWorkspaceRow[];
  roots: MetaRootRow[];
  presets: MetaPresetRow[];
  endpoints: MetaEndpointRow[];
  appConnectors: MetaAppConnectorRow[];
}

export function buildMetaStore(nowMs: number): MetaStore {
  return {
    workspaces: [
      {
        wp_id: WP_ID,
        name: 'Demo Workspace',
        workspace_kind: 'standard',
        is_private: 0,
        boxfile_toml: '',
        created_hlc_wall_ms: nowMs,
        created_hlc_counter: 0,
      },
    ],
    roots: [
      {
        wp_id: WP_ID,
        mount_path: '/workspace',
        host_path: 'C:/Users/Public/WorkPlace/ReAssay',
        mount_mode: 'live',
      },
    ],
    presets: [],
    endpoints: [
      {
        endpoint_id: 'ep_local',
        wire_protocol: 'custom_adapter',
        base_url: 'http://localhost',
        data_tier: 'local_only',
        enabled: 1,
      },
    ],
    appConnectors: [],
  };
}

export function listWorkspaces(meta: MetaStore): Page<MetaWorkspaceRow> {
  return { items: [...meta.workspaces], has_more: false };
}

export function createWorkspace(
  meta: MetaStore,
  args: MetaWorkspaceCreateArgs,
  nowMs: number,
): MetaWorkspaceRow {
  const row: MetaWorkspaceRow = {
    wp_id: `wp_${meta.workspaces.length + 1}`,
    name: args.name,
    workspace_kind: args.workspace_kind ?? 'standard',
    is_private: args.is_private ?? 0,
    boxfile_toml: args.boxfile_toml,
    created_hlc_wall_ms: nowMs,
    created_hlc_counter: 0,
  };
  meta.workspaces.push(row);
  return row;
}

export function listRoots(meta: MetaStore, wp_id: string): Page<MetaRootRow> {
  return { items: meta.roots.filter((r) => r.wp_id === wp_id), has_more: false };
}

export function addRoot(meta: MetaStore, args: MetaRootsAddArgs): MetaRootRow {
  const row: MetaRootRow = {
    wp_id: args.wp_id,
    mount_path: args.mount_path,
    host_path: args.host_path,
    mount_mode: args.mount_mode ?? 'live',
  };
  meta.roots.push(row);
  return row;
}

export function removeRoot(meta: MetaStore, args: MetaRootsRemoveArgs): { removed: true } {
  meta.roots = meta.roots.filter(
    (r) => !(r.wp_id === args.wp_id && r.mount_path === args.mount_path),
  );
  return { removed: true };
}

export function listPresets(meta: MetaStore): Page<MetaPresetRow> {
  return { items: [...meta.presets], has_more: false };
}

export function upsertPreset(
  meta: MetaStore,
  args: MetaPresetUpsertArgs,
  nowMs: number,
): MetaPresetRow {
  const row: MetaPresetRow = {
    preset_id: args.preset_id ?? `preset_${meta.presets.length + 1}`,
    name: args.name,
    system_prompt: args.system_prompt,
    tool_defs_json: args.tool_defs_json,
    edit_lowering_adapter: args.edit_lowering_adapter,
    created_at_ms: nowMs,
  };
  meta.presets = meta.presets.filter((p) => p.preset_id !== row.preset_id);
  meta.presets.push(row);
  return row;
}

export function listEndpoints(meta: MetaStore): Page<MetaEndpointRow> {
  return { items: [...meta.endpoints], has_more: false };
}

export function upsertEndpoint(meta: MetaStore, args: MetaEndpointUpsertArgs): MetaEndpointRow {
  meta.endpoints = meta.endpoints.filter((e) => e.endpoint_id !== args.endpoint_id);
  meta.endpoints.push({ ...args });
  return { ...args };
}

export function listAppConnectors(meta: MetaStore): Page<MetaAppConnectorRow> {
  return { items: [...meta.appConnectors], has_more: false };
}

export function upsertAppConnector(
  meta: MetaStore,
  args: MetaAppConnectorUpsertArgs,
): MetaAppConnectorRow {
  meta.appConnectors = meta.appConnectors.filter((a) => a.app_id !== args.app_id);
  meta.appConnectors.push({ ...args });
  return { ...args };
}
